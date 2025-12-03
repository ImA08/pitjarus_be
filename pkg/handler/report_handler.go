package handler

import (
	"net/http"
	"pitjarus_be/pkg/service"

	"github.com/gin-gonic/gin"
)

type ReportHandler struct {
	Service *service.ReportService
}

type FilterRequest struct {
	Area     string `json:"area"`
	DateFrom string `json:"dateFrom"`
	DateTo   string `json:"dateTo"`
}

type ResponsePayload struct {
	AreaChart interface{} `json:"areaChart"`
	BrandGrid interface{} `json:"brandGrid"`
}

func NewReportHandler(s *service.ReportService) *ReportHandler {
	return &ReportHandler{Service: s}
}

func (h *ReportHandler) GenerateReport(c *gin.Context) {
	var req FilterRequest

	if err := c.BindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request"})
		return
	}

	areas, brands, err := h.Service.GenerateReport(req.Area, req.DateFrom, req.DateTo)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, ResponsePayload{
		AreaChart: areas,
		BrandGrid: brands,
	})
}
