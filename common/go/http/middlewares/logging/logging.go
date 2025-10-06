package logging

import (
	"encoding/json"
	"fmt"
	"log"
	"net"
	"net/http"
	"time"
)

// RequestLogEntryProxy type
type RequestLogEntryProxy struct {
	XForwardedFor   string `json:"x_forwarded_for"`
	XForwardedProto string `json:"x_forwarded_proto"`
	XForwardedHost  string `json:"x_forwarded_host"`
	XRealIP         string `json:"x_real_ip"`
}

// RequestLogEntry type
type RequestLogEntry struct {
	Timestamp       time.Time             `json:"timestamp"`
	Host            string                `json:"host"`
	RemoteAddr      string                `json:"remote_addr"`
	Proxy           *RequestLogEntryProxy `json:"proxy"`
	Method          string                `json:"method"`
	RequestURI      string                `json:"request_uri"`
	Referer         string                `json:"referer"`
	Status          int                   `json:"status"`
	UserAgent       string                `json:"user_agent"`
	RequestDuration float64               `json:"request_duration"`
	RequestLength   int64                 `json:"request_length"`
}

// Middleware wraps Handler to log it's request/response metrics
// such as response HTTP status, payload length, time spent.
func Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rw := ResponseWriterWithStatus{ResponseWriter: w}
		start := time.Now()

		next.ServeHTTP(&rw, r)

		elapsed := time.Since(start)

		remoteAddr, _, err := net.SplitHostPort(r.RemoteAddr)
		if err != nil {
			log.Printf("Error parsing RemoteAddr string: %s", err)
			return
		}

		proxy := &RequestLogEntryProxy{
			XForwardedFor:   r.Header.Get("X-Forwarded-For"),
			XForwardedProto: r.Header.Get("X-Forwarded-Proto"),
			XForwardedHost:  r.Header.Get("X-Forwarded-Host"),
			XRealIP:         r.Header.Get("X-Real-IP"),
		}

		entry := &RequestLogEntry{
			Timestamp:       time.Now(),
			Host:            r.Host,
			RemoteAddr:      remoteAddr,
			Proxy:           proxy,
			Method:          r.Method,
			RequestURI:      r.RequestURI,
			Referer:         r.Referer(),
			Status:          rw.Status,
			UserAgent:       r.UserAgent(),
			RequestDuration: elapsed.Seconds(),
			RequestLength:   r.ContentLength,
		}
		jsonEntry, err := json.Marshal(entry)
		if err != nil {
			log.Printf("Error forming JSON log entry: %s", err)
			return
		}
		fmt.Printf("%s\n", jsonEntry)
	})
}
