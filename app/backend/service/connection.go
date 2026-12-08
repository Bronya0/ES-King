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

// esConnection is immutable once published. Each service operation loads it
// once and uses the same address, credentials and transport for every request.
type esConnection struct {
	id     string
	host   string
	client *resty.Client
}

type ESService struct {
	active   atomic.Pointer[esConnection]
	sequence atomic.Uint64
}

func NewESService() *ESService {
	return &ESService{}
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
		if skipSSLVerify {
			client.SetTLSClientConfig(&tls.Config{InsecureSkipVerify: true})
		}
		if caCert != "" {
			client.SetRootCertificateFromString(caCert)
		}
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
	conn, err := buildESConnection(host, username, password, caCert, useSSL, skipSSLVerify, 30*time.Second, authType, principal, keytabPath, krb5Config, false)
	if err != nil {
		return types.ConnectResp{Err: err.Error()}
	}
	conn.id = strconv.FormatUint(es.sequence.Add(1), 10)
	if previous := es.active.Swap(conn); previous != nil {
		releaseESConnection(previous)
	}
	return types.ConnectResp{ConnectionID: conn.id}
}

func (es *ESService) TestClient(host, username, password, caCert string, useSSL, skipSSLVerify bool, authType, principal, keytabPath, krb5Config string) string {
	conn, err := buildESConnection(host, username, password, caCert, useSSL, skipSSLVerify, 10*time.Second, authType, principal, keytabPath, krb5Config, true)
	if err != nil {
		return err.Error()
	}
	defer releaseESConnection(conn)
	resp, err := conn.client.R().Get(conn.host + HealthApi)
	if err != nil {
		return err.Error()
	}
	if resp.StatusCode() != http.StatusOK {
		return responseError(resp)
	}
	return ""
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
