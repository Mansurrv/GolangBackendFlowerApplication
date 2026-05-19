package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/prometheus/client_golang/prometheus/promhttp"
)

func newProxy(target string) *httputil.ReverseProxy {
	u, _ := url.Parse(target)
	proxy := httputil.NewSingleHostReverseProxy(u)
	originalDirector := proxy.Director
	proxy.Director = func(req *http.Request) {
		originalDirector(req)
		req.Host = u.Host
	}
	return proxy
}

func main() {
	// Service URLs via env (defaults)
	authURL := os.Getenv("AUTH_SERVICE_URL")
	if authURL == "" {
		authURL = "http://localhost:4041"
	}
	catalogURL := os.Getenv("CATALOG_SERVICE_URL")
	if catalogURL == "" {
		catalogURL = "http://localhost:4042"
	}
	orderURL := os.Getenv("ORDER_SERVICE_URL")
	if orderURL == "" {
		orderURL = "http://localhost:4043"
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	// Static UI served from repo
	cwd, _ := os.Getwd()
	root := filepath.Join(cwd, "ui")
	staticDir := filepath.Join(root, "static")
	indexFile := filepath.Join(root, "html", "index.html")

	authProxy := newProxy(authURL)
	catalogProxy := newProxy(catalogURL)
	orderProxy := newProxy(orderURL)

	http.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"status":"ok"}`))
	})
	http.Handle("/metrics", promhttp.Handler())

	http.HandleFunc("/readyz", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 1500*time.Millisecond)
		defer cancel()

		check := func(target string) error {
			req, err := http.NewRequestWithContext(ctx, http.MethodGet, strings.TrimRight(target, "/")+"/healthz", nil)
			if err != nil {
				return err
			}
			resp, err := http.DefaultClient.Do(req)
			if err != nil {
				return err
			}
			_ = resp.Body.Close()
			if resp.StatusCode < 200 || resp.StatusCode >= 300 {
				return fmt.Errorf("GET %s: status %d", req.URL.String(), resp.StatusCode)
			}
			return nil
		}

		if err := check(authURL); err != nil {
			http.Error(w, "auth not ready: "+err.Error(), http.StatusServiceUnavailable)
			return
		}
		if err := check(catalogURL); err != nil {
			http.Error(w, "catalog not ready: "+err.Error(), http.StatusServiceUnavailable)
			return
		}
		if err := check(orderURL); err != nil {
			http.Error(w, "order not ready: "+err.Error(), http.StatusServiceUnavailable)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"status":"ready"}`))
	})

	http.HandleFunc("/api/", func(w http.ResponseWriter, r *http.Request) {
		p := r.URL.Path
		// route by prefix
		switch {
		case strings.HasPrefix(p, "/api/auth") || strings.HasPrefix(p, "/api/v1/auth") || strings.HasPrefix(p, "/api/v1/users"):
			authProxy.ServeHTTP(w, r)
		case strings.HasPrefix(p, "/api/flowers") || strings.HasPrefix(p, "/api/categories") || strings.HasPrefix(p, "/api/cities") || strings.HasPrefix(p, "/api/promotions") || strings.HasPrefix(p, "/api/favorites") || strings.HasPrefix(p, "/api/v1/flowers"):
			catalogProxy.ServeHTTP(w, r)
		case strings.HasPrefix(p, "/api/orders") || strings.HasPrefix(p, "/api/order-items") || strings.HasPrefix(p, "/api/routes") || strings.HasPrefix(p, "/api/notifications") || strings.HasPrefix(p, "/api/v1/orders"):
			orderProxy.ServeHTTP(w, r)
		default:
			// default to catalog
			catalogProxy.ServeHTTP(w, r)
		}
	})

	// Serve static UI
	http.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir(staticDir))))
	http.HandleFunc("/wishlist", func(w http.ResponseWriter, r *http.Request) { http.ServeFile(w, r, indexFile) })
	http.HandleFunc("/wishlist/", func(w http.ResponseWriter, r *http.Request) { http.ServeFile(w, r, indexFile) })

	log.Printf("API Gateway listening on :%s", port)
	if err := http.ListenAndServe(":"+port, nil); err != nil {
		log.Fatal(err)
	}
}
