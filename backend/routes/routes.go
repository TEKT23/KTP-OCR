package routes

import (
	"biodata-ocr/backend/handlers"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func SetupRouter(db *gorm.DB) *gin.Engine {
	r := gin.Default()

	// CORS configuration
	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:3000", "http://frontend:3000", "*"},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Accept", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
	}))

	// Health check
	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	// Initialize handlers
	biodataHandler := handlers.NewBiodataHandler(db)
	ocrHandler := handlers.NewOCRHandler()

	// API routes
	api := r.Group("/api")
	{
		// OCR
		api.POST("/ocr/scan", ocrHandler.ScanKTP)

		// Biodata CRUD
		api.GET("/biodata", biodataHandler.ListBiodata)
		api.POST("/biodata", biodataHandler.CreateBiodata)
		api.GET("/biodata/:id", biodataHandler.GetBiodata)
		api.PUT("/biodata/:id", biodataHandler.UpdateBiodata)
		api.DELETE("/biodata/:id", biodataHandler.DeleteBiodata)
	}

	return r
}
