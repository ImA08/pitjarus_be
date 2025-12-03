package models

type BrandValue struct {
	Brand string             `json:"brand"`
	Areas map[string]float64 `json:"areas"`
}
