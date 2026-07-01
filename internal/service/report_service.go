package service

import (
	"context"

	"reporting-service/internal/dto"
	"reporting-service/internal/querybuilder"
	"reporting-service/internal/repository"
)

type ReportService struct {
	repo *repository.ReportRepository
}

func NewReportService(repo *repository.ReportRepository) *ReportService {
	return &ReportService{
		repo: repo,
	}
}

func (s *ReportService) GenerateReport(
	ctx context.Context,
	reportID string,
	req dto.ExecuteReportRequest,
) ([]map[string]any, error) {

	template, err := s.repo.GetTemplate(ctx, reportID)
	if err != nil {
		return nil, err
	}

	columns, err := s.repo.GetColumns(ctx, reportID)
	if err != nil {
		return nil, err
	}

	joins, err := s.repo.GetJoins(ctx, reportID)
	if err != nil {
		return nil, err
	}

	sorts, err := s.repo.GetSorts(ctx, reportID)
	if err != nil {
		return nil, err
	}

	builder := querybuilder.New(
		*template,
		columns,
		joins,
		sorts,
	)

	query, args := builder.Build(req)

	data, err := s.repo.ExecuteQuery(ctx, query, args)
	if err != nil {
		return nil, err
	}

	return data, nil
}
