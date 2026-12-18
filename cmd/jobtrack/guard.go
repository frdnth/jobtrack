package main

import (
	"net"
	"net/http"
	"strings"

	"jobtrack/internal/web"
)

const contentSecurityPolicy = "default-src 'none'; style-src 'self'; img-src data:; form-action 'self'; frame-ancestors 'none'; base-uri 'none'"

// wrap guards every request (ADR-003). The Host check stops DNS rebinding, where another site's
// name points at 127.0.0.1; the cross-origin check stops other sites' forms from posting here.
func wrap(next http.Handler) http.Handler {
	forbidden := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		web.WriteError(w, http.StatusForbidden, "Forbidden")
	})
	crossOrigin := http.NewCrossOriginProtection()
	crossOrigin.SetDenyHandler(forbidden)
	guarded := crossOrigin.Handler(next)

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Security-Policy", contentSecurityPolicy)
		w.Header().Set("X-Content-Type-Options", "nosniff")
		if !allowedHost(r) {
			forbidden.ServeHTTP(w, r)
			return
		}
		guarded.ServeHTTP(w, r)
	})
}

// allowedHost reports whether the request was sent to this server by one of its own names, with
// the port it came in on.
func allowedHost(r *http.Request) bool {
	local, ok := r.Context().Value(http.LocalAddrContextKey).(net.Addr)
	if !ok {
		return false
	}
	_, port, err := net.SplitHostPort(local.String())
	if err != nil {
		return false
	}
	host := strings.ToLower(r.Host)
	return host == "127.0.0.1:"+port || host == "localhost:"+port
}
