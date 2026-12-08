package middleware

import "net/http"

// SecurityHeaders adds HTTP security headers to every response.
func SecurityHeaders() func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			h := w.Header()

			// Prevent MIME type sniffing
			h.Set("X-Content-Type-Options", "nosniff")

			// Prevent clickjacking via iframes
			h.Set("X-Frame-Options", "DENY")

			// Basic XSS protection for older browsers
			h.Set("X-XSS-Protection", "1; mode=block")

			// Don't send referrer information to other sites
			h.Set("Referrer-Policy", "no-referrer")

			// Restrict powerful browser features
			h.Set("Permissions-Policy",
				"geolocation=(), microphone=(), camera=()")

			// Tell browsers to only connect via HTTPS (1 year)
			// Only effective when actually serving over HTTPS
			h.Set("Strict-Transport-Security",
				"max-age=31536000; includeSubDomains")

			next.ServeHTTP(w, r)
		})
	}
}
