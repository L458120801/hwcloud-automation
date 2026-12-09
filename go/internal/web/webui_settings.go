package web

import (
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"net/netip"
	"os"
	"path/filepath"
	"strings"

	"hwcloud/internal/config"
)

type webUISettings struct {
	BypassAuthSubnetWhitelistEnabled bool   `json:"bypass_auth_subnet_whitelist_enabled"`
	BypassAuthSubnetWhitelist        string `json:"bypass_auth_subnet_whitelist"`
	TrustedReverseProxies            string `json:"trusted_reverse_proxies"`
}

func (a *auth) webUISettingsPath() string {
	return filepath.Join(config.Root(), "state", "webui_config.json")
}

func (a *auth) loadWebUISettings() {
	data, err := os.ReadFile(a.webUISettingsPath())
	if err != nil {
		if !os.IsNotExist(err) {
			a.webUISettingsErr = fmt.Errorf("读取 WebUI 配置失败: %w", err)
		}
		return
	}

	var settings webUISettings
	if err := json.Unmarshal(data, &settings); err != nil {
		a.webUISettingsErr = fmt.Errorf("WebUI 配置解析失败: %w", err)
		return
	}
	whitelist, normalizedWhitelist, err := parseIPPrefixList(settings.BypassAuthSubnetWhitelist)
	if err != nil {
		a.webUISettingsErr = fmt.Errorf("白名单配置无效: %w", err)
		return
	}
	proxies, normalizedProxies, err := parseIPPrefixList(settings.TrustedReverseProxies)
	if err != nil {
		a.webUISettingsErr = fmt.Errorf("可信代理配置无效: %w", err)
		return
	}
	settings.BypassAuthSubnetWhitelist = normalizedWhitelist
	settings.TrustedReverseProxies = normalizedProxies
	a.webUISettings = settings
	a.webUIWhitelist = whitelist
	a.trustedProxies = proxies
}

func (a *auth) currentWebUISettings() (webUISettings, error) {
	a.webUISettingsMu.RLock()
	defer a.webUISettingsMu.RUnlock()
	return a.webUISettings, a.webUISettingsErr
}

func (a *auth) saveWebUISettings(settings webUISettings) error {
	whitelist, normalizedWhitelist, err := parseIPPrefixList(settings.BypassAuthSubnetWhitelist)
	if err != nil {
		return fmt.Errorf("白名单配置无效: %w", err)
	}
	proxies, normalizedProxies, err := parseIPPrefixList(settings.TrustedReverseProxies)
	if err != nil {
		return fmt.Errorf("可信代理配置无效: %w", err)
	}
	settings.BypassAuthSubnetWhitelist = normalizedWhitelist
	settings.TrustedReverseProxies = normalizedProxies
	data, err := json.MarshalIndent(settings, "", "  ")
	if err != nil {
		return err
	}

	a.webUISettingsMu.Lock()
	defer a.webUISettingsMu.Unlock()
	if err := writeFileAtomic(a.webUISettingsPath(), data, 0o600); err != nil {
		return err
	}
	a.webUISettings = settings
	a.webUIWhitelist = whitelist
	a.trustedProxies = proxies
	a.webUISettingsErr = nil
	return nil
}

func parseIPPrefixList(raw string) ([]netip.Prefix, string, error) {
	prefixes := make([]netip.Prefix, 0)
	entries := make([]string, 0)
	seen := map[netip.Prefix]bool{}
	for _, entry := range strings.FieldsFunc(raw, func(r rune) bool { return r == ',' || r == '\n' || r == '\r' }) {
		entry = strings.TrimSpace(entry)
		if entry == "" {
			continue
		}
		prefix, err := parseIPPrefix(entry)
		if err != nil {
			return nil, "", fmt.Errorf("%q 不是有效的 IP 地址或 CIDR", entry)
		}
		if seen[prefix] {
			continue
		}
		seen[prefix] = true
		prefixes = append(prefixes, prefix)
		entries = append(entries, prefix.String())
	}
	return prefixes, strings.Join(entries, "\n"), nil
}

func parseIPPrefix(value string) (netip.Prefix, error) {
	if prefix, err := netip.ParsePrefix(value); err == nil {
		addr := prefix.Addr().WithZone("")
		bits := prefix.Bits()
		if addr.Is4In6() {
			if bits < 96 {
				return netip.Prefix{}, fmt.Errorf("IPv4-mapped IPv6 prefix is too broad")
			}
			addr = addr.Unmap()
			bits -= 96
		}
		return netip.PrefixFrom(addr, bits).Masked(), nil
	}
	addr, err := netip.ParseAddr(value)
	if err != nil {
		return netip.Prefix{}, err
	}
	addr = addr.WithZone("").Unmap()
	return netip.PrefixFrom(addr, addr.BitLen()), nil
}

func parseRequestIP(value string) (netip.Addr, bool) {
	if host, _, err := net.SplitHostPort(value); err == nil {
		value = host
	}
	value = strings.TrimPrefix(strings.TrimSuffix(value, "]"), "[")
	addr, err := netip.ParseAddr(value)
	if err != nil {
		return netip.Addr{}, false
	}
	return addr.WithZone("").Unmap(), true
}

func ipMatchesPrefixes(addr netip.Addr, prefixes []netip.Prefix) bool {
	for _, prefix := range prefixes {
		if prefix.Contains(addr) {
			return true
		}
	}
	return false
}

func (a *auth) authBypassed(r *http.Request) bool {
	peer, ok := parseRequestIP(r.RemoteAddr)
	if !ok {
		return false
	}

	a.webUISettingsMu.RLock()
	defer a.webUISettingsMu.RUnlock()
	if a.webUISettingsErr != nil || !a.webUISettings.BypassAuthSubnetWhitelistEnabled {
		return false
	}

	client := peer
	if ipMatchesPrefixes(peer, a.trustedProxies) {
		forwarded := strings.Join(r.Header.Values("X-Forwarded-For"), ",")
		if forwarded != "" {
			chain := make([]netip.Addr, 0)
			valid := true
			for _, value := range strings.Split(forwarded, ",") {
				addr, ok := parseRequestIP(strings.TrimSpace(value))
				if !ok {
					valid = false
					break
				}
				chain = append(chain, addr)
			}
			if valid {
				for i := len(chain) - 1; i >= 0 && ipMatchesPrefixes(client, a.trustedProxies); i-- {
					client = chain[i]
				}
			}
		}
	}
	return ipMatchesPrefixes(client, a.webUIWhitelist)
}

func (s *Server) handleWebUISettings(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		settings, err := s.auth.currentWebUISettings()
		if err != nil {
			writeJSON(w, map[string]any{
				"settings": settings,
				"error":    err.Error(),
			})
			return
		}
		writeJSON(w, settings)
		return
	}
	if r.Method != http.MethodPut {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if !sameOrigin(r) {
		writeJSONStatus(w, http.StatusForbidden, map[string]any{"error": "跨站请求已拒绝"})
		return
	}

	var settings webUISettings
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 16*1024)).Decode(&settings); err != nil {
		writeJSONStatus(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}
	if err := s.auth.saveWebUISettings(settings); err != nil {
		writeJSONStatus(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}
	updated, _ := s.auth.currentWebUISettings()
	writeJSON(w, updated)
}
