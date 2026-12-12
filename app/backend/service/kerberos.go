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
	"bytes"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/go-resty/resty/v2"
	"github.com/jcmturner/gofork/encoding/asn1"
	"github.com/jcmturner/gokrb5/v8/asn1tools"
	"github.com/jcmturner/gokrb5/v8/client"
	"github.com/jcmturner/gokrb5/v8/config"
	"github.com/jcmturner/gokrb5/v8/crypto"
	"github.com/jcmturner/gokrb5/v8/gssapi"
	"github.com/jcmturner/gokrb5/v8/iana/keyusage"
	"github.com/jcmturner/gokrb5/v8/keytab"
	"github.com/jcmturner/gokrb5/v8/messages"
	"github.com/jcmturner/gokrb5/v8/spnego"
	"github.com/jcmturner/gokrb5/v8/types"

	apptypes "app/backend/types"
)

// krbReloginCooldown 是取票失败后重新登录的最小间隔。
// TGT 到期后本地取票就会失败、请求根本发不出去，服务端不会回 401，刷新逻辑接不到；
// 所以这里主动重登一次。加这个间隔是为了避免 KDC 持续不可用时每个请求都去登录。
const krbReloginCooldown = 30 * time.Second

// applyESAuth 往已经配好超时和 TLS 的客户端上装认证。
// shareBudget 为 true 时，登录和后续 HTTP 共用 budget（测试连接）；
// 为 false 时，登录单独占用 budget，HTTP 超时保持调用方设置的值。
func applyESAuth(httpClient *resty.Client, conn apptypes.Connect, budget time.Duration, shareBudget bool) error {
	mode, err := normalizeAuth(conn.AuthType)
	if err != nil {
		return err
	}
	if mode == "basic" {
		if conn.Username != "" && conn.Password != "" {
			httpClient.SetBasicAuth(conn.Username, conn.Password)
		}
		return nil
	}
	deadline := time.Now().Add(budget)
	sess, err := newKrbSession(conn, time.Until(deadline))
	if err != nil {
		return err
	}
	if shareBudget {
		left := time.Until(deadline)
		if left <= 0 {
			sess.destroy()
			return errors.New("Kerberos 登录超时")
		}
		httpClient.SetTimeout(left)
	}
	attachKrb(httpClient, sess)
	return nil
}

func normalizeAuth(v string) (string, error) {
	switch v {
	case "", "basic":
		return "basic", nil
	case "kerberos":
		return "kerberos", nil
	default:
		return "", fmt.Errorf("未知的认证方式: %s", v)
	}
}

func splitPrincipal(raw string) (name, realm string, err error) {
	p := strings.TrimSpace(raw)
	if strings.ContainsAny(p, " \t\r\n") || strings.Count(p, "@") != 1 {
		return "", "", errors.New("principal 必须是 名字@REALM，且只能有一个 @")
	}
	name, realm, _ = strings.Cut(p, "@")
	if name == "" || realm == "" {
		return "", "", errors.New("principal 必须是 名字@REALM，且只能有一个 @")
	}
	return name, realm, nil
}

type clusterOrigin struct {
	scheme string
	host   string
	port   string
}

func parseClusterURL(raw string) (*url.URL, error) {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || u.Hostname() == "" || (u.Scheme != "http" && u.Scheme != "https") {
		return nil, errors.New("Kerberos 连接请填写 协议://域名:端口")
	}
	host := u.Hostname()
	if net.ParseIP(host) != nil {
		return nil, fmt.Errorf("Kerberos 连接的主机必须是域名，不能是 IP：%s", host)
	}
	return u, nil
}

func canonicalPort(u *url.URL) string {
	if p := u.Port(); p != "" {
		return p
	}
	if strings.EqualFold(u.Scheme, "https") {
		return "443"
	}
	return "80"
}

func originOf(u *url.URL) clusterOrigin {
	return clusterOrigin{
		scheme: strings.ToLower(u.Scheme),
		host:   strings.ToLower(u.Hostname()),
		port:   canonicalPort(u),
	}
}

// kerberosSPN 只取 URL 的主机名。GetServiceTicket 要的是 HTTP/域名，
// realm 用客户端 principal 的 realm，不写进这串名字，避免再追加一次。
// origin 核对每一跳的协议、主机和端口。https 的 443、http 的 80 视为未写端口。
func kerberosSPN(raw string) (string, clusterOrigin, error) {
	u, err := parseClusterURL(raw)
	if err != nil {
		return "", clusterOrigin{}, err
	}
	return "HTTP/" + u.Hostname(), originOf(u), nil
}

