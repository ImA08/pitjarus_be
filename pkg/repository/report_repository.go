package repository

import (
	"database/sql"
)

// Raw data structures
type RawAreaRow struct {
	Area       string
	Compliance float64
}

type RawBrandRow struct {
	Brand      string
	Area       string
	Compliance float64
}

type ReportRepository struct {
	DB *sql.DB
}

func NewReportRepository(db *sql.DB) *ReportRepository {
	return &ReportRepository{DB: db}
}

func (r *ReportRepository) GetRawAreaRows(area, dateFrom, dateTo string) ([]RawAreaRow, error) {

	query := `
		SELECT 
			sa.area_name,
			r.compliance
		FROM report_product r
		JOIN store s ON s.store_id = r.store_id
		JOIN store_area sa ON sa.area_id = s.area_id
		WHERE r.tanggal BETWEEN $1 AND $2
		  AND ($3 = '' OR $3 = 'All' OR sa.area_name = $3)
		ORDER BY sa.area_name
	`

	rows, err := r.DB.Query(query, dateFrom, dateTo, area)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []RawAreaRow

	for rows.Next() {
		var row RawAreaRow
		if err := rows.Scan(&row.Area, &row.Compliance); err != nil {
			return nil, err
		}
		results = append(results, row)
	}

	return results, nil
}

func (r *ReportRepository) GetRawBrandRows(area, dateFrom, dateTo string) ([]RawBrandRow, error) {

	query := `
		SELECT 
			p.product_name AS brand,
			sa.area_name   AS area,
			r.compliance
		FROM report_product r
		JOIN product p ON p.product_id = r.product_id
		JOIN store s ON s.store_id = r.store_id
		JOIN store_area sa ON sa.area_id = s.area_id
		WHERE r.tanggal BETWEEN $1 AND $2
		  AND ($3 = '' OR $3 = 'All' OR sa.area_name = $3)
		ORDER BY p.product_name, sa.area_name
	`

	rows, err := r.DB.Query(query, dateFrom, dateTo, area)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []RawBrandRow

	for rows.Next() {
		var row RawBrandRow
		if err := rows.Scan(&row.Brand, &row.Area, &row.Compliance); err != nil {
			return nil, err
		}
		results = append(results, row)
	}

	return results, nil
}
