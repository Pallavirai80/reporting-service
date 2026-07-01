package model

import "github.com/google/uuid"

type ReportSort struct {
	ID               uuid.UUID `db:"id"`
	ReportTemplateID uuid.UUID `db:"report_template_id"`
	ColumnName       string    `db:"column_name"`
	Direction        string    `db:"direction"`
}
