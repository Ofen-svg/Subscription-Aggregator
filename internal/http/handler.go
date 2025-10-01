package http

import (
	"encoding/json"
	"io"
	"net/http"
	"strconv"

	"github.com/example/subscription-service/internal/model"
	"github.com/example/subscription-service/internal/store"
	"github.com/go-chi/chi/v5"
	"github.com/jmoiron/sqlx"
	"go.uber.org/zap"
)

type Server struct {
	store *store.Store
	log   *zap.SugaredLogger
}

func NewServer(db *sqlx.DB, log *zap.SugaredLogger) *Server {
	return &Server{store: store.New(db), log: log}
}

func (s *Server) CreateSubscription(w http.ResponseWriter, r *http.Request) {
	var req model.CreateSubscriptionRequest
	body, _ := io.ReadAll(r.Body)
	if err := json.Unmarshal(body, &req); err != nil {
		s.log.Errorf("bad request create: %v", err)
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}
	if err := req.Validate(); err != nil {
		s.log.Errorf("validation failed: %v", err)
		http.Error(w, "validation failed: "+err.Error(), http.StatusBadRequest)
		return
	}
	id, err := s.store.CreateSubscription(r.Context(), req)
	if err != nil {
		s.log.Errorf("create failed: %v", err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	_ = json.NewEncoder(w).Encode(map[string]string{"id": id})
}

func (s *Server) GetSubscription(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	sub, err := s.store.GetSubscription(r.Context(), id)
	if err != nil {
		s.log.Errorf("get failed: %v", err)
		http.Error(w, "not found", http.StatusNotFound)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(sub)
}

func (s *Server) UpdateSubscription(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	var req model.CreateSubscriptionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		s.log.Errorf("bad update request: %v", err)
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}
	if err := req.Validate(); err != nil {
		s.log.Errorf("validation failed: %v", err)
		http.Error(w, "validation failed: "+err.Error(), http.StatusBadRequest)
		return
	}
	if err := s.store.UpdateSubscription(r.Context(), id, req); err != nil {
		s.log.Errorf("update failed: %v", err)
		http.Error(w, "not found", http.StatusNotFound)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) DeleteSubscription(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if err := s.store.DeleteSubscription(r.Context(), id); err != nil {
		s.log.Errorf("delete failed: %v", err)
		http.Error(w, "not found", http.StatusNotFound)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) ListSubscriptions(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	limit := 50
	if v := q.Get("limit"); v != "" {
		if iv, err := strconv.Atoi(v); err == nil {
			limit = iv
		}
	}
	offset := 0
	if v := q.Get("offset"); v != "" {
		if iv, err := strconv.Atoi(v); err == nil {
			offset = iv
		}
	}
	subs, err := s.store.ListSubscriptions(r.Context(), limit, offset)
	if err != nil {
		s.log.Errorf("list failed: %v", err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(subs)
}

func (s *Server) SumSubscriptions(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	start := q.Get("start")
	end := q.Get("end")
	if start == "" || end == "" {
		http.Error(w, "start and end required (MM-YYYY)", http.StatusBadRequest)
		return
	}
	sm, sy, err := model.ParseMonthYear(start)
	if err != nil {
		http.Error(w, "bad start format", http.StatusBadRequest)
		return
	}
	em, ey, err := model.ParseMonthYear(end)
	if err != nil {
		http.Error(w, "bad end format", http.StatusBadRequest)
		return
	}

	var userID *string
	if u := q.Get("user_id"); u != "" {
		userID = &u
	}
	var serviceName *string
	if sname := q.Get("service_name"); sname != "" {
		serviceName = &sname
	}

	total, err := s.store.SumPriceForPeriod(r.Context(), sm, sy, em, ey, userID, serviceName)
	if err != nil {
		s.log.Errorf("sum failed: %v", err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	_ = json.NewEncoder(w).Encode(map[string]int64{"total": total})
}
