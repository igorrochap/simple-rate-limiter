package proxy

import (
	"encoding/json"
	"fmt"
	"log"
	"net"
	"net/http"
	"net/http/httputil"
	"net/url"
	"strings"

	"github.com/igorrochap/simple-rate-limiter/internal/limiter"
)

type Proxy struct {
	proxy   *httputil.ReverseProxy
	limiter *limiter.RateLimiter
}

func NewRateLimiterProxy(backend *url.URL, rateLimiter *limiter.RateLimiter) *Proxy {
	proxy := httputil.NewSingleHostReverseProxy(backend)

	originalDirector := proxy.Director
	proxy.Director = func(req *http.Request) {
		originalDirector(req)
		req.Host = backend.Host
		req.URL.Scheme = backend.Scheme
		req.URL.Host = backend.Host

		if backend.Path != "" {
			req.URL.Path = singleJoiningSlash(backend.Path, req.URL.Path)
		}
	}

	return &Proxy{
		proxy:   proxy,
		limiter: rateLimiter,
	}
}

func singleJoiningSlash(a, b string) string {
	aslash := strings.HasSuffix(a, "/")
	bslash := strings.HasPrefix(b, "/")
	switch {
	case aslash && bslash:
		return a + b[1:]
	case !aslash && !bslash:
		return a + "/" + b
	}
	return a + b
}

func (p *Proxy) ServeHTTP(w http.ResponseWriter, req *http.Request) {
	clientIP := getClientIP(req)
	response, err := p.limiter.CheckLimit(req.Context(), clientIP)
	if err != nil {
		log.Printf("Rate limiter error: %v", err)
		p.proxy.ServeHTTP(w, req)
		return
	}

	w.Header().Set("X-RateLimit-Limit", fmt.Sprintf("%d", response.Limit))
	w.Header().Set("X-RateLimit-Remaining", fmt.Sprintf("%d", response.Remaining))

	if !response.Allowed {
		retryAfter := int(response.RetryAfter.Seconds())

		w.Header().Set("X-RateLimit-Retry-After", fmt.Sprintf("%d", retryAfter))
		w.WriteHeader(http.StatusTooManyRequests)

		json.NewEncoder(w).Encode(map[string]interface{}{
			"message":     "Too many requests. Please try again later",
			"retry_after": retryAfter,
		})
		return
	}

	p.proxy.ServeHTTP(w, req)
}

func getClientIP(req *http.Request) string {
	if forwadedFor := req.Header.Get("X-Forwarded-For"); forwadedFor != "" {
		if idx := strings.Index(forwadedFor, ","); idx != -1 {
			return strings.TrimSpace(forwadedFor[:idx])
		}
		return strings.TrimSpace(forwadedFor)
	}
	if realIP := req.Header.Get("X-Real-IP"); realIP != "" {
		return strings.TrimSpace(realIP)
	}
	host, _, err := net.SplitHostPort(req.RemoteAddr)
	if err != nil {
		return req.RemoteAddr
	}

	return host
}
