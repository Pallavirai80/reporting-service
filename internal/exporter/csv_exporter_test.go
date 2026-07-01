package exporter

import (
	"net/http/httptest"
	"strings"
	"testing"
)

func TestExportCSV(t *testing.T) {

	data := []map[string]any{
		{
			"employee_id":   1,
			"employee_name": "John",
			"salary":        50000,
		},
	}

	w := httptest.NewRecorder()

	err := ExportCSV(w, data)

	if err != nil {
		t.Fatal(err)
	}

	body := w.Body.String()

	if !strings.Contains(body, "John") {
		t.Fatal("csv should contain employee name")
	}

	if w.Header().Get("Content-Type") != "text/csv" {
		t.Fatal("wrong content type")
	}
}

func TestExportCSVEmpty(t *testing.T) {

	w := httptest.NewRecorder()

	err := ExportCSV(w, []map[string]any{})

	if err != nil {
		t.Fatal(err)
	}
}
