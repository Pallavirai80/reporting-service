package exporter

import (
	"fmt"

	"github.com/jackc/pgx/v5/pgtype"
)

func formatValue(v any) string {

	switch val := v.(type) {

	case nil:
		return ""

	case pgtype.Numeric:
		f, err := val.Float64Value()
		if err == nil {
			return fmt.Sprintf("%.2f", f.Float64)
		}
		return ""

	default:
		return fmt.Sprintf("%v", val)
	}
}
