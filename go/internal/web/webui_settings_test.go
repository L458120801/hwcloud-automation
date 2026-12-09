package web

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"path/filepath"
	"runtime"
	"sync"
	"testing"
)

func TestParseIPPrefixList(t *testing.T) {
	prefixes, normalized, err := parseIPPrefixList("192.168.1.12, 192.168.1.0/24\n2001:db8::1")
	if err != nil {
		t.Fatal(err)
	}
	if len(prefixes) != 3 || normalized != "192.168.1.12/32\n192.168.1.0/24\n2001:db8::1/128" {
		t.Fatalf("got prefixes=%v normalized=%q", prefixes, normalized)
	}
	if _, _, err := parseIPPrefixList("192.168.1.0/24,not-an-ip"); err == nil {
		t.Fatal("invalid subnet must be rejected")
	}
}

func TestAuthBypassedUsesPeerAndTrustedForwardedClient(t *testing.T) {
	a := &auth{
		webUISettings:  webUISettings{BypassAuthSubnetWhitelistEnabled: true},
		webUIWhitelist: []netip.Prefix{netip.MustParsePrefix("192.168.1.0/24")},
		trustedProxies: []netip.Prefix{netip.MustParsePrefix("127.0.0.0/8")},
	}

	direct := httptest.NewRequest("GET", "/", nil)
	direct.RemoteAddr = "192.168.1.20:1234"
	if !a.authBypassed(direct) {
		t.Fatal("whitelisted direct client was rejected")
	}

	spoofed := httptest.NewRequest("GET", "/", nil)
	spoofed.RemoteAddr = "198.51.100.20:1234"
	spoofed.Header.Set("X-Forwarded-For", "192.168.1.30")
	if a.authBypassed(spoofed) {
		t.Fatal("untrusted client spoofed X-Forwarded-For")
	}

	proxied := httptest.NewRequest("GET", "/", nil)
	proxied.RemoteAddr = "127.0.0.1:8080"
	proxied.Header.Set("X-Forwarded-For", "192.168.1.40")
	if !a.authBypassed(proxied) {
		t.Fatal("trusted proxy's whitelisted client was rejected")
	}

	proxyChain := httptest.NewRequest("GET", "/", nil)
	proxyChain.RemoteAddr = "127.0.0.1:8080"
	proxyChain.Header.Set("X-Forwarded-For", "192.168.1.50, 127.0.0.2")
	if !a.authBypassed(proxyChain) {
		t.Fatal("trusted proxy chain's whitelisted client was rejected")
	}
}

func TestRequireAuthAllowsWhitelistedUIRequestsOnly(t *testing.T) {
	a := &auth{
		users:  map[string]string{"admin": "hash"},
		tokens: map[string]tokenInfo{},
		webUISettings: webUISettings{
			BypassAuthSubnetWhitelistEnabled: true,
		},
		webUIWhitelist: []netip.Prefix{netip.MustParsePrefix("192.168.1.0/24")},
	}
	handler := a.requireAuth(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}))

	allowed := httptest.NewRequest("GET", "/api/accounts", nil)
	allowed.RemoteAddr = "192.168.1.5:1234"
	allowedResponse := httptest.NewRecorder()
	handler.ServeHTTP(allowedResponse, allowed)
	if allowedResponse.Code != http.StatusNoContent {
		t.Fatalf("whitelisted request status = %d, want %d", allowedResponse.Code, http.StatusNoContent)
	}

	denied := httptest.NewRequest("GET", "/api/accounts", nil)
	denied.RemoteAddr = "198.51.100.5:1234"
	deniedResponse := httptest.NewRecorder()
	handler.ServeHTTP(deniedResponse, denied)
	if deniedResponse.Code != http.StatusUnauthorized {
		t.Fatalf("non-whitelisted request status = %d, want %d", deniedResponse.Code, http.StatusUnauthorized)
	}

	strict := a.requireSession(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}))
	strictResponse := httptest.NewRecorder()
	strict.ServeHTTP(strictResponse, allowed)
	if strictResponse.Code != http.StatusUnauthorized {
		t.Fatalf("whitelisted strict-session request status = %d, want %d", strictResponse.Code, http.StatusUnauthorized)
	}
}

func TestVNCWebSocketAllowsWhitelistedAddress(t *testing.T) {
	s := &Server{auth: &auth{
		users:  map[string]string{"admin": "hash"},
		tokens: map[string]tokenInfo{},
		webUISettings: webUISettings{
			BypassAuthSubnetWhitelistEnabled: true,
		},
		webUIWhitelist: []netip.Prefix{netip.MustParsePrefix("192.168.1.0/24")},
	}}
	request := httptest.NewRequest("GET", "/websockify", nil)
	request.RemoteAddr = "192.168.1.8:1234"
	request.Header.Set("Connection", "Upgrade")
	request.Header.Set("Upgrade", "websocket")
	if !s.authorizeVNCWebSocket(request) {
		t.Fatal("whitelisted client was rejected by VNC websocket auth")
	}
}

