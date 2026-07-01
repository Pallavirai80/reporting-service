package querybuilder

import (
	"strings"
	"testing"

	"reporting-service/internal/dto"
	"reporting-service/internal/model"
)

func TestBuildQuery(t *testing.T) {

	template := model.ReportTemplate{
		BaseTable: "employees",
	}

	columns := []model.ReportColumn{
		{
			TableName:  "employees",
			ColumnName: "id",
			Alias:      "employee_id",
		},
		{
			TableName:  "employees",
			ColumnName: "name",
			Alias:      "employee_name",
		},
	}

	builder := New(template, columns, nil, nil)

	req := dto.ExecuteReportRequest{
		Page:   1,
		Size:   10,
		SortBy: "name",
		Order:  "ASC",
	}

	query, _ := builder.Build(req)

	if !strings.Contains(query, "SELECT") {
		t.Fatal("SELECT clause not generated")
	}

	if !strings.Contains(query, "FROM employees") {
		t.Fatal("FROM clause not generated")
	}

	if !strings.Contains(query, "ORDER BY name ASC") {
		t.Fatal("ORDER BY clause missing")
	}

	if !strings.Contains(query, "LIMIT 10") {
		t.Fatal("LIMIT clause missing")
	}
}

func TestPagination(t *testing.T) {

	template := model.ReportTemplate{
		BaseTable: "employees",
	}

	builder := New(template, nil, nil, nil)

	req := dto.ExecuteReportRequest{
		Page: 2,
		Size: 10,
	}

	query, _ := builder.Build(req)

	if !strings.Contains(query, "LIMIT 10 OFFSET 10") {
		t.Fatal("pagination is incorrect")
	}
}

func TestFilterGeneration(t *testing.T) {

	template := model.ReportTemplate{
		BaseTable: "employees",
	}

	builder := New(template, nil, nil, nil)

	req := dto.ExecuteReportRequest{
		Filters: []dto.FilterRequest{
			{
				Field:    "salary",
				Operator: ">",
				Value:    50000,
			},
		},
	}

	query, args := builder.Build(req)

	if !strings.Contains(query, "WHERE salary > $1") {
		t.Fatal("filter not generated")
	}

	if len(args) != 1 {
		t.Fatal("filter argument missing")
	}
}

func TestBuildQueryContainsFilter(t *testing.T) {

	template := model.ReportTemplate{
		BaseTable: "employees",
	}

	builder := New(template, nil, nil, nil)

	req := dto.ExecuteReportRequest{
		Filters: []dto.FilterRequest{
			{
				Field:    "name",
				Operator: "contains",
				Value:    "Ali",
			},
		},
	}

	query, args := builder.Build(req)

	if !strings.Contains(query, "name LIKE $1") {
		t.Fatal("LIKE query not generated")
	}

	if args[0] != "%Ali%" {
		t.Fatal("LIKE argument is incorrect")
	}
}

func TestBuildQueryBetweenFilter(t *testing.T) {

	template := model.ReportTemplate{
		BaseTable: "employees",
	}

	builder := New(template, nil, nil, nil)

	req := dto.ExecuteReportRequest{
		Filters: []dto.FilterRequest{
			{
				Field:      "salary",
				Operator:   "between",
				StartValue: 50000,
				EndValue:   70000,
			},
		},
	}

	query, args := builder.Build(req)

	if !strings.Contains(query, "salary BETWEEN $1 AND $2") {
		t.Fatal("BETWEEN query not generated")
	}

	if len(args) != 2 {
		t.Fatal("expected two arguments")
	}
}

func TestBuildQueryInFilter(t *testing.T) {

	template := model.ReportTemplate{
		BaseTable: "employees",
	}

	builder := New(template, nil, nil, nil)

	req := dto.ExecuteReportRequest{
		Filters: []dto.FilterRequest{
			{
				Field:    "id",
				Operator: "in",
				Values: []any{
					1,
					2,
					3,
				},
			},
		},
	}

	query, args := builder.Build(req)

	if !strings.Contains(query, "id IN ($1, $2, $3)") {
		t.Fatal("IN query not generated")
	}

	if len(args) != 3 {
		t.Fatal("expected three arguments")
	}
}
