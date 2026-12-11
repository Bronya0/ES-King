/*
 * Copyright 2025 Bronya0 <tangssst@163.com>.
 * Author Github: https://github.com/Bronya0
 *
 * Licensed under the Apache License, Version 2.0 (the "License");
 * you may not use this file except in compliance with the License.
 * You may obtain a copy of the License at
 *
 *     https://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing, software
 * distributed under the License is distributed on an "AS IS" BASIS,
 * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 * See the License for the specific language governing permissions and
 * limitations under the License.
 */

package service

import (
	"app/backend/types"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	"github.com/go-resty/resty/v2"
)

const noConnectionError = "请先选择一个集群"

const (
	connectionProbeTimeout  = 10 * time.Second
	clusterOperationTimeout = 30 * time.Second
)

// esConnection is immutable once published. Each service operation loads it
// once and uses the same address, credentials and transport for every request.
type esConnection struct {
	id     string
	host   string
	client *resty.Client
}

func (conn *esConnection) indexURL(index string) string {
	return conn.host + "/" + url.PathEscape(index)
}

type ESService struct {
	active   atomic.Pointer[esConnection]
	sequence atomic.Uint64
}

func NewESService() *ESService {
	return &ESService{}
}

func (es *ESService) connectionForID(id string) (*esConnection, error) {
	conn := es.active.Load()
	if conn == nil {
		return nil, errors.New(noConnectionError)
	}
	if id != conn.id {
		return nil, errors.New("集群连接已切换，请重新选择操作目标")
	}
	return conn, nil
}

// Mutations from a selected row must address a concrete name, not a wildcard or list.
func isConcreteIndexName(index string) bool {
	return index != "" && index != "." && index != ".." && strings.TrimSpace(index) == index &&
		!strings.ContainsAny(index, "\\/*?,#<>|\" ") && !strings.ContainsRune("_+-", rune(index[0]))
}

func buildESConnection(rawHost, username, password, caCert string, useSSL, skipSSLVerify bool, timeout time.Duration, authType, principal, keytabPath, krb5Config string, shareBudget bool) (*esConnection, error) {
	u, err := url.Parse(strings.TrimSpace(rawHost))
	if err != nil || u.Hostname() == "" || (u.Scheme != "http" && u.Scheme != "https") {
		return nil, fmt.Errorf("连接地址必须是 http:// 或 https:// 开头的有效地址")
	}
	if u.User != nil || u.ForceQuery || u.RawQuery != "" || u.Fragment != "" {
		return nil, fmt.Errorf("连接地址不能包含用户名密码、查询参数或片段")
	}
	if useSSL && u.Scheme != "https" {
		return nil, fmt.Errorf("启用 SSL 时，连接地址必须使用 https://")
	}

	client := resty.New().SetTimeout(timeout).SetRetryCount(0).SetHeader("Content-Type", "application/json")
	if useSSL {
		tlsConfig := &tls.Config{InsecureSkipVerify: skipSSLVerify}
		if ca := strings.TrimSpace(caCert); ca != "" {
			roots, err := x509.SystemCertPool()
			if err != nil || roots == nil {
				roots = x509.NewCertPool()
			}
			if !roots.AppendCertsFromPEM([]byte(ca)) {
				return nil, errors.New("CA 证书无效，请输入 PEM 格式的证书")
			}
			tlsConfig.RootCAs = roots
		}
		client.SetTLSClientConfig(tlsConfig)
	}
	// Explicit HTTPS without custom SSL settings still uses system trust, as before.
	if u.Scheme == "https" {
		client.GetClient().CheckRedirect = func(req *http.Request, via []*http.Request) error {
			if len(via) >= 10 {
				return fmt.Errorf("重定向次数过多")
			}
			if req.URL.Scheme != "https" {
				return fmt.Errorf("HTTPS 连接不能重定向到非 HTTPS 地址")
			}
			return nil
		}
	}
	host := strings.TrimRight(u.String(), "/")
	if err := applyESAuth(client, types.Connect{
		Host:          host,
		Username:      username,
		Password:      password,
		UseSSL:        useSSL,
		SkipSSLVerify: skipSSLVerify,
		CACert:        caCert,
		AuthType:      authType,
		Principal:     principal,
		KeytabPath:    keytabPath,
		Krb5Config:    krb5Config,
	}, timeout, shareBudget); err != nil {
		closeESClient(client)
		client.GetClient().CloseIdleConnections()
		return nil, err
	}
	return &esConnection{host: host, client: client}, nil
}

func releaseESConnection(conn *esConnection) {
	if conn == nil || conn.client == nil {
		return
	}
	closeESClient(conn.client)
	conn.client.GetClient().CloseIdleConnections()
}

func (es *ESService) SetConnect(_ string, host, username, password, caCert string, useSSL, skipSSLVerify bool, authType, principal, keytabPath, krb5Config string) types.ConnectResp {
	conn, err := verifiedESConnection(host, username, password, caCert, useSSL, skipSSLVerify, authType, principal, keytabPath, krb5Config)
	if err != nil {
		return types.ConnectResp{Err: err.Error()}
	}
	conn.client.SetTimeout(clusterOperationTimeout)
	return es.publishConnection(conn)
}

func (es *ESService) publishConnection(conn *esConnection) types.ConnectResp {
	conn.id = strconv.FormatUint(es.sequence.Add(1), 10)
	if previous := es.active.Swap(conn); previous != nil {
		releaseESConnection(previous)
	}
	return types.ConnectResp{ConnectionID: conn.id}
}

// Disconnect retires only the session the caller was using, not a newer one.
func (es *ESService) Disconnect(connectionID string) {
	conn := es.active.Load()
	if conn != nil && conn.id == connectionID && es.active.CompareAndSwap(conn, nil) {
		releaseESConnection(conn)
	}
}

func (es *ESService) TestClient(host, username, password, caCert string, useSSL, skipSSLVerify bool, authType, principal, keytabPath, krb5Config string) string {
	conn, err := verifiedESConnection(host, username, password, caCert, useSSL, skipSSLVerify, authType, principal, keytabPath, krb5Config)
	if err != nil {
		return err.Error()
	}
	releaseESConnection(conn)
	return ""
}

func verifiedESConnection(host, username, password, caCert string, useSSL, skipSSLVerify bool, authType, principal, keytabPath, krb5Config string) (*esConnection, error) {
	conn, err := buildESConnection(host, username, password, caCert, useSSL, skipSSLVerify, connectionProbeTimeout, authType, principal, keytabPath, krb5Config, true)
	if err != nil {
		return nil, err
	}
	if err := conn.checkHealth(); err != nil {
		releaseESConnection(conn)
		return nil, err
	}
	return conn, nil
}

func (conn *esConnection) checkHealth() error {
	resp, err := conn.client.R().Get(conn.host + HealthApi)
	if err != nil {
		return err
	}
	if resp.StatusCode() != http.StatusOK {
		return errors.New(responseError(resp))
	}
	var health struct {
		ClusterName string `json:"cluster_name"`
		Status      string `json:"status"`
	}
	if err := json.Unmarshal(resp.Body(), &health); err == nil && strings.TrimSpace(health.ClusterName) != "" {
		switch health.Status {
		case "green", "yellow", "red":
			return nil
		}
	}
	return errors.New("集群健康接口未返回有效的响应，请检查连接地址和代理配置")
}

func responseError(resp *resty.Response) string {
	if body := string(resp.Body()); strings.TrimSpace(body) != "" {
		return body
	}
	if status := resp.Status(); status != "" {
		return "HTTP " + status
	}
	return fmt.Sprintf("HTTP %d", resp.StatusCode())
}
