package web

import (
	"crypto/tls"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"mime"
	"mime/quotedprintable"
	"net"
	"net/http"
	"net/mail"
	"net/smtp"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"hwcloud/internal/config"
	"hwcloud/internal/fsutil"
)

// emailConfig 是邮件通知 SMTP 配置，凭据仅保存在服务器 state/email.json。
type emailConfig struct {
	Enabled  bool        `json:"enabled"`
	Provider string      `json:"provider,omitempty"`
	From     string      `json:"from"`
	To       string      `json:"to"`
	SMTPHost string      `json:"smtp_host"`
	SMTPPort int         `json:"smtp_port"`
	Security string      `json:"security"` // smtps / starttls
	Username string      `json:"username"`
	Password string      `json:"password,omitempty"`
	Events   emailEvents `json:"events"`
}

type emailEvents struct {
	TaskDone     bool `json:"task_done"`
	TaskFail     bool `json:"task_fail"`
	TaskPending  bool `json:"task_pending"`
	LoginExpired bool `json:"login_expired"`
}

const LF = string(rune(10))

var (
	emailCfgMu sync.RWMutex
	emailCfg   *emailConfig
)

func emailConfigPath() string {
	return filepath.Join(config.Root(), "state", "email.json")
}

// removeLegacyPushPlusConfig deletes the old notification credentials and
// their backup as part of the one-way migration to SMTP email.
func removeLegacyPushPlusConfig() {
	base := filepath.Join(config.Root(), "state", "pushplus.json")
	for _, path := range []string{base, base + ".bak"} {
		if err := os.Remove(path); err == nil {
			svcLog("[email] 已清理旧通知配置文件")
		}
	}
}

func defaultEmailConfig() *emailConfig {
	return &emailConfig{
		Enabled:  true,
		SMTPPort: 465,
		Security: "smtps",
		Events: emailEvents{
			TaskDone:     true,
			TaskFail:     true,
			TaskPending:  true,
			LoginExpired: true,
		},
	}
}

func loadEmailConfig() *emailConfig {
	cfg := defaultEmailConfig()
	raw, err := os.ReadFile(emailConfigPath())
	if err != nil {
		return cfg
	}
	if err := json.Unmarshal(raw, cfg); err != nil {
		return defaultEmailConfig()
	}
	return cfg
}

func currentEmailConfig() *emailConfig {
	emailCfgMu.RLock()
	cfg := emailCfg
	emailCfgMu.RUnlock()
	if cfg != nil {
		copy := *cfg
		return &copy
	}
	cfg = loadEmailConfig()
	emailCfgMu.Lock()
	if emailCfg == nil {
		emailCfg = cfg
	}
	copy := *emailCfg
	emailCfgMu.Unlock()
	return &copy
}

func saveEmailConfig(cfg *emailConfig) error {
	if cfg == nil {
		return fmt.Errorf("邮件配置为空")
	}
	cfg = cloneEmailConfig(cfg)
	cfg.Provider = strings.ToLower(strings.TrimSpace(cfg.Provider))
	cfg.From = strings.TrimSpace(cfg.From)
	cfg.To = strings.TrimSpace(cfg.To)
	cfg.SMTPHost = strings.TrimSpace(cfg.SMTPHost)
	cfg.Username = strings.TrimSpace(cfg.Username)
	cfg.Security = strings.ToLower(strings.TrimSpace(cfg.Security))
	if cfg.SMTPPort == 0 {
		if cfg.Security == "starttls" {
			cfg.SMTPPort = 587
		} else {
			cfg.SMTPPort = 465
		}
	}
	if cfg.Enabled && cfg.Password != "" && emailConfigHasTransport(cfg) {
		if err := validateEmailConfig(cfg); err != nil {
			return err
		}
	}
	raw, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	if err := fsutil.WriteFileAtomic(emailConfigPath(), raw, 0o600); err != nil {
		return err
	}
	emailCfgMu.Lock()
	emailCfg = cfg
	emailCfgMu.Unlock()
	return nil
}

