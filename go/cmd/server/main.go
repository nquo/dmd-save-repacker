package main

import (
	"context"
	"flag"
	"io/fs"
	"log"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"dmdsave/internal/api"
	"dmdsave/internal/storage"
	"dmdsave/web"
)

func main() {
	port := flag.Int("port", 8080, "HTTP port (overrides PORT)")
	host := flag.String("host", setting("HOST", "127.0.0.1"), "HTTP listen address")
	if value := os.Getenv("PORT"); value != "" {
		if err := flag.Set("port", value); err != nil {
			log.Fatal("PORT must be a number")
		}
	}
	flag.Parse()
	if *port < 1 || *port > 65535 {
		log.Fatal("port must be between 1 and 65535")
	}
	dbPath := setting("DB_PATH", "data/sessions.db")
	if err := os.MkdirAll(filepath.Dir(dbPath), 0700); err != nil {
		log.Fatal(err)
	}
	ttl, err := time.ParseDuration(setting("SESSION_TTL", "168h"))
	if err != nil || ttl <= 0 {
		log.Fatal("SESSION_TTL must be a positive duration")
	}
	store, err := storage.Open(dbPath, ttl)
	if err != nil {
		log.Fatal(err)
	}
	defer store.Close()
	go func() {
		ticker := time.NewTicker(time.Hour)
		defer ticker.Stop()
		for {
			if err := store.Cleanup(context.Background()); err != nil {
				log.Print("session cleanup failed")
			}
			<-ticker.C
		}
	}()

	mux := http.NewServeMux()
	api.Register(mux, store)
	var frontend fs.FS
	if webDir := os.Getenv("WEB_DIR"); webDir != "" {
		frontend = os.DirFS(webDir)
	} else {
		frontend, err = web.Dist()
		if err != nil {
			log.Fatal(err)
		}
	}
	files := http.FileServerFS(frontend)
	mux.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Referrer-Policy", "no-referrer")
		if r.URL.Path == "/" || r.URL.Path == "/status" || r.URL.Path == "/status/" || strings.HasPrefix(r.URL.Path, "/editor/") {
			w.Header().Set("Cache-Control", "no-cache")
			http.ServeFileFS(w, r, frontend, "index.html")
			return
		}
		files.ServeHTTP(w, r)
	})
	address := net.JoinHostPort(*host, strconv.Itoa(*port))
	log.Printf("Listening on %s", address)
	server := &http.Server{Addr: address, Handler: mux, ReadHeaderTimeout: 10 * time.Second, ReadTimeout: 60 * time.Second, WriteTimeout: 60 * time.Second, IdleTimeout: 60 * time.Second}
	log.Fatal(server.ListenAndServe())
}

func setting(name, fallback string) string {
	if value := os.Getenv(name); value != "" {
		return value
	}
	return fallback
}
