package exporter

import (
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
)

func TestFormatValue(t *testing.T) {

	if formatValue(nil) != "" {
		t.Fatal("expected empty string for nil")
	}

	if formatValue("Alice") != "Alice" {
		t.Fatal("expected Alice")
	}

	if formatValue(100) != "100" {
		t.Fatal("expected 100")
	}

	n := pgtype.Numeric{}
	err := n.Scan("50000")

	if err != nil {
		t.Fatal(err)
	}

	if formatValue(n) != "50000.00" {
		t.Fatal("numeric formatting failed")
	}
}
