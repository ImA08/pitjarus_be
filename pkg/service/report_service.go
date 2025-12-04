package service

import (
	"math"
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

	areaRows, err := s.Repo.GetRawAreaRows(area, dateFrom, dateTo)
	if err != nil {
		return nil, nil, err
	}

	brandRows, err := s.Repo.GetRawBrandRows(area, dateFrom, dateTo)
	if err != nil {
		return nil, nil, err
	}

	areaChart := s.calculateAreaChart(areaRows)
	brandGrid := s.calculateBrandGrid(brandRows)

	return areaChart, brandGrid, nil
}

func (s *ReportService) calculateAreaChart(rows []repository.RawAreaRow) []models.AreaValue {
	areaMap := map[string][]float64{}

	for _, r := range rows {
		areaMap[r.Area] = append(areaMap[r.Area], r.Compliance)
	}

	var result []models.AreaValue

	for area, list := range areaMap {
		sum := 0.0
		for _, c := range list {
			sum += c
		}

		total := float64(len(list))
		value := 0.0
		if total > 0 {
			value = (sum / total) * 100
		}

		value = math.Round(value*100) / 100

		result = append(result, models.AreaValue{
			Area:  area,
			Nilai: value,
		})
	}

	return result
}

func (s *ReportService) calculateBrandGrid(rows []repository.RawBrandRow) []models.BrandValue {

	brandMap := map[string]map[string][]float64{}

	for _, r := range rows {
		if _, exists := brandMap[r.Brand]; !exists {
			brandMap[r.Brand] = map[string][]float64{}
		}
		brandMap[r.Brand][r.Area] = append(brandMap[r.Brand][r.Area], r.Compliance)
	}

	var result []models.BrandValue

	for brand, areaMap := range brandMap {
		item := models.BrandValue{
			Brand: brand,
			Areas: map[string]float64{},
		}

		for area, list := range areaMap {
			sum := 0.0
			for _, c := range list {
				sum += c
			}

			avg := sum / float64(len(list))
			avg = avg * 100
			avg = math.Round(avg*100) / 100

			item.Areas[area] = avg
		}

		result = append(result, item)
	}

	return result
}
