package handler

import (
	"context"
	"encoding/json"
	"log"
	"net/http"

	"github.com/go-chi/chi/v5"

	"reporting-service/internal/dto"
	"reporting-service/internal/exporter"
	"reporting-service/internal/service"
)

type ReportHandler struct {
	service *service.ReportService
}

func NewReportHandler(s *service.ReportService) *ReportHandler {
	return &ReportHandler{
		service: s,
	}
}

func (h *ReportHandler) ExecuteReport(w http.ResponseWriter, r *http.Request) {

	reportID := chi.URLParam(r, "id")
	log.Println("Report ID:", reportID)

	var req dto.ExecuteReportRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	data, err := h.service.GenerateReport(
		context.Background(),
		reportID,
		req,
	)

	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	format := r.URL.Query().Get("format")

	if format == "csv" {
		if err := exporter.ExportCSV(w, data); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
		return
	}

	if format == "xlsx" {

		if err := exporter.ExportExcel(w, data); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}

		return
	}

	w.Header().Set("Content-Type", "application/json")

	json.NewEncoder(w).Encode(map[string]any{
		"data": data,
	})
}
