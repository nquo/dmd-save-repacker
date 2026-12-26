package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"dmdsave/internal/api"
	"dmdsave/internal/storage"
)

func main() {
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
	webDir := setting("WEB_DIR", "../web/dist")
	files := http.FileServer(http.Dir(webDir))
	mux.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Referrer-Policy", "no-referrer")
		if r.URL.Path == "/" || r.URL.Path == "/status" || r.URL.Path == "/status/" || strings.HasPrefix(r.URL.Path, "/editor/") {
			w.Header().Set("Cache-Control", "no-cache")
			http.ServeFile(w, r, filepath.Join(webDir, "index.html"))
			return
		}
		files.ServeHTTP(w, r)
	})
	address := ":" + setting("PORT", "8080")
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
