package server

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestBrowserProtection(t *testing.T) {
	ok := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {})
	h := browserProtection(ok, []string{"music.example.com"}, []string{"https://ui.example.com"})

	for _, tc := range []struct {
		name, method, host, origin string
		want                       int
	}{
		{"ip", http.MethodPost, "192.168.1.5:8080", "", http.StatusOK},
		{"single label", http.MethodGet, "subsd:8080", "", http.StatusOK},
		{"listed domain", http.MethodGet, "music.example.com", "", http.StatusOK},
		{"rebinding domain", http.MethodGet, "evil.example.net", "", http.StatusForbidden},
		{"cross-site write", http.MethodPost, "localhost", "https://evil.example.net", http.StatusForbidden},
		{"trusted origin write", http.MethodPost, "localhost", "https://ui.example.com", http.StatusOK},
		{"cross-site read", http.MethodGet, "localhost", "https://evil.example.net", http.StatusOK},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := httptest.NewRequest(tc.method, "/api/v1/play", nil)
			r.Host = tc.host
			if tc.origin != "" {
				r.Header.Set("Origin", tc.origin)
				r.Header.Set("Sec-Fetch-Site", "cross-site")
			}
			w := httptest.NewRecorder()
			h.ServeHTTP(w, r)
			if w.Code != tc.want {
				t.Errorf("got %d, want %d", w.Code, tc.want)
			}
		})
	}
}

func TestCheckWSOrigin(t *testing.T) {
	s := &Server{corsOrigins: "https://ui.example.com"}
	for origin, want := range map[string]bool{
		"":                         true,
		"http://localhost:8080":    true,
		"https://ui.example.com":   true,
		"https://evil.example.net": false,
	} {
		r := httptest.NewRequest(http.MethodGet, "/api/v1/ws", nil)
		r.Host = "localhost:8080"
		if origin != "" {
			r.Header.Set("Origin", origin)
		}
		if got := s.checkWSOrigin(r); got != want {
			t.Errorf("origin %q: got %v, want %v", origin, got, want)
		}
	}
}

func TestConfigValidate(t *testing.T) {
	for _, tc := range []struct {
		cfg     Config
		wantErr bool
	}{
		{Config{}, false},
		{Config{CORSOrigins: "https://ui.example.com, http://localhost:5173"}, false},
		{Config{CORSOrigins: "*"}, true},
		{Config{CORSOrigins: "*", Token: "t"}, false},
		{Config{CORSOrigins: "ui.example.com"}, true},
		{Config{CORSOrigins: "https://*.example.com"}, true},
	} {
		if err := tc.cfg.Validate(); (err != nil) != tc.wantErr {
			t.Errorf("%+v: err = %v, wantErr %v", tc.cfg, err, tc.wantErr)
		}
	}
}
