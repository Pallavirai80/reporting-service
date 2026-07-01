package exporter

import (
	"fmt"
	"net/http"

	"github.com/xuri/excelize/v2"
)

func ExportExcel(w http.ResponseWriter, data []map[string]any) error {

	f := excelize.NewFile()
	sheet := "Report"

	index, err := f.NewSheet(sheet)
	if err != nil {
		return err
	}

	f.DeleteSheet("Sheet1")
	f.SetActiveSheet(index)

	if len(data) == 0 {
		return f.Write(w)
	}

	// Headers
	var headers []string
	col := 'A'

	for key := range data[0] {
		headers = append(headers, key)
		cell := fmt.Sprintf("%c1", col)
		f.SetCellValue(sheet, cell, key)
		col++
	}

	// Data
	for i, row := range data {

		col = 'A'

		for _, header := range headers {

			cell := fmt.Sprintf("%c%d", col, i+2)

			f.SetCellValue(
				sheet,
				cell,
				formatValue(row[header]),
			)

			col++
		}
	}

	w.Header().Set(
		"Content-Disposition",
		"attachment; filename=report.xlsx",
	)

	w.Header().Set(
		"Content-Type",
		"application/vnd.openxmlformats-officedocument.spreadsheetml.sheet",
	)

	return f.Write(w)
}
