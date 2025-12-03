package main

import (
	"pitjarus_be/pkg/config"
	"pitjarus_be/pkg/handler"
	"pitjarus_be/pkg/repository"
	"pitjarus_be/pkg/routes"
	"pitjarus_be/pkg/service"

	"log"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	godotenv.Load()

	db, err := config.ConnectDB()
	if err != nil {
		log.Fatal("DB Connection failed: ", err)
	}

	repo := repository.NewReportRepository(db)
	service := service.NewReportService(repo)
	handler := handler.NewReportHandler(service)

	r := gin.Default()
	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"*"},
		AllowMethods:     []string{"*"},
		AllowHeaders:     []string{"*"},
		AllowCredentials: true,
	}))
	routes.RegisterRoutes(r, handler)

	r.Run(":8080")
}