func resolveKrb5Config(explicit string) (string, error) {
	explicit = strings.TrimSpace(explicit)
	if explicit != "" {
		if _, err := os.Stat(explicit); err != nil {
			return "", fmt.Errorf("krb5.conf 不存在: %s", explicit)
		}
		return explicit, nil
	}
	if env := os.Getenv("KRB5_CONFIG"); env != "" {
		for _, p := range strings.Split(env, string(os.PathListSeparator)) {
			p = strings.TrimSpace(p)
			if p == "" {
				continue
			}
			if st, err := os.Stat(p); err == nil && !st.IsDir() {
				return p, nil
			}
		}
		return "", fmt.Errorf("KRB5_CONFIG 指向的文件不存在: %s", env)
	}
	const fallback = "/etc/krb5.conf"
	if _, err := os.Stat(fallback); err != nil {
		return "", errors.New("未找到 krb5.conf，请在连接里选择一份配置")
	}
	return fallback, nil
}

func loadKrb5(path string) (*config.Config, error) {
	cfg, err := config.Load(path)
	if err != nil {
		return nil, fmt.Errorf("读取 krb5.conf 失败: %v", err)
	}
	// 关掉会改主机名或 realm 的开关，SPN 必须是用户写下的域名。
	cfg.LibDefaults.Canonicalize = false
	cfg.LibDefaults.DNSCanonicalizeHostname = false
	cfg.LibDefaults.DNSLookupRealm = false
	cfg.LibDefaults.RDNS = false
	return cfg, nil
}

func loginWithin(cl *client.Client, d time.Duration) error {
	if d <= 0 {
		return errors.New("Kerberos 登录超时")
	}
	errCh := make(chan error, 1)
	go func() {
		errCh <- cl.Login()
	}()
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case err := <-errCh:
		if err != nil {
			return fmt.Errorf("Kerberos 登录失败: %v", err)
		}
		return nil
	case <-timer.C:
		// 调用方先返回，避免界面一直转。Login 结束后再 Destroy，避免客户端悬空。
		go func() {
			<-errCh
			cl.Destroy()
		}()
		return fmt.Errorf("Kerberos 登录超时（%s）", d.Truncate(time.Second))
	}
}

type krbMint struct {
	header string
	epoch  int
	key    types.EncryptionKey
	ctime  time.Time
	cusec  int
}

type krbSession struct {
	mu       sync.Mutex
	dead     bool
	epoch    int
	cl       *client.Client
	spn      string
	origin   clusterOrigin
	username string
	realm    string
	kt       *keytab.Keytab
	cfg      *config.Config
	budget   time.Duration
	// lastLogin 记录最近一次登录尝试的时间（成功失败都算），用于控制重登频率。
	lastLogin time.Time
}

func newKrbSession(conn apptypes.Connect, budget time.Duration) (*krbSession, error) {
	name, realm, err := splitPrincipal(conn.Principal)
	if err != nil {
		return nil, err
	}
	spn, origin, err := kerberosSPN(conn.Host)
	if err != nil {
		return nil, err
	}
	ktPath := strings.TrimSpace(conn.KeytabPath)
	if ktPath == "" {
		return nil, errors.New("请填写 keytab 路径")
	}
	if _, err := os.Stat(ktPath); err != nil {
		return nil, fmt.Errorf("keytab 不存在: %s", ktPath)
	}
	kt, err := keytab.Load(ktPath)
	if err != nil {
		return nil, fmt.Errorf("读取 keytab 失败: %v", err)
	}
	cfgPath, err := resolveKrb5Config(conn.Krb5Config)
	if err != nil {
		return nil, err
	}
	cfg, err := loadKrb5(cfgPath)
	if err != nil {
		return nil, err
	}
	sess := &krbSession{
		spn:      spn,
		origin:   origin,
		username: name,
		realm:    realm,
		kt:       kt,
		cfg:      cfg,
		budget:   budget,
	}
	sess.mu.Lock()
	defer sess.mu.Unlock()
	if err := sess.loginLocked(); err != nil {
		return nil, err
	}
	return sess, nil
}

func (s *krbSession) destroy() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.dead = true
	if s.cl != nil {
		s.cl.Destroy()
		s.cl = nil
	}
}

func (s *krbSession) loginLocked() error {
	if s.dead {
		return errors.New("Kerberos 连接已关闭")
	}
	s.lastLogin = time.Now()
	// FAST 需要另一套密钥做装甲，keytab 登录在多数 KDC 上必须关掉。
	cl := client.NewWithKeytab(s.username, s.realm, s.kt, s.cfg, client.DisablePAFXFAST(true))
	if err := loginWithin(cl, s.budget); err != nil {
		return err
	}
	if s.cl != nil {
		s.cl.Destroy()
	}
	s.cl = cl
	// 每次登录都推进 epoch：已经在途的请求拿的是旧凭据，别再触发一次刷新。
	s.epoch++
	return nil
}

