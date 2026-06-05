package router

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/marcovanlill/mongodb-demo/backend/internal/config"
	"github.com/marcovanlill/mongodb-demo/backend/internal/handler"
)

func SetupRouter(cfg config.Config, studentHandler *handler.StudentHandler) *gin.Engine {
	app := gin.Default()

	app.Use(func(c *gin.Context) {
		// Keep CORS simple so the React app can call the Go API from another local port.
		allowedOrigin := cfg.AllowedOrigin
		requestOrigin := c.GetHeader("Origin")
		if requestOrigin == "http://localhost:5173" || requestOrigin == "http://127.0.0.1:5173" {
			allowedOrigin = requestOrigin
		}

		c.Writer.Header().Set("Access-Control-Allow-Origin", allowedOrigin)
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")

		if c.Request.Method == http.MethodOptions {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}

		c.Next()
	})

	app.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message": "student management API is healthy"})
	})

	// Versioned routing makes it easy to grow the API without breaking older clients.
	api := app.Group("/api/v1")
	studentHandler.Register(api)

	return app
}
