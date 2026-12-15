package main

import (
	"encoding/json"
	"log"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"
)

// a tiny pure-stdlib JSON Notes API
type Note struct {
	ID   int    `json:"id"`
	Text string `json:"text"`
}

// thread-safe in-memory store
type NoteStore struct {
	mu     sync.RWMutex
	nextID int
	notes  map[int]Note
}

func NewNoteStore() *NoteStore {
	return &NoteStore{
		notes: make(map[int]Note),
	}
}

func (n *NoteStore) Create(text string) Note {
	n.mu.Lock()
	defer n.mu.Unlock()
	n.nextID++
	note := Note{ID: n.nextID, Text: text}
	n.notes[n.nextID] = note
	return note
}

func (n *NoteStore) Get(id int) (Note, bool) {
	n.mu.RLock()
	defer n.mu.RUnlock()
	note, ok := n.notes[id]
	return note, ok
}

// server and handlers
// dependency injection via struct: keeps dependencies explicit with zero globals
// store is *NoteStore (pointer) so all handlers share one store and never copy the mutex
type Server struct {
	store *NoteStore
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *Server) handleCreateNote(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()

	var req struct {
		Text string `json:"text"`
	}

	// &req so Decode can fill req.Text
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid json"})
		return
	}

	if strings.TrimSpace(req.Text) == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "text is required"})
		return
	}

	note := s.store.Create(req.Text)
	writeJSON(w, http.StatusCreated, note)
}

func (s *Server) handleGetNote(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid id"})
		return
	}

	note, ok := s.store.Get(id)
	if !ok {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "note not found"})
		return
	}

	writeJSON(w, http.StatusOK, note)
}

// helpers and middlewares
func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(data); err != nil {
		slog.Error("failed to encode json", "err", err)
	}
}

func loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next.ServeHTTP(w, r)
		slog.Info("request", "method", r.Method, "path", r.URL.Path, "took", time.Since(start))
	})
}

func main() {
	srv := &Server{store: NewNoteStore()}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", srv.handleHealth)
	mux.HandleFunc("POST /notes", srv.handleCreateNote)
	mux.HandleFunc("GET /notes/{id}", srv.handleGetNote)

	httpSrv := &http.Server{
		Addr:         ":8080",
		Handler:      loggingMiddleware(mux),
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
	}

	slog.Info("listening", "addr", httpSrv.Addr)
	log.Fatal(httpSrv.ListenAndServe())
}
