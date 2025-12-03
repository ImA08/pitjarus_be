package main

import (
	"pitjarus_be/pkg/config"

	"log"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	godotenv.Load()

	db, err := config.ConnectDB()
	if err != nil {
		log.Fatal("DB Connection failed: ", err)
	}

	r := gin.Default()

	r.Run(":8080")
}