func TestConcurrentAddUserAndCredentialUpdatePersist(t *testing.T) {
	const addCount = 32
	dir := t.TempDir()
	a := &auth{
		users:              map[string]string{"current": hashPassword("current", "old-password")},
		tokens:             map[string]tokenInfo{},
		usersPathOverride:  filepath.Join(dir, usersFile),
		tokensPathOverride: filepath.Join(dir, tokensFile),
	}
	if err := a.saveUsers(); err != nil {
		t.Fatal(err)
	}

	start := make(chan struct{})
	errs := make(chan error, addCount+1)
	var wg sync.WaitGroup
	for i := range addCount {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			errs <- a.addUser(fmt.Sprintf("added-%02d", i), "added-password")
		}()
	}
	wg.Add(1)
	go func() {
		defer wg.Done()
		<-start
		errs <- a.updateCredentials("current", "old-password", "renamed", "new-password")
	}()

	close(start)
	wg.Wait()
	close(errs)
	for err := range errs {
		if err != nil {
			t.Fatal(err)
		}
	}

	reloaded := &auth{users: map[string]string{}, usersPathOverride: a.usersPathOverride}
	reloaded.loadUsers()
	if !reloaded.check("renamed", "new-password") {
		t.Fatal("credential update was lost after reloading panel_users.json")
	}
	if reloaded.check("current", "old-password") {
		t.Fatal("old credentials remained after reloading panel_users.json")
	}
	for i := range addCount {
		if !reloaded.check(fmt.Sprintf("added-%02d", i), "added-password") {
			t.Fatalf("concurrent user added-%02d was lost after reloading panel_users.json", i)
		}
	}
}

func TestConcurrentFirstSetupIssuesOneToken(t *testing.T) {
	const attemptCount = 8
	dir := t.TempDir()
	a := &auth{
		users:              map[string]string{},
		tokens:             map[string]tokenInfo{},
		usersPathOverride:  filepath.Join(dir, usersFile),
		tokensPathOverride: filepath.Join(dir, tokensFile),
	}
	type result struct {
		username string
		token    string
		err      error
	}
	start := make(chan struct{})
	results := make(chan result, attemptCount)
	var wg sync.WaitGroup
	for i := range attemptCount {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			username := fmt.Sprintf("initial-%02d", i)
			token, err := a.setup(username, "initial-password")
			results <- result{username: username, token: token, err: err}
		}()
	}
	close(start)
	wg.Wait()
	close(results)

	successes := 0
	for result := range results {
		if result.err != nil {
			continue
		}
		successes++
		if username, ok := a.lookup(result.token); !ok || username != result.username {
			t.Fatalf("setup token username=%q valid=%v, want %q", username, ok, result.username)
		}
	}
	if successes != 1 || len(a.users) != 1 || len(a.tokens) != 1 {
		t.Fatalf("successful setups=%d users=%d tokens=%d, want one each", successes, len(a.users), len(a.tokens))
	}
}

func TestSetupTokenIsRevokedByConcurrentCredentialUpdate(t *testing.T) {
	dir := t.TempDir()
	a := &auth{
		users:              map[string]string{},
		tokens:             map[string]tokenInfo{},
		usersPathOverride:  filepath.Join(dir, usersFile),
		tokensPathOverride: filepath.Join(dir, tokensFile),
	}
	started := make(chan struct{})
	stop := make(chan struct{})
	defer close(stop)
	updated := make(chan error, 1)
	go func() {
		close(started)
		for !a.hasUsers() {
			select {
			case <-stop:
				return
			default:
			}
			runtime.Gosched()
		}
		updated <- a.updateCredentials("initial", "initial-password", "renamed", "new-password")
	}()
	<-started

	token, err := a.setup("initial", "initial-password")
	if err != nil {
		t.Fatal(err)
	}
	if err := <-updated; err != nil {
		t.Fatal(err)
	}
	if _, ok := a.lookup(token); ok {
		t.Fatal("credential update left the token issued by setup valid")
	}

	reloaded := &auth{
		users:              map[string]string{},
		tokens:             map[string]tokenInfo{},
		usersPathOverride:  a.usersPathOverride,
		tokensPathOverride: a.tokensPathOverride,
	}
	reloaded.loadUsers()
	reloaded.loadTokens()
	if _, ok := reloaded.lookup(token); ok {
		t.Fatal("setup token remained valid after reloading panel_tokens.json")
	}
	if !reloaded.check("renamed", "new-password") {
		t.Fatal("credential update was not persisted")
	}
}
