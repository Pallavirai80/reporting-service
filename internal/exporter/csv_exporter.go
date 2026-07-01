package exporter

import (
	"encoding/csv"
	"net/http"
)

func ExportCSV(w http.ResponseWriter, data []map[string]any) error {

	w.Header().Set("Content-Disposition", "attachment; filename=report.csv")
	w.Header().Set("Content-Type", "text/csv")

	writer := csv.NewWriter(w)
	defer writer.Flush()

	if len(data) == 0 {
		return nil
	}

	// Header
	var headers []string
	for key := range data[0] {
		headers = append(headers, key)
	}

	if err := writer.Write(headers); err != nil {
		return err
	}

	// Rows
	for _, row := range data {

		record := make([]string, len(headers))

		for i, header := range headers {
			record[i] = formatValue(row[header])
		}

		if err := writer.Write(record); err != nil {
			return err
		}
	}

	return nil
}
