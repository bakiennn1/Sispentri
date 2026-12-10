package main

import (
	"log"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"

	"sispentri/backend/config"
	"sispentri/backend/handler"
	"sispentri/backend/repository"
	"sispentri/backend/service"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("file .env tidak ditemukan, lanjut pakai environment OS")
	}

	db, err := config.ConnectDB()
	if err != nil {
		log.Fatal("Database connection failed: ", err)
	}
	log.Println("Database connection established successfully")

	repo := repository.NewRepository(db)
	svc := service.NewService(repo)
	patientHandler := handler.NewPatientHandler(svc)

	router := gin.Default()
	router.POST("/patients", patientHandler.Create)
	router.PUT("/patients/:id", patientHandler.Update)
	router.DELETE("/patients/:id", patientHandler.Delete)

	if err := router.Run(":8080"); err != nil {
		log.Fatal("server gagal berjalan: ", err)
	}
}