func cloneEmailConfig(cfg *emailConfig) *emailConfig {
	if cfg == nil {
		return defaultEmailConfig()
	}
	copy := *cfg
	return &copy
}

func emailConfigHasTransport(cfg *emailConfig) bool {
	return cfg != nil && (cfg.From != "" || cfg.To != "" || cfg.SMTPHost != "" || cfg.Username != "" || cfg.Password != "")
}

func emailConfigResponse(cfg *emailConfig) map[string]any {
	if cfg == nil {
		cfg = defaultEmailConfig()
	}
	return map[string]any{
		"enabled":      cfg.Enabled,
		"provider":     cfg.Provider,
		"from":         cfg.From,
		"to":           cfg.To,
		"smtp_host":    cfg.SMTPHost,
		"smtp_port":    cfg.SMTPPort,
		"security":     cfg.Security,
		"username":     cfg.Username,
		"has_password": strings.TrimSpace(cfg.Password) != "",
		"events":       cfg.Events,
	}
}

func validateEmailConfig(cfg *emailConfig) error {
	if cfg == nil {
		return fmt.Errorf("邮件配置为空")
	}
	if _, err := parseOneEmailAddress(cfg.From); err != nil {
		return fmt.Errorf("发件邮箱无效")
	}
	if _, err := parseEmailRecipients(cfg.To); err != nil {
		return err
	}
	if cfg.SMTPHost == "" || strings.ContainsAny(cfg.SMTPHost, " \r\n/\\") {
		return fmt.Errorf("SMTP 服务器地址无效")
	}
	if cfg.SMTPPort < 1 || cfg.SMTPPort > 65535 {
		return fmt.Errorf("SMTP 端口必须在 1–65535 之间")
	}
	switch cfg.Security {
	case "smtps", "starttls":
	default:
		return fmt.Errorf("SMTP 安全方式请选择 SMTPS 或 STARTTLS")
	}
	if strings.TrimSpace(cfg.Username) == "" {
		return fmt.Errorf("SMTP 认证账号不能为空")
	}
	if strings.TrimSpace(cfg.Password) == "" {
		return fmt.Errorf("SMTP 授权码或应用专用密码不能为空")
	}
	return nil
}

func parseOneEmailAddress(raw string) (*mail.Address, error) {
	if strings.ContainsAny(raw, "\r\n") {
		return nil, fmt.Errorf("邮箱地址包含非法换行")
	}
	addr, err := mail.ParseAddress(strings.TrimSpace(raw))
	if err != nil || addr.Address == "" || strings.ContainsAny(addr.Address, "\r\n") {
		return nil, fmt.Errorf("邮箱地址无效")
	}
	return addr, nil
}

func parseEmailRecipients(raw string) ([]*mail.Address, error) {
	parts := strings.FieldsFunc(strings.ReplaceAll(raw, ";", ","), func(r rune) bool { return r == ',' })
	if len(parts) == 0 {
		return nil, fmt.Errorf("收件邮箱不能为空")
	}
	addresses := make([]*mail.Address, 0, len(parts))
	for _, part := range parts {
		addr, err := parseOneEmailAddress(part)
		if err != nil {
			return nil, fmt.Errorf("收件邮箱列表中有无效地址")
		}
		addresses = append(addresses, addr)
	}
	return addresses, nil
}

type smtpLoginAuth struct {
	username string
	password string
	host     string
}

func supportsSMTPAuth(server *smtp.ServerInfo, mechanism string) bool {
	if server == nil {
		return false
	}
	for _, supported := range server.Auth {
		if strings.EqualFold(supported, mechanism) {
			return true
		}
	}
	return false
}

