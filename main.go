package main

import (
	"jwt-auth-api/handlers"
	"jwt-auth-api/middleware"
	"log"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func main() {
	// Setup Gin router
	r := gin.Default()

	// Setup CORS untuk allow request dari frontend
	config := cors.DefaultConfig()
	config.AllowAllOrigins = true // Untuk development
	config.AllowMethods = []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"}
	config.AllowHeaders = []string{"Origin", "Content-Type", "Authorization"}
	r.Use(cors.New(config))

	// Serve static files dari folder public
	r.Static("/public", "./public")
	
	// Route untuk halaman utama
	r.StaticFile("/", "./public/index.html")

	// API routes
	r.POST("/register", handlers.Register)
	r.POST("/login", handlers.Login)

	// Protected routes
	protected := r.Group("/")
	protected.Use(middleware.AuthMiddleware())
	{
		protected.GET("/protected", handlers.GetProfile)
	}

	// Jalankan server
	log.Println("Server running on http://localhost:8080")
	log.Println("Dashboard: http://localhost:8080")
	if err := r.Run(":8080"); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}