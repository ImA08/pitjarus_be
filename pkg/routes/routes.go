package routes

import (
	"pitjarus_be/pkg/handler"

	"github.com/gin-gonic/gin"
)

func RegisterRoutes(r *gin.Engine, h *handler.ReportHandler) {
	r.POST("/report", h.GenerateReport)
}
