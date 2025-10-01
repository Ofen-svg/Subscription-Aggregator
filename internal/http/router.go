package http

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/jmoiron/sqlx"
	"go.uber.org/zap"
)

func NewRouter(db *sqlx.DB, logger *zap.SugaredLogger) http.Handler {
	r := chi.NewRouter()

	s := NewServer(db, logger)

	r.Post("/subscriptions", s.CreateSubscription)
	r.Get("/subscriptions/{id}", s.GetSubscription)
	r.Put("/subscriptions/{id}", s.UpdateSubscription)
	r.Delete("/subscriptions/{id}", s.DeleteSubscription)
	r.Get("/subscriptions", s.ListSubscriptions)
	r.Get("/subscriptions/sum", s.SumSubscriptions)

	r.Get("/swagger.yaml", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "./docs/swagger.yaml")
	})

	return r
}
