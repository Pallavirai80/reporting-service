package model

import "github.com/google/uuid"

type ReportTemplate struct {
	ID          uuid.UUID `db:"id"`
	Name        string    `db:"name"`
	Description string    `db:"description"`
	BaseTable   string    `db:"base_table"`
	IsActive    bool      `db:"is_active"`
}
