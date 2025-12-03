package repository

import (
	"database/sql"
	"pitjarus_be/pkg/models"
)

type ReportRepository struct {
	DB *sql.DB
}

func NewReportRepository(db *sql.DB) *ReportRepository {
	return &ReportRepository{DB: db}
}

func (r *ReportRepository) GetAreaChart(area, dateFrom, dateTo string) ([]models.AreaValue, error) {

	query := `SELECT
  sa.area_name AS area,
  SUM(r.compliance)::numeric AS total_compliance,
  COUNT(*) AS total_row,
  ROUND(
    CASE WHEN COUNT(*) > 0
      THEN (SUM(r.compliance)::numeric / COUNT(*) * 100)
      ELSE 0
    END
  , 2) AS nilai
FROM report_product r
JOIN store s       ON s.store_id = r.store_id
JOIN store_area sa ON sa.area_id = s.area_id
WHERE r.tanggal BETWEEN $1 AND $2
  AND ($3 = '' OR $3 = 'All' OR sa.area_name = $3)
GROUP BY sa.area_name
ORDER BY nilai DESC
`

	rows, err := r.DB.Query(query, dateFrom, dateTo, area)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []models.AreaValue

	for rows.Next() {
		var area string
		var totalCompliance float64
		var totalRow float64
		var nilai float64

		err := rows.Scan(&area, &totalCompliance, &totalRow, &nilai)
		if err != nil {
			return nil, err
		}

		nilai_total := 0.0
		if totalRow > 0 {
			nilai_total = (totalCompliance / totalRow) * 100
		}

		results = append(results, models.AreaValue{Area: area, Nilai: nilai_total})
	}

	return results, nil
}

func (r *ReportRepository) GetBrandGrid(area, dateFrom, dateTo string) ([]models.BrandValue, error) {

	query := `SELECT
  p.product_name AS brand,
  sa.area_name   AS area,
  ROUND(AVG(r.compliance)::numeric * 100, 2) AS nilai
FROM report_product r
JOIN product p    ON p.product_id = r.product_id
JOIN store s      ON s.store_id   = r.store_id
JOIN store_area sa ON sa.area_id  = s.area_id
WHERE r.tanggal BETWEEN $1 AND $2
  AND ($3 = '' OR $3 = 'All' OR sa.area_name = $3)
GROUP BY p.product_name, sa.area_name
ORDER BY p.product_name, sa.area_name
`

	rows, err := r.DB.Query(query, dateFrom, dateTo, area)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	brandMap := map[string]models.BrandValue{}

	for rows.Next() {
		var brand, area string
		var nilai float64
		err := rows.Scan(&brand, &area, &nilai)
		if err != nil {
			return nil, err
		}

		if _, exists := brandMap[brand]; !exists {
			brandMap[brand] = models.BrandValue{
				Brand: brand,
				Areas: map[string]float64{},
			}
		}

		b := brandMap[brand]
		b.Areas[area] = nilai
		brandMap[brand] = b
	}

	result := make([]models.BrandValue, 0)
	for _, v := range brandMap {
		result = append(result, v)
	}

	return result, nil
}
