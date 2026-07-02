package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// ─── Config ──────────────────────────────────────────────────────────────────

type Config struct {
	Port                int               `json:"port"`
	LogFile             string            `json:"log_file"`
	ProxyTimeoutSeconds int               `json:"proxy_timeout_seconds"`
	ProxyTargets        map[string]string `json:"proxy_targets"`
}

func loadConfig(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	cfg := &Config{
		Port:                8090,
		ProxyTimeoutSeconds: 5,
		ProxyTargets:        map[string]string{},
	}
	return cfg, json.Unmarshal(data, cfg)
}

// ─── Proxy builder ───────────────────────────────────────────────────────────

// buildProxy creates a reverse proxy that strips the /proxy/<key> prefix before
// forwarding to the target service.
func buildProxy(key, targetBase string, timeoutSec int) http.HandlerFunc {
	target, err := url.Parse(targetBase)
	if err != nil {
		log.Fatalf("Invalid proxy target for %s: %v", key, err)
	}

	proxy := &httputil.ReverseProxy{
		Director: func(req *http.Request) {
			// Strip /proxy/<key> prefix so the downstream service sees its own paths.
			prefix := "/proxy/" + key
			req.URL.Scheme = target.Scheme
			req.URL.Host = target.Host
			req.URL.Path = strings.TrimPrefix(req.URL.Path, prefix)
			if req.URL.Path == "" {
				req.URL.Path = "/"
			}
			req.Host = target.Host
			// Remove forwarded-for headers to avoid leaking internal topology.
			req.Header.Del("X-Forwarded-For")
		},
		Transport: &http.Transport{
			ResponseHeaderTimeout: time.Duration(timeoutSec) * time.Second,
		},
		ErrorHandler: func(w http.ResponseWriter, r *http.Request, err error) {
			log.Printf("[proxy/%s] upstream error: %v", key, err)
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusBadGateway)
			json.NewEncoder(w).Encode(map[string]string{
				"error":   "service_unavailable",
				"service": key,
				"detail":  err.Error(),
			})
		},
		ModifyResponse: func(resp *http.Response) error {
			// Ensure CORS headers are set so the browser accepts responses even if
			// the target service omits them (not needed with proxy but belt-and-braces).
			resp.Header.Set("Access-Control-Allow-Origin", "*")
			return nil
		},
	}

	return func(w http.ResponseWriter, r *http.Request) {
		// Handle CORS preflight.
		if r.Method == http.MethodOptions {
			w.Header().Set("Access-Control-Allow-Origin", "*")
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
			w.WriteHeader(http.StatusNoContent)
			return
		}
		proxy.ServeHTTP(w, r)
	}
}

// ─── Logging ─────────────────────────────────────────────────────────────────

func setupLogging(logFile string) *os.File {
	if logFile == "" {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(logFile), 0755); err != nil {
		log.Printf("Warning: cannot create log directory: %v", err)
		return nil
	}
	f, err := os.OpenFile(logFile, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0644)
	if err != nil {
		log.Printf("Warning: cannot open log file %s: %v", logFile, err)
		return nil
	}
	log.SetOutput(f)
	return f
}

// ─── Main ────────────────────────────────────────────────────────────────────

func main() {
	// Resolve config path relative to the executable.
	exe, _ := os.Executable()
	exeDir := filepath.Dir(exe)

	cfgPath := filepath.Join(exeDir, "config.json")
	cfg, err := loadConfig(cfgPath)
	if err != nil {
		// Fall back to current directory.
		cfg, err = loadConfig("config.json")
		if err != nil {
			log.Fatalf("Failed to load config.json: %v", err)
		}
	}

	// Set up file logging (stdout is still available for NSSM capture).
	if lf := cfg.LogFile; lf != "" {
		if !filepath.IsAbs(lf) {
			lf = filepath.Join(exeDir, lf)
		}
		if f := setupLogging(lf); f != nil {
			defer f.Close()
		}
	}

	log.Printf("Plant Dashboard starting on port %d", cfg.Port)

	mux := http.NewServeMux()

	// ── Proxy routes ─────────────────────────────────────────────────────────
	for key, target := range cfg.ProxyTargets {
		prefix := "/proxy/" + key + "/"
		handler := buildProxy(key, target, cfg.ProxyTimeoutSeconds)
		log.Printf("  Proxy: %s* -> %s", prefix, target)
		mux.HandleFunc(prefix, handler)
		// Also match without trailing slash.
		mux.HandleFunc("/proxy/"+key, handler)
	}

	// ── Aggregated health endpoint ────────────────────────────────────────────
	mux.HandleFunc("/api/status", func(w http.ResponseWriter, r *http.Request) {
		services := make(map[string]string, len(cfg.ProxyTargets))
		for key, target := range cfg.ProxyTargets {
			client := &http.Client{Timeout: 2 * time.Second}
			online := false
			for _, path := range []string{"/api/health", "/health"} {
				resp, err := client.Get(target + path)
				if err == nil && resp.StatusCode < 500 {
					online = true
					resp.Body.Close()
					break
				}
				if resp != nil {
					resp.Body.Close()
				}
			}
			if online {
				services[key] = "online"
			} else {
				services[key] = "offline"
			}
		}
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Access-Control-Allow-Origin", "*")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"services":  services,
			"timestamp": time.Now().Format(time.RFC3339),
		})
	})

	// ── Static files ─────────────────────────────────────────────────────────
	webDir := filepath.Join(exeDir, "web")
	if _, err := os.Stat(webDir); os.IsNotExist(err) {
		// Dev: try relative path.
		webDir = "web"
	}
	log.Printf("  Static files: %s", webDir)
	mux.Handle("/", http.FileServer(http.Dir(webDir)))

	addr := fmt.Sprintf("0.0.0.0:%d", cfg.Port)
	log.Printf("Plant Dashboard listening on http://localhost%s", addr)

	srv := &http.Server{
		Addr:         addr,
		Handler:      mux,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  60 * time.Second,
	}
	if err := srv.ListenAndServe(); err != nil {
		log.Fatalf("Server error: %v", err)
	}
}
