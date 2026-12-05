package server

import (
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"slices"
	"strings"

	"github.com/rs/zerolog/log"
)

// Validate rejects CORS origins which do not mean what they appear to mean.
func (c Config) Validate() error {
	for _, o := range splitList(c.CORSOrigins) {
		if o == "*" {
			if c.Token == "" {
				return errors.New("--cors-origins '*' gives every website access without a token, set --token or list the origins")
			}
			continue
		}
		if strings.Contains(o, "*") {
			return fmt.Errorf("--cors-origins entry %q: wildcards only work as a lone '*'", o)
		}
		if err := http.NewCrossOriginProtection().AddTrustedOrigin(o); err != nil {
			return fmt.Errorf("--cors-origins entry %q is not a valid origin: %w", o, err)
		}
	}
	return nil
}

// browserProtection keeps websites from using a visitor's browser to access a
// server without a token: cross-origin writes are rejected unless the origin
// is listed, and unknown domains are rejected to stop DNS rebinding.
func browserProtection(next http.Handler, allowedHosts, trustedOrigins []string) http.Handler {
	crossOrigin := http.NewCrossOriginProtection()
	for _, o := range trustedOrigins {
		crossOrigin.AddTrustedOrigin(o) //nolint:errcheck,gosec // checked by Config.Validate
	}
	crossOrigin.SetDenyHandler(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		log.Warn().Str("path", r.URL.Path).Str("origin", r.Header.Get("Origin")).Msg("server: rejected cross-origin request")
		writeForbidden(w, "cross-origin request rejected")
	}))
	next = crossOrigin.Handler(next)

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !isAllowedHost(r.Host, allowedHosts) {
			log.Warn().Str("path", r.URL.Path).Str("host", r.Host).Msg("server: rejected request for unknown host")
			writeForbidden(w, fmt.Sprintf("host %q is not allowed, add it to --allowed-hosts", r.Host))
			return
		}
		next.ServeHTTP(w, r)
	})
}

// isAllowedHost rejects domains a website could point at this server to pass
// as same-origin (DNS rebinding). IP addresses, localhost and names without a
// dot can't be used for that.
func isAllowedHost(hostPort string, allowed []string) bool {
	host, _, err := net.SplitHostPort(hostPort)
	if err != nil {
		host = strings.Trim(hostPort, "[]")
	}
	host = strings.ToLower(strings.TrimSuffix(host, "."))

	if _, err := netip.ParseAddr(host); err == nil {
		return true
	}
	return !strings.Contains(host, ".") || strings.HasSuffix(host, ".localhost") ||
		slices.ContainsFunc(allowed, func(name string) bool { return strings.EqualFold(name, host) })
}

// checkWSOrigin allows WebSocket upgrades from non-browser clients, the same
// host and configured CORS origins. Browsers don't apply CORS to WebSockets.
func (s *Server) checkWSOrigin(r *http.Request) bool {
	origin := r.Header.Get("Origin")
	if origin == "" {
		return true
	}
	if u, err := url.Parse(origin); err == nil && strings.EqualFold(u.Host, r.Host) {
		return true
	}
	allowed := splitList(s.corsOrigins)
	return slices.Contains(allowed, "*") || slices.Contains(allowed, origin)
}

func writeForbidden(w http.ResponseWriter, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusForbidden)
	json.NewEncoder(w).Encode(map[string]string{"error": msg}) //nolint:errcheck,gosec
}

// splitList splits a comma-separated list, dropping blank entries.
func splitList(s string) []string {
	var out []string
	for _, v := range strings.Split(s, ",") {
		if v = strings.TrimSpace(v); v != "" {
			out = append(out, v)
		}
	}
	return out
}
