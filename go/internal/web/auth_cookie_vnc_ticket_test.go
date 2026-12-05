package web

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestCookieOptionsFollowRequestScheme(t *testing.T) {
	tests := []struct {
		name     string
		request  *http.Request
		secure   bool
		sameSite http.SameSite
	}{
		{
			name:     "plain HTTP",
			request:  httptest.NewRequest(http.MethodGet, "http://panel.example.test/", nil),
			secure:   false,
			sameSite: http.SameSiteLaxMode,
		},
		{
			name:     "direct HTTPS",
			request:  httptest.NewRequest(http.MethodGet, "https://panel.example.test/", nil),
			secure:   true,
			sameSite: http.SameSiteNoneMode,
		},
		{
			name: "HTTPS behind reverse proxy",
			request: func() *http.Request {
				r := httptest.NewRequest(http.MethodGet, "http://panel.example.test/", nil)
				r.Header.Set("X-Forwarded-Proto", "https")
				return r
			}(),
			secure:   true,
			sameSite: http.SameSiteNoneMode,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, _, httpOnly, secure, path, sameSite := cookieOpts(tc.request)
			if !httpOnly || path != "/" {
				t.Fatalf("unexpected cookie options: httpOnly=%v path=%q", httpOnly, path)
			}
			if secure != tc.secure || sameSite != tc.sameSite {
				t.Fatalf("secure=%v sameSite=%v, want secure=%v sameSite=%v", secure, sameSite, tc.secure, tc.sameSite)
			}
		})
	}
}

func TestVNCWSTicketIsSingleUseAndUpgradeOnly(t *testing.T) {
	s := &Server{
		auth: &auth{
			users:  map[string]string{"admin": "hash"},
			tokens: map[string]tokenInfo{},
		},
		vncTickets: map[string]time.Time{},
	}
	ticket, err := s.issueVNCWSTicket()
	if err != nil {
		t.Fatalf("issue ticket: %v", err)
	}

	request := httptest.NewRequest(http.MethodGet, "/websockify?ticket="+ticket, nil)
	if s.authorizeVNCWebSocket(request) {
		t.Fatal("ticket authorized a normal HTTP request without websocket upgrade")
	}

	request.Header.Set("Connection", "keep-alive, Upgrade")
	request.Header.Set("Upgrade", "websocket")
	if !s.authorizeVNCWebSocket(request) {
		t.Fatal("valid websocket upgrade ticket was rejected")
	}
	if s.authorizeVNCWebSocket(request) {
		t.Fatal("ticket was accepted more than once")
	}
}

func TestExpiredVNCWSTicketIsRejected(t *testing.T) {
	s := &Server{vncTickets: map[string]time.Time{"expired": time.Now().Add(-time.Second)}}
	if s.consumeVNCWSTicket("expired") {
		t.Fatal("expired ticket was accepted")
	}
	if _, ok := s.vncTickets["expired"]; ok {
		t.Fatal("expired ticket was not removed")
	}
}
