package model

import "github.com/google/uuid"

type ReportColumn struct {
	ID               uuid.UUID `db:"id"`
	ReportTemplateID uuid.UUID `db:"report_template_id"`
	TableName        string    `db:"table_name"`
	ColumnName       string    `db:"column_name"`
	Alias            string    `db:"alias"`
	DisplayOrder     int       `db:"display_order"`
	IsVisible        bool      `db:"is_visible"`
}