func (a *smtpLoginAuth) Start(server *smtp.ServerInfo) (string, []byte, error) {
	if !strings.EqualFold(server.Name, a.host) {
		return "", nil, fmt.Errorf("SMTP 服务器名称不匹配")
	}
	if supportsSMTPAuth(server, "PLAIN") {
		payload := append([]byte{0}, []byte(a.username)...)
		payload = append(payload, 0)
		payload = append(payload, []byte(a.password)...)
		return "PLAIN", payload, nil
	}
	if supportsSMTPAuth(server, "LOGIN") {
		return "LOGIN", nil, nil
	}
	return "", nil, fmt.Errorf("SMTP 服务器未提供 PLAIN 或 LOGIN 认证方式")
}

func (a *smtpLoginAuth) Next(fromServer []byte, more bool) ([]byte, error) {
	if !more {
		return nil, nil
	}
	challenge, err := base64.StdEncoding.DecodeString(strings.TrimSpace(string(fromServer)))
	if err != nil {
		challenge = fromServer
	}
	prompt := strings.ToLower(string(challenge))
	switch {
	case strings.Contains(prompt, "user"):
		return []byte(a.username), nil
	case strings.Contains(prompt, "pass"):
		return []byte(a.password), nil
	default:
		return nil, fmt.Errorf("SMTP LOGIN 认证挑战无法识别")
	}
}

func sendSMTPEmail(cfg *emailConfig, subject, body string) error {
	if err := validateEmailConfig(cfg); err != nil {
		return err
	}
	from, _ := parseOneEmailAddress(cfg.From)
	recipients, _ := parseEmailRecipients(cfg.To)
	host := strings.TrimSpace(cfg.SMTPHost)
	address := net.JoinHostPort(host, strconv.Itoa(cfg.SMTPPort))

	dialer := &net.Dialer{Timeout: 15 * time.Second}
	conn, err := dialer.Dial("tcp", address)
	if err != nil {
		return fmt.Errorf("无法连接 SMTP 服务器 %s:%d", host, cfg.SMTPPort)
	}
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(30 * time.Second))

	if cfg.Security == "smtps" {
		tlsConn := tls.Client(conn, &tls.Config{ServerName: host, MinVersion: tls.VersionTLS12})
		if err := tlsConn.Handshake(); err != nil {
			return fmt.Errorf("与 SMTP 服务器建立 TLS 连接失败")
		}
		conn = tlsConn
	}

	client, err := smtp.NewClient(conn, host)
	if err != nil {
		return fmt.Errorf("SMTP 握手失败")
	}
	defer client.Close()

	if cfg.Security == "starttls" {
		if ok, _ := client.Extension("STARTTLS"); !ok {
			return fmt.Errorf("SMTP 服务器不支持 STARTTLS")
		}
		if err := client.StartTLS(&tls.Config{ServerName: host, MinVersion: tls.VersionTLS12}); err != nil {
			return fmt.Errorf("SMTP STARTTLS 握手失败")
		}
	}
	if err := client.Auth(&smtpLoginAuth{username: cfg.Username, password: cfg.Password, host: host}); err != nil {
		return fmt.Errorf("SMTP 认证失败，请检查邮箱授权码及认证账号")
	}
	if err := client.Mail(from.Address); err != nil {
		return fmt.Errorf("SMTP 拒绝发件地址")
	}
	for _, recipient := range recipients {
		if err := client.Rcpt(recipient.Address); err != nil {
			return fmt.Errorf("SMTP 拒绝一个或多个收件地址")
		}
	}
	w, err := client.Data()
	if err != nil {
		return fmt.Errorf("SMTP 无法开始发送邮件")
	}
	message := buildEmailMessage(from, recipients, subject, body)
	if _, err := w.Write(message); err != nil {
		_ = w.Close()
		return fmt.Errorf("写入邮件内容失败")
	}
	if err := w.Close(); err != nil {
		return fmt.Errorf("SMTP 邮件提交失败")
	}
	_ = client.Quit()
	return nil
}

