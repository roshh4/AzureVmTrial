package routes

import (
	"vmTry1-backend/handlers"

	"github.com/gin-gonic/gin"
)

// SetupRoutes configures all the routes for the application
func SetupRoutes(r *gin.Engine) {
	// Health check
	r.GET("/health", handlers.HealthCheck)

	// API routes group
	api := r.Group("/api")
	{
		// Data endpoints
		data := api.Group("/data")
		{
			data.GET("", handlers.GetData)           // GET /api/data
			data.GET("/:id", handlers.GetDataByID)   // GET /api/data/:id
			data.POST("", handlers.CreateData)       // POST /api/data
			data.PUT("/:id", handlers.UpdateData)    // PUT /api/data/:id
			data.DELETE("/:id", handlers.DeleteData) // DELETE /api/data/:id
		}

		// Example endpoint
		api.GET("/hello", func(c *gin.Context) {
			c.JSON(200, gin.H{
				"success": true,
				"message": "Hello from Go backend!",
			})
		})

		// Add more route groups here as needed
		// users := api.Group("/users")
		// auth := api.Group("/auth")
		// etc.
	}
} 