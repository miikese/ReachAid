package platform

import (
	"net"
	"net/http"
	"strings"
	"time"
)

type statusWriter struct {
	http.ResponseWriter
	status int
}

func (w *statusWriter) WriteHeader(status int) {
	w.status = status
	w.ResponseWriter.WriteHeader(status)
}
func (s *Server) recordRequest(status int) {
	s.metricsMu.Lock()
	defer s.metricsMu.Unlock()
	if time.Since(s.metricsAt) > 5*time.Minute {
		s.metricsAt = time.Now()
		s.requests = 0
		s.errors = 0
	}
	s.requests++
	if status >= 500 {
		s.errors++
	}
}
func (s *Server) clientIP(r *http.Request) string {
	host, _, _ := net.SplitHostPort(r.RemoteAddr)
	ip := net.ParseIP(host)
	if ip == nil {
		return host
	}
	trusted := func(ip net.IP) bool {
		for _, cidr := range s.Config.TrustedProxyCIDRs {
			_, n, e := net.ParseCIDR(strings.TrimSpace(cidr))
			if e == nil && n.Contains(ip) {
				return true
			}
		}
		return false
	}
	if !trusted(ip) {
		return ip.String()
	}
	parts := strings.Split(r.Header.Get("X-Forwarded-For"), ",")
	for i := len(parts) - 1; i >= 0; i-- {
		next := net.ParseIP(strings.TrimSpace(parts[i]))
		if next == nil {
			return ip.String()
		}
		ip = next
		if !trusted(ip) {
			break
		}
	}
	return ip.String()
}
