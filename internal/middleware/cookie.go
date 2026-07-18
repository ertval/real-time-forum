// internal/middleware/cookie.go

package middleware

import (
	"net/http"
	"strings"
)

// IsTLS reports whether the request was received over TLS. It honours requests
// terminated by a TLS-offloading reverse proxy that sets X-Forwarded-Proto:
// https, which is how the frontend server receives traffic in production.
func IsTLS(r *http.Request) bool {
	return r.TLS != nil || strings.EqualFold(r.Header.Get("X-Forwarded-Proto"), "https")
}
