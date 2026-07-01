package querybuilder

import (
	"fmt"
	"strings"

	"reporting-service/internal/dto"
	"reporting-service/internal/model"
)

type Builder struct {
	template model.ReportTemplate
	columns  []model.ReportColumn
	joins    []model.ReportJoin
	sorts    []model.ReportSort
}

func New(
	template model.ReportTemplate,
	columns []model.ReportColumn,
	joins []model.ReportJoin,
	sorts []model.ReportSort,
) *Builder {
	return &Builder{
		template: template,
		columns:  columns,
		joins:    joins,
		sorts:    sorts,
	}
}

func (b *Builder) Build(req dto.ExecuteReportRequest) (string, []any) {

	var query strings.Builder
	var args []any

	query.WriteString("SELECT ")

	var cols []string

	for _, c := range b.columns {
		col := fmt.Sprintf("%s.%s", c.TableName, c.ColumnName)

		if c.Alias != "" {
			col += " AS " + c.Alias
		}

		cols = append(cols, col)
	}

	query.WriteString(strings.Join(cols, ", "))

	query.WriteString(" FROM ")
	query.WriteString(b.template.BaseTable)

	for _, j := range b.joins {
		query.WriteString(fmt.Sprintf(
			" %s JOIN %s ON %s.%s = %s.%s",
			j.JoinType,
			j.RightTable,
			j.LeftTable,
			j.LeftColumn,
			j.RightTable,
			j.RightColumn,
		))
	}

	if len(req.Filters) > 0 {

		query.WriteString(" WHERE ")

		var conditions []string
		argIndex := 1

		for _, f := range req.Filters {

			switch strings.ToLower(f.Operator) {

			case "=", ">", "<", ">=", "<=", "!=":

				conditions = append(
					conditions,
					fmt.Sprintf("%s %s $%d",
						f.Field,
						f.Operator,
						argIndex,
					),
				)

				args = append(args, f.Value)
				argIndex++

			case "contains", "like":

				conditions = append(
					conditions,
					fmt.Sprintf("%s LIKE $%d",
						f.Field,
						argIndex,
					),
				)

				args = append(args, "%"+fmt.Sprint(f.Value)+"%")
				argIndex++

			case "between":

				conditions = append(
					conditions,
					fmt.Sprintf(
						"%s BETWEEN $%d AND $%d",
						f.Field,
						argIndex,
						argIndex+1,
					),
				)

				args = append(args, f.StartValue)
				args = append(args, f.EndValue)

				argIndex += 2

			case "in":

				var placeholders []string

				for _, value := range f.Values {

					placeholders = append(
						placeholders,
						fmt.Sprintf("$%d", argIndex),
					)

					args = append(args, value)
					argIndex++
				}

				conditions = append(
					conditions,
					fmt.Sprintf(
						"%s IN (%s)",
						f.Field,
						strings.Join(placeholders, ", "),
					),
				)
			}
		}

		query.WriteString(strings.Join(conditions, " AND "))
	}

	if req.SortBy != "" {

		query.WriteString(fmt.Sprintf(
			" ORDER BY %s %s",
			req.SortBy,
			req.Order,
		))
	}

	if req.Size > 0 {

		offset := (req.Page - 1) * req.Size

		if offset < 0 {
			offset = 0
		}

		query.WriteString(fmt.Sprintf(
			" LIMIT %d OFFSET %d",
			req.Size,
			offset,
		))
	}

	return query.String(), args
}
