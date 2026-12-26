package api

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"log"
	"mime"
	"net/http"
	"path/filepath"
	"strings"
	"time"

	"dmdsave/internal/repacker"
	"dmdsave/internal/storage"
)

func Register(mux *http.ServeMux, store *storage.Store) {
	started := time.Now()
	record := func(ctx context.Context, activity storage.Activity) {
		if err := store.RecordActivity(ctx, activity); err != nil {
			log.Print("could not record service activity")
		}
	}
	mux.HandleFunc("GET /api/status", func(w http.ResponseWriter, r *http.Request) {
		stats, err := store.Stats(r.Context())
		if err != nil {
			fail(w, http.StatusInternalServerError, "Could not load service statistics.")
			return
		}
		write(w, http.StatusOK, struct {
			storage.Stats
			UptimeSeconds int64 `json:"uptime_seconds"`
		}{stats, int64(time.Since(started).Seconds())})
	})

	mux.HandleFunc("POST /api/sessions", func(w http.ResponseWriter, r *http.Request) {
		success := false
		defer func() {
			if !success {
				record(context.WithoutCancel(r.Context()), storage.UploadError)
			}
		}()
		r.Body = http.MaxBytesReader(w, r.Body, repacker.MaxSaveSize+(1<<20))
		reader, err := r.MultipartReader()
		if err != nil {
			fail(w, http.StatusBadRequest, "Choose a .sav file.")
			return
		}
		part, err := reader.NextPart()
		if err != nil || part.FormName() != "file" || !strings.EqualFold(filepath.Ext(part.FileName()), ".sav") {
			fail(w, http.StatusBadRequest, "Choose a .sav file.")
			return
		}
		defer part.Close()
		data, err := io.ReadAll(io.LimitReader(part, repacker.MaxSaveSize+1))
		if err != nil || len(data) > repacker.MaxSaveSize {
			fail(w, http.StatusRequestEntityTooLarge, "Save file is too large or unreadable (limit 16 MB).")
			return
		}
		raw, err := repacker.Unpack(data)
		if err != nil {
			fail(w, http.StatusUnprocessableEntity, err.Error())
			return
		}
		id, err := store.Create(r.Context(), part.FileName(), data, raw)
		if err != nil {
			log.Print("session creation failed")
			fail(w, http.StatusInternalServerError, "Could not store the save.")
			return
		}
		success = true
		write(w, http.StatusCreated, map[string]string{"id": id})
	})

	mux.HandleFunc("GET /api/sessions/{id}/save", func(w http.ResponseWriter, r *http.Request) {
		session, err := store.Get(r.Context(), r.PathValue("id"))
		if errors.Is(err, sql.ErrNoRows) {
			fail(w, http.StatusNotFound, "This session is missing or has expired.")
			return
		}
		if err != nil {
			fail(w, http.StatusInternalServerError, "Could not load the save.")
			return
		}
		pretty, err := repacker.Pretty([]byte(session.JSON))
		if err != nil {
			fail(w, http.StatusInternalServerError, "Could not format the save.")
			return
		}
		session.JSON = string(pretty)
		if r.Method == http.MethodGet {
			record(r.Context(), storage.SessionOpen)
		}
		write(w, http.StatusOK, session)
	})

	mux.HandleFunc("PUT /api/sessions/{id}/save", func(w http.ResponseWriter, r *http.Request) {
		r.Body = http.MaxBytesReader(w, r.Body, repacker.MaxJSONSize)
		raw, err := io.ReadAll(r.Body)
		if err != nil {
			fail(w, http.StatusRequestEntityTooLarge, "Save JSON is too large or unreadable.")
			return
		}
		if !json.Valid(raw) {
			fail(w, http.StatusBadRequest, "Invalid JSON.")
			return
		}
		err = store.Update(r.Context(), r.PathValue("id"), raw)
		if errors.Is(err, sql.ErrNoRows) {
			fail(w, http.StatusNotFound, "This session is missing or has expired.")
			return
		}
		if err != nil {
			fail(w, http.StatusInternalServerError, "Could not save changes.")
			return
		}
		write(w, http.StatusOK, map[string]bool{"saved": true})
	})

	mux.HandleFunc("GET /api/sessions/{id}/download", func(w http.ResponseWriter, r *http.Request) {
		session, original, err := store.GetForDownload(r.Context(), r.PathValue("id"))
		if errors.Is(err, sql.ErrNoRows) {
			fail(w, http.StatusNotFound, "This session is missing or has expired.")
			return
		}
		if err != nil {
			fail(w, http.StatusInternalServerError, "Could not load the save.")
			return
		}
		packed, err := repacker.Pack([]byte(session.JSON), original)
		if err != nil {
			fail(w, http.StatusInternalServerError, "Could not pack the save.")
			return
		}
		w.Header().Set("Content-Type", "application/octet-stream")
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": session.Filename}))
		if r.Method == http.MethodGet {
			record(r.Context(), storage.Download)
		}
		w.Write(packed)
	})
}

func fail(w http.ResponseWriter, status int, message string) {
	write(w, status, map[string]string{"error": message})
}

func write(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(value)
}
