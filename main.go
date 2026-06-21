package main

import (
	"log"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Fatalf("Failed to load environment variables: %v", err)
	}

	InitDB()
	InitRedis()

	r := gin.Default()

	r.MaxMultipartMemory = 50 * 1024 * 1024
	r.POST("/upload", UploadExcel)
	r.GET("/status/:job_id", GetJobStatus)
	r.GET("/contacts", GetContacts)
	r.PUT("/contacts/:id", UpdateContact)
	r.DELETE("/contacts/:id", DeleteContact)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	log.Printf("Starting server on :%s", port)
	if err := r.Run(":" + port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