func buildEmailMessage(from *mail.Address, recipients []*mail.Address, subject, body string) []byte {
	var b strings.Builder
	b.WriteString("From: ")
	b.WriteString(from.String())
	b.WriteString("\r\nTo: ")
	for i, recipient := range recipients {
		if i > 0 {
			b.WriteString(", ")
		}
		b.WriteString(recipient.String())
	}
	b.WriteString("\r\nDate: ")
	b.WriteString(time.Now().Format(time.RFC1123Z))
	b.WriteString("\r\nSubject: ")
	b.WriteString(mime.QEncoding.Encode("UTF-8", strings.ReplaceAll(subject, "\r", " ")))
	b.WriteString("\r\nMIME-Version: 1.0\r\nContent-Type: text/plain; charset=UTF-8\r\nContent-Transfer-Encoding: quoted-printable\r\n\r\n")
	body = strings.ReplaceAll(body, "\r\n", "\n")
	body = strings.ReplaceAll(body, "\r", "\n")
	body = strings.ReplaceAll(body, "\n", "\r\n")
	writer := quotedprintable.NewWriter(&b)
	_, _ = writer.Write([]byte(body))
	_ = writer.Close()
	return []byte(b.String())
}

func producesPointsTask(name string) bool {
	switch name {
	case "daily", "weekly", "grape", "gallery-publish", "cloud-practice", "harmony-star-run":
		return true
	}
	return false
}

func (s *Server) notifyJobDone(n *jobNotify) {
	if n == nil || !producesPointsTask(n.Name) {
		return
	}
	cfg := currentEmailConfig()
	if cfg == nil || !cfg.Enabled || cfg.SMTPHost == "" || cfg.From == "" || cfg.To == "" || cfg.Password == "" {
		return
	}

	status, event := taskEmailStatus(n.Result, n.ErrMsg)
	if !emailEventEnabled(cfg.Events, event) {
		return
	}

	beanLines, beanTotal, beanAny := s.emailBeanLines(n)
	var b strings.Builder
	b.WriteString(n.Label + " " + status + LF)
	if n.PointCaption != "" {
		b.WriteString(n.PointCaption + "：" + LF)
	}
	for _, line := range beanLines {
		b.WriteString("  " + line.Label + "：")
		if line.OK {
			b.WriteString(strconv.Itoa(line.Beans))
		} else {
			b.WriteString("—（未知）")
		}
		b.WriteString(LF)
	}
	if len(n.TaskReports) > 0 {
		b.WriteString("本轮任务核对：" + LF)
		for _, report := range n.TaskReports {
			b.WriteString("  " + report.AccountLabel + "｜" + report.TaskName + "｜" + report.Status + "｜积分 ")
			if report.PointsKnown {
				b.WriteString("+" + strconv.Itoa(report.RewardPoints))
			} else {
				b.WriteString("未知")
			}
			b.WriteString(LF)
		}
	}
	if len(beanLines) > 1 && beanAny {
		if allBeansKnown(beanLines) {
			b.WriteString(fmt.Sprintf("  合计：%d", beanTotal))
		} else {
			b.WriteString(fmt.Sprintf("  已知部分合计：%d（含未知账号）", beanTotal))
		}
		b.WriteString(LF)
	}
	if n.ErrMsg != "" {
		b.WriteString("错误：" + clipStr(n.ErrMsg, 160) + LF)
	}
	if msg, ok := n.Result["msg"].(string); ok && msg != "" {
		b.WriteString(msg + LF)
	}
	fmt.Fprintf(&b, "耗时：%s%s时间：%s", n.Elapsed.Round(time.Second), LF, time.Now().Format("2006-01-02 15:04:05"))
	subject := fmt.Sprintf("[hwcloud] %s %s", n.Label, status)
	if n.FinalReview {
		subject = fmt.Sprintf("[hwcloud] %s 最终复核：%s", n.Label, status)
	}
	if err := sendSMTPEmail(cfg, subject, b.String()); err != nil {
		svcLog("[email] 发送失败（%s）：%v", event, err)
		return
	}
	svcLog("[email] 已发送（%s）：%s", event, n.Label)
}