func (s *krbSession) mint() (krbMint, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.dead {
		return krbMint{}, errors.New("Kerberos 连接已关闭")
	}
	if s.cl == nil {
		if err := s.loginLocked(); err != nil {
			return krbMint{}, err
		}
	}
	tkt, key, err := s.cl.GetServiceTicket(s.spn)
	if err != nil && time.Since(s.lastLogin) >= krbReloginCooldown {
		// TGT 或服务票过期时本地取票就会失败，不会有 401 让 refresh 接手。
		// 重登一次再取；刚登录过就不试，避免把登录当重试手段。
		if loginErr := s.loginLocked(); loginErr != nil {
			return krbMint{}, fmt.Errorf("获取服务票失败: %v；重新登录失败: %v", err, loginErr)
		}
		tkt, key, err = s.cl.GetServiceTicket(s.spn)
	}
	if err != nil {
		return krbMint{}, fmt.Errorf("获取服务票失败: %v", err)
	}
	// SetSPNEGOHeader 把 GSS 标志写死成 integ 和 conf。这里自己组，带上 mutual，不委派 TGT。
	tok, err := spnego.NewKRB5TokenAPREQ(s.cl, tkt, key, []int{
		gssapi.ContextFlagMutual,
		gssapi.ContextFlagInteg,
		gssapi.ContextFlagConf,
	}, nil)
	if err != nil {
		return krbMint{}, fmt.Errorf("生成 Negotiate 票失败: %v", err)
	}
	ap := tok.APReq
	if err := ap.DecryptAuthenticator(key); err != nil {
		return krbMint{}, fmt.Errorf("生成 Negotiate 票失败: %v", err)
	}
	header, err := wrapNegotiate(tok)
	if err != nil {
		return krbMint{}, err
	}
	return krbMint{
		header: header,
		epoch:  s.epoch,
		key:    key,
		ctime:  ap.Authenticator.CTime,
		cusec:  ap.Authenticator.Cusec,
	}, nil
}

func wrapNegotiate(tok spnego.KRB5Token) (string, error) {
	mtb, err := tok.Marshal()
	if err != nil {
		return "", fmt.Errorf("生成 Negotiate 票失败: %v", err)
	}
	init := spnego.NegTokenInit{
		MechTypes:      []asn1.ObjectIdentifier{gssapi.OIDKRB5.OID()},
		MechTokenBytes: mtb,
	}
	// NegTokenInit 自己的首字节是 0xA0。Java GSSHeader 只认外层 application 0（0x60）加 SPNEGO OID。
	tb, err := init.Marshal()
	if err != nil {
		return "", fmt.Errorf("生成 Negotiate 票失败: %v", err)
	}
	hb, err := asn1.Marshal(gssapi.OIDSPNEGO.OID())
	if err != nil {
		return "", fmt.Errorf("生成 Negotiate 票失败: %v", err)
	}
	raw := asn1tools.AddASNAppTag(append(hb, tb...), 0)
	return "Negotiate " + base64.StdEncoding.EncodeToString(raw), nil
}

func (s *krbSession) refresh(seen int) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.dead {
		return errors.New("Kerberos 连接已关闭")
	}
	if s.epoch != seen {
		return nil
	}
	if s.cl != nil {
		s.cl.Destroy()
		s.cl = nil
	}
	return s.loginLocked()
}

func closeESClient(c *resty.Client) {
	if c == nil || c.GetClient() == nil {
		return
	}
	tr, ok := c.GetClient().Transport.(*krbTransport)
	if ok && tr != nil && tr.sess != nil {
		tr.sess.destroy()
	}
}

func attachKrb(c *resty.Client, sess *krbSession) {
	base := c.GetClient().Transport
	if base == nil {
		base = http.DefaultTransport
	}
	c.SetTransport(&krbTransport{base: base, sess: sess})
}

type krbTransport struct {
	base http.RoundTripper
	sess *krbSession
}

func (t *krbTransport) CloseIdleConnections() {
	if transport, ok := t.base.(interface{ CloseIdleConnections() }); ok {
		transport.CloseIdleConnections()
	}
}

func (t *krbTransport) allow(req *http.Request) error {
	u := req.URL
	if u == nil || u.Hostname() == "" || (u.Scheme != "http" && u.Scheme != "https") {
		return errors.New("Kerberos 拒绝跨源重定向：请求地址不是配置的集群")
	}
	if originOf(u) != t.sess.origin {
		return fmt.Errorf("Kerberos 拒绝跨源重定向：%s", u.String())
	}
	return nil
}

