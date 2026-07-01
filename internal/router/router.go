package router

import (
	"net/http"

	"github.com/go-chi/chi/v5"

	handler "reporting-service/internal/handlers"
)

func NewRouter(reportHandler *handler.ReportHandler) *chi.Mux {

	r := chi.NewRouter()

	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"status":"UP"}`))
	})

	r.Post("/reports/{id}/execute", reportHandler.ExecuteReport)

	return r
}
