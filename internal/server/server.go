package server

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sync/atomic"
	"time"

	"Week_2/internal/model"
	"Week_2/internal/store"
)

type Server struct {
	store     *store.Store[string, string]
	mux       *http.ServeMux
	requests  atomic.Int64
	startTime time.Time
}

func NewServer(st *store.Store[string, string]) *Server {
	s := &Server{
		store:     st,
		mux:       http.NewServeMux(),
		startTime: time.Now(),
	}
	s.routes()
	return s
}

func (s *Server) routes() {
	s.mux.HandleFunc("POST /data", s.handlePostData)
	s.mux.HandleFunc("GET /data", s.handleGetAll)
	s.mux.HandleFunc("GET /data/{key}", s.handleGetKey)
	s.mux.HandleFunc("DELETE /data/{key}", s.handleDeleteKey)
	s.mux.HandleFunc("GET /stats", s.handleStats)
}

func (s *Server) Handler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s.requests.Add(1)
		s.mux.ServeHTTP(w, r)
	})
}

func (s *Server) Stats() (int64, int) {
	return s.requests.Load(), s.store.Len()
}

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}

func (s *Server) handlePostData(w http.ResponseWriter, r *http.Request) {
	var item model.Item
	if err := json.NewDecoder(r.Body).Decode(&item); err != nil {
		writeJSON(w, http.StatusBadRequest, model.ErrorResponse{Error: "invalid json"})
		return
	}
	if item.Key == "" || item.Value == "" {
		writeJSON(w, http.StatusBadRequest, model.ErrorResponse{Error: "key and value required"})
		return
	}
	s.store.Set(item.Key, item.Value)
	writeJSON(w, http.StatusCreated, item)
}

func (s *Server) handleGetAll(w http.ResponseWriter, r *http.Request) {
	data := s.store.Snapshot()
	writeJSON(w, http.StatusOK, data)
}

func (s *Server) handleGetKey(w http.ResponseWriter, r *http.Request) {
	key := r.PathValue("key")
	val, ok := s.store.Get(key)
	if !ok {
		writeJSON(w, http.StatusNotFound, model.ErrorResponse{Error: fmt.Sprintf("key %s not found", key)})
		return
	}
	writeJSON(w, http.StatusOK, model.Item{Key: key, Value: val})
}

func (s *Server) handleDeleteKey(w http.ResponseWriter, r *http.Request) {
	key := r.PathValue("key")
	if !s.store.Delete(key) {
		writeJSON(w, http.StatusNotFound, model.ErrorResponse{Error: fmt.Sprintf("key %s not found", key)})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"deleted": key})
}

func (s *Server) handleStats(w http.ResponseWriter, r *http.Request) {
	uptime := int64(time.Since(s.startTime).Seconds())
	resp := model.StatsResponse{
		Requests:      s.requests.Load(),
		Keys:          s.store.Len(),
		UptimeSeconds: uptime,
	}
	writeJSON(w, http.StatusOK, resp)
}
