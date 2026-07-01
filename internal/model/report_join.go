package model

import "github.com/google/uuid"

type ReportJoin struct {
	ID               uuid.UUID `db:"id"`
	ReportTemplateID uuid.UUID `db:"report_template_id"`
	JoinType         string    `db:"join_type"`
	LeftTable        string    `db:"left_table"`
	LeftColumn       string    `db:"left_column"`
	RightTable       string    `db:"right_table"`
	RightColumn      string    `db:"right_column"`
}
