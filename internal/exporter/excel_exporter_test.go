package exporter

import (
	"net/http/httptest"
	"testing"
)

func TestExportExcel(t *testing.T) {

	data := []map[string]any{
		{
			"employee_id":   1,
			"employee_name": "John",
			"salary":        50000,
		},
	}

	w := httptest.NewRecorder()

	err := ExportExcel(w, data)

	if err != nil {
		t.Fatal(err)
	}

	if w.Header().Get("Content-Type") == "" {
		t.Fatal("content type not set")
	}

	if w.Body.Len() == 0 {
		t.Fatal("excel output is empty")
	}
}

func TestExportExcelEmpty(t *testing.T) {

	w := httptest.NewRecorder()

	err := ExportExcel(w, []map[string]any{})

	if err != nil {
		t.Fatal(err)
	}
}
