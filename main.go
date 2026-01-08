package main

import (
	"amirbakhtiari/haft-gallery/internal/adapters/handlers"
	"amirbakhtiari/haft-gallery/internal/adapters/repository"
	"amirbakhtiari/haft-gallery/internal/config"
	"amirbakhtiari/haft-gallery/internal/core/services"
	"log"
	"os"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func main() {
	cfg := config.LoadConfig()

	db := repository.InitDB(cfg)

	repo := repository.NewPostgresRepository(db)
	service := services.NewImageService(repo)
	handler := handlers.NewImageHandler(service)

	r := gin.Default()

	r.Use(cors.Default())

	createUploadsFolder()

	r.Static("/uploads", "./uploads")

	api := r.Group("/api/v1")
	{
		api.POST("/images/upload", handler.UploadHandle)

		api.GET("/images", handler.ListHandle)
	}

	log.Printf("Server runing on %s...", cfg.ServerPort)
	if err := r.Run(":" + cfg.ServerPort); err != nil {
		log.Fatalf("failed to run server %v", err)
	}
}

func createUploadsFolder() {
	if _, err := os.Stat("uploads"); os.IsNotExist(err) {
		log.Println("creating uploads...")
		err := os.Mkdir("uploads", 0755)
		if err != nil {
			log.Fatal("failed to create upload dir", err)
		}
	}
}