func taskEmailStatus(result map[string]any, errMsg string) (status, event string) {
	switch {
	case errMsg != "" || resultFailed(result):
		return "失败", "task_fail"
	case resultPending(result):
		return "待同步", "task_pending"
	default:
		return "成功", "task_done"
	}
}

func emailEventEnabled(events emailEvents, event string) bool {
	switch event {
	case "task_done":
		return events.TaskDone
	case "task_fail":
		return events.TaskFail
	case "task_pending":
		return events.TaskPending
	case "login_expired":
		return events.LoginExpired
	}
	return false
}

func (s *Server) emailBeanLines(n *jobNotify) (lines []beanLine, total int, anyOK bool) {
	if n.PointSnapshot != nil {
		lines = append(lines, n.PointSnapshot...)
		for _, line := range lines {
			if line.OK {
				total += line.Beans
				anyOK = true
			}
		}
		return lines, total, anyOK
	}
	if n.Account != batchAllID {
		label := accountLabelForNotify(s, n.Account)
		beans, ok := s.beansForNotify(n.Account)
		return []beanLine{{Label: label, Beans: beans, OK: ok}}, beans, ok
	}

	selected := map[string]bool{}
	if raw, err := json.Marshal(n.Result["accounts"]); err == nil {
		var accounts []struct {
			ID string `json:"id"`
		}
		if json.Unmarshal(raw, &accounts) == nil {
			for _, account := range accounts {
				selected[account.ID] = true
			}
		}
	}
	accounts := s.store.List()
	lines = make([]beanLine, 0, len(accounts))
	for _, acc := range accounts {
		if len(selected) > 0 && !selected[acc.ID] {
			continue
		}
		label := acc.ID
		if acc.Remark != "" {
			label = acc.Remark + "(" + acc.ID + ")"
		}
		beans, ok := s.beansForNotify(acc.ID)
		lines = append(lines, beanLine{Label: label, Beans: beans, OK: ok})
		if ok {
			total += beans
			anyOK = true
		}
	}
	return lines, total, anyOK
}

func jobNotifyAccountIDs(s *Server, n *jobNotify) []string {
	if n == nil {
		return nil
	}
	if n.Account != batchAllID {
		if n.Account == "" {
			return nil
		}
		return []string{n.Account}
	}
	selected := map[string]bool{}
	if raw, err := json.Marshal(n.Result["accounts"]); err == nil {
		var accounts []struct {
			ID string `json:"id"`
		}
		if json.Unmarshal(raw, &accounts) == nil {
			for _, account := range accounts {
				if account.ID != "" {
					selected[account.ID] = true
				}
			}
		}
	}
	if len(selected) == 0 {
		for _, account := range s.store.List() {
			selected[account.ID] = true
		}
	}
	ids := make([]string, 0, len(selected))
	for id := range selected {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	return ids
}

func (s *Server) cachedBeanLines(n *jobNotify) []beanLine {
	ids := jobNotifyAccountIDs(s, n)
	lines := make([]beanLine, 0, len(ids))
	for _, id := range ids {
		label := accountLabelForNotify(s, id)
		entry, ok := cachedPointsEntry(id)
		lines = append(lines, beanLine{Label: label, Beans: entry.Points, OK: ok})
	}
	return lines
}

func (s *Server) notify(event, title, content string) {
	cfg := currentEmailConfig()
	if cfg == nil || !cfg.Enabled || !emailEventEnabled(cfg.Events, event) {
		return
	}
	if cfg.SMTPHost == "" || cfg.From == "" || cfg.To == "" || cfg.Password == "" {
		return
	}
	if err := sendSMTPEmail(cfg, title, content); err != nil {
		svcLog("[email] 发送失败（%s）：%v", event, err)
		return
	}
	svcLog("[email] 已发送（%s）：%s", event, title)
}

func (s *Server) handleEmailGet(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, emailConfigResponse(currentEmailConfig()))
}