func (t *krbTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	if err := t.allow(req); err != nil {
		return nil, err
	}
	getBody, err := replayBody(req)
	if err != nil {
		return nil, err
	}
	minted, err := t.sess.mint()
	if err != nil {
		return nil, err
	}
	resp, err := t.send(req, minted.header, getBody)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode == http.StatusUnauthorized && hasNegotiate(resp.Header) {
		resp.Body.Close()
		if err := t.sess.refresh(minted.epoch); err != nil {
			return nil, err
		}
		minted, err = t.sess.mint()
		if err != nil {
			return nil, err
		}
		resp, err = t.send(req, minted.header, getBody)
		if err != nil {
			return nil, err
		}
	}
	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		if err := verifyMutual(resp.Header, minted.key, minted.ctime, minted.cusec); err != nil {
			resp.Body.Close()
			return nil, err
		}
	}
	return resp, nil
}

// replayBody 在第一次发送前取出可重复读的 body。
// GetBody 为空时，首次 RoundTrip 会把 Body 读空，401 重试不能再复用它。
func replayBody(req *http.Request) (func() (io.ReadCloser, error), error) {
	if req.Body == nil || req.Body == http.NoBody {
		return nil, nil
	}
	if req.GetBody != nil {
		return req.GetBody, nil
	}
	buf, err := io.ReadAll(req.Body)
	req.Body.Close()
	if err != nil {
		return nil, err
	}
	return func() (io.ReadCloser, error) {
		return io.NopCloser(bytes.NewReader(buf)), nil
	}, nil
}

func (t *krbTransport) send(req *http.Request, authz string, getBody func() (io.ReadCloser, error)) (*http.Response, error) {
	out := req.Clone(req.Context())
	out.Header = req.Header.Clone()
	out.Header.Set("Authorization", authz)
	if getBody != nil {
		body, err := getBody()
		if err != nil {
			return nil, err
		}
		out.Body = body
		out.GetBody = getBody
	}
	return t.base.RoundTrip(out)
}

func hasNegotiate(h http.Header) bool {
	for _, v := range h.Values("WWW-Authenticate") {
		if strings.Contains(strings.ToLower(v), "negotiate") {
			return true
		}
	}
	return false
}

func negotiateToken(h http.Header) string {
	for _, v := range h.Values("WWW-Authenticate") {
		for _, part := range strings.Split(v, ",") {
			part = strings.TrimSpace(part)
			if len(part) < len("Negotiate") || !strings.EqualFold(part[:len("Negotiate")], "Negotiate") {
				continue
			}
			rest := strings.TrimSpace(part[len("Negotiate"):])
			if rest != "" {
				return rest
			}
		}
	}
	return ""
}

func decodeNegotiate(b64 string) ([]byte, error) {
	if raw, err := base64.StdEncoding.DecodeString(b64); err == nil {
		return raw, nil
	}
	return base64.RawStdEncoding.DecodeString(b64)
}

func verifyMutual(h http.Header, key types.EncryptionKey, ctime time.Time, cusec int) error {
	b64 := negotiateToken(h)
	if b64 == "" {
		return errors.New("服务端没有返回对得上这次请求的 AP-REP")
	}
	raw, err := decodeNegotiate(b64)
	if err != nil {
		return fmt.Errorf("服务端 Negotiate 令牌无法解析: %v", err)
	}
	var st spnego.SPNEGOToken
	if err := st.Unmarshal(raw); err != nil {
		return fmt.Errorf("服务端 Negotiate 令牌无法解析: %v", err)
	}
	if !st.Resp {
		return errors.New("服务端 Negotiate 令牌不是响应")
	}
	resp := st.NegTokenResp
	if len(resp.SupportedMech) > 0 &&
		!resp.SupportedMech.Equal(gssapi.OIDKRB5.OID()) &&
		!resp.SupportedMech.Equal(gssapi.OIDMSLegacyKRB5.OID()) {
		return errors.New("服务端 Negotiate 不是 Kerberos")
	}
	switch resp.State() {
	case spnego.NegStateReject:
		return errors.New("服务端拒绝了 Kerberos 协商")
	case spnego.NegStateRequestMIC:
		return errors.New("服务端要求 MIC，当前不支持")
	}
	if len(resp.ResponseToken) == 0 {
		return errors.New("服务端没有返回对得上这次请求的 AP-REP")
	}
	var kt spnego.KRB5Token
	if err := kt.Unmarshal(resp.ResponseToken); err != nil {
		return fmt.Errorf("服务端票据无法解析: %v", err)
	}
	if !kt.IsAPRep() {
		return errors.New("服务端没有返回对得上这次请求的 AP-REP")
	}
	plain, err := crypto.DecryptEncPart(kt.APRep.EncPart, key, uint32(keyusage.AP_REP_ENCPART))
	if err != nil {
		return fmt.Errorf("服务端票据校验失败: %v", err)
	}
	var part messages.EncAPRepPart
	if err := part.Unmarshal(plain); err != nil {
		return fmt.Errorf("服务端票据校验失败: %v", err)
	}
	if !part.CTime.Equal(ctime) || part.Cusec != cusec {
		return errors.New("服务端没有返回对得上这次请求的 AP-REP")
	}
	return nil
}
