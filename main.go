package main

import (
	"kosthub-api/controllers"
	"kosthub-api/database"
	"kosthub-api/middlewares"
	"os"

	"github.com/gin-gonic/gin"
)

func main() {
	// 1. Koneksi DB
	database.ConnectDB()

	// 2. Inisialisasi Router
	router := gin.Default()

	// 3. Endpoint Publik
	router.POST("/api/register", controllers.Register)
	router.POST("/api/login", controllers.Login)
	
	router.GET("/", func(c *gin.Context) {
		c.JSON(200, gin.H{"message": "API KostHub Berjalan Lancar!"})
	})

	// 4. Endpoint Privat
	protected := router.Group("/api")
	protected.Use(middlewares.AuthMiddleware()) // Pasang middleware "satpam" di sini
	{
		// CRUD Master Data
		protected.POST("/rooms", controllers.CreateRoom)
		protected.GET("/rooms", controllers.GetRooms)
		protected.PUT("/rooms/:id", controllers.UpdateRoom)
		protected.DELETE("/rooms/:id", controllers.DeleteRoom)

		// Transaksi
		protected.POST("/tenants", controllers.CreateTenant)
		protected.GET("/tenants", controllers.GetTenants)

		protected.POST("/payments", controllers.CreatePayment)
		protected.GET("/payments", controllers.GetPayments)
	}

	// 5. Setup Port untuk Railway
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	// 6. Jalankan Server
	router.Run(":" + port)
}