func (s *Server) handleEmailSave(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var req struct {
		Enabled       *bool        `json:"enabled"`
		Provider      string       `json:"provider"`
		From          string       `json:"from"`
		To            string       `json:"to"`
		SMTPHost      string       `json:"smtp_host"`
		SMTPPort      int          `json:"smtp_port"`
		Security      string       `json:"security"`
		Username      string       `json:"username"`
		Password      string       `json:"password"`
		ClearPassword bool         `json:"clear_password"`
		Events        *emailEvents `json:"events"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 16*1024)).Decode(&req); err != nil {
		writeJSONStatus(w, http.StatusBadRequest, map[string]any{"error": "邮件配置格式无效"})
		return
	}
	cfg := currentEmailConfig()
	if req.Enabled != nil {
		cfg.Enabled = *req.Enabled
	}
	cfg.Provider = req.Provider
	cfg.From = req.From
	cfg.To = req.To
	cfg.SMTPHost = req.SMTPHost
	cfg.SMTPPort = req.SMTPPort
	cfg.Security = req.Security
	cfg.Username = req.Username
	if req.ClearPassword {
		cfg.Password = ""
	} else if strings.TrimSpace(req.Password) != "" {
		cfg.Password = req.Password
	}
	if req.Events != nil {
		cfg.Events = *req.Events
	}
	if err := saveEmailConfig(cfg); err != nil {
		writeJSONStatus(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}
	svcLog("[email] 配置已保存（enabled=%v has_password=%v provider=%s）", cfg.Enabled, cfg.Password != "", cfg.Provider)
	writeJSON(w, map[string]any{"ok": true})
}

func (s *Server) handleEmailTest(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var req struct {
		Enabled  bool        `json:"enabled"`
		Provider string      `json:"provider"`
		From     string      `json:"from"`
		To       string      `json:"to"`
		SMTPHost string      `json:"smtp_host"`
		SMTPPort int         `json:"smtp_port"`
		Security string      `json:"security"`
		Username string      `json:"username"`
		Password string      `json:"password"`
		Events   emailEvents `json:"events"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 16*1024)).Decode(&req); err != nil {
		writeJSONStatus(w, http.StatusBadRequest, map[string]any{"error": "邮件配置格式无效"})
		return
	}
	cfg := currentEmailConfig()
	cfg.Enabled = req.Enabled
	cfg.Provider = req.Provider
	cfg.From = req.From
	cfg.To = req.To
	cfg.SMTPHost = req.SMTPHost
	cfg.SMTPPort = req.SMTPPort
	cfg.Security = req.Security
	cfg.Username = req.Username
	cfg.Events = req.Events
	if strings.TrimSpace(req.Password) != "" {
		cfg.Password = req.Password
	}
	if err := validateEmailConfig(cfg); err != nil {
		writeJSONStatus(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}
	content := fmt.Sprintf("这是一封 hwcloud 邮件通知测试。\n\n发送时间：%s\n如果收到此邮件，SMTP 配置可正常发送。", time.Now().Format("2006-01-02 15:04:05"))
	if err := sendSMTPEmail(cfg, "[hwcloud] 邮件通知测试", content); err != nil {
		svcLog("[email] 测试邮件发送失败：%v", err)
		writeJSONStatus(w, http.StatusBadGateway, map[string]any{"error": err.Error()})
		return
	}
	svcLog("[email] 测试邮件已发送")
	writeJSON(w, map[string]any{"ok": true, "msg": "测试邮件已提交，请检查收件箱和垃圾邮件箱"})
}
