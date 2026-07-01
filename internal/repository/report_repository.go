package repository

import (
	"context"
	"log"

	"github.com/jackc/pgx/v5/pgxpool"

	"reporting-service/internal/model"
)

type ReportRepository struct {
	db *pgxpool.Pool
}

func NewReportRepository(db *pgxpool.Pool) *ReportRepository {
	return &ReportRepository{
		db: db,
	}
}

func (r *ReportRepository) GetTemplate(ctx context.Context, id string) (*model.ReportTemplate, error) {
	var template model.ReportTemplate

	log.Println("Searching template:", id)

	query := `
	SELECT id, name, description, base_table, is_active
	FROM report_templates
	WHERE id = $1
	`

	err := r.db.QueryRow(ctx, query, id).Scan(
		&template.ID,
		&template.Name,
		&template.Description,
		&template.BaseTable,
		&template.IsActive,
	)

	if err != nil {
		return nil, err
	}

	return &template, nil
}

func (r *ReportRepository) GetColumns(ctx context.Context, reportID string) ([]model.ReportColumn, error) {

	query := `
	SELECT id, report_template_id, table_name, column_name,
	       alias, display_order, is_visible
	FROM report_columns
	WHERE report_template_id = $1
	ORDER BY display_order
	`

	rows, err := r.db.Query(ctx, query, reportID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var columns []model.ReportColumn

	for rows.Next() {
		var col model.ReportColumn

		err := rows.Scan(
			&col.ID,
			&col.ReportTemplateID,
			&col.TableName,
			&col.ColumnName,
			&col.Alias,
			&col.DisplayOrder,
			&col.IsVisible,
		)
		if err != nil {
			return nil, err
		}

		columns = append(columns, col)
	}

	return columns, nil
}

func (r *ReportRepository) GetJoins(ctx context.Context, reportID string) ([]model.ReportJoin, error) {

	query := `
	SELECT id, report_template_id, join_type,
	       left_table, left_column,
	       right_table, right_column
	FROM report_joins
	WHERE report_template_id = $1
	`

	rows, err := r.db.Query(ctx, query, reportID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var joins []model.ReportJoin

	for rows.Next() {
		var join model.ReportJoin

		err := rows.Scan(
			&join.ID,
			&join.ReportTemplateID,
			&join.JoinType,
			&join.LeftTable,
			&join.LeftColumn,
			&join.RightTable,
			&join.RightColumn,
		)
		if err != nil {
			return nil, err
		}

		joins = append(joins, join)
	}

	return joins, nil
}

func (r *ReportRepository) GetSorts(ctx context.Context, reportID string) ([]model.ReportSort, error) {

	query := `
	SELECT id, report_template_id,
	       column_name, direction
	FROM report_sorts
	WHERE report_template_id = $1
	`

	rows, err := r.db.Query(ctx, query, reportID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var sorts []model.ReportSort

	for rows.Next() {
		var sort model.ReportSort

		err := rows.Scan(
			&sort.ID,
			&sort.ReportTemplateID,
			&sort.ColumnName,
			&sort.Direction,
		)
		if err != nil {
			return nil, err
		}

		sorts = append(sorts, sort)
	}

	return sorts, nil
}

func (r *ReportRepository) ExecuteQuery(
	ctx context.Context,
	query string,
	args []any,
) ([]map[string]any, error) {

	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	fields := rows.FieldDescriptions()

	var result []map[string]any

	for rows.Next() {

		values := make([]any, len(fields))
		valuePtrs := make([]any, len(fields))

		for i := range values {
			valuePtrs[i] = &values[i]
		}

		if err := rows.Scan(valuePtrs...); err != nil {
			return nil, err
		}

		row := make(map[string]any)

		for i, field := range fields {
			row[string(field.Name)] = values[i]
		}

		result = append(result, row)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return result, nil
}
