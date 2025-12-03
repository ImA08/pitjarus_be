package service

import (
	"pitjarus_be/pkg/models"
	"pitjarus_be/pkg/repository"
)

type ReportService struct {
	Repo *repository.ReportRepository
}

func NewReportService(repo *repository.ReportRepository) *ReportService {
	return &ReportService{Repo: repo}
}

func (s *ReportService) GenerateReport(area, dateFrom, dateTo string) ([]models.AreaValue, []models.BrandValue, error) {

	areas, err := s.Repo.GetAreaChart(area, dateFrom, dateTo)
	if err != nil {
		return nil, nil, err
	}

	brands, err := s.Repo.GetBrandGrid(area, dateFrom, dateTo)
	if err != nil {
		return nil, nil, err
	}

	return areas, brands, nil
}
