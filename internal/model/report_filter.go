package model

import "github.com/google/uuid"

type ReportFilter struct {
	ID               uuid.UUID `db:"id"`
	ReportTemplateID uuid.UUID `db:"report_template_id"`
	ColumnName       string    `db:"column_name"`
	Operator         string    `db:"operator"`
	DataType         string    `db:"data_type"`
}
