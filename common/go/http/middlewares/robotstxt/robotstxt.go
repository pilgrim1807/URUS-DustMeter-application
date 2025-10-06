package robotstxt

import "net/http"

// RobotsTxt middleware type
type RobotsTxt struct {
	robotstxt []byte
}

// New creates new RobotsTxt middleware instance
func New(robotstxt []byte) *RobotsTxt {
	return &RobotsTxt{
		robotstxt: robotstxt,
	}
}

// Middleware is classic net/http middleware intercepts robots.txt requests
func (m *RobotsTxt) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/robots.txt" {
			w.WriteHeader(http.StatusOK)
			w.Write(m.robotstxt)
			return
		}
		next.ServeHTTP(w, r)
	})
}
