package main

import (
	"log"
	"net/http"
	"runtime"
	"time"

	"github.com/biteminds/msg-meta-conn/internal/handlers"
	"github.com/biteminds/msg-meta-conn/internal/repository"
	"github.com/biteminds/msg-meta-conn/internal/service"
	"github.com/biteminds/msg-meta-conn/pkg/config"
	"github.com/gin-gonic/gin"
)

func main() {

	// if err := godotenv.Load(); err != nil {
	// 	log.Println("No .env file found")
	// }
	cfg := config.LoadConfig()
	log.Printf("Starting server in %s mode on port %s", cfg.AppEnv, cfg.Port)
	log.Printf("WhatsApp API URL: %s", cfg.WhatsAppAPIURL)

	// Iinitialize router
	router := gin.Default()

	repository := repository.NewMessageRepository(cfg.WhatsAppAPIURL, cfg.WhatsAppAccessToken)
	service := service.NewMessageService(repository)
	handler := handlers.NewMessageHandler(service)
	handlers.SetupRoutes(router, handler)

	// Middlewares
	router.Use(gin.Logger())
	router.Use(gin.Recovery())

	//  base paths
	router.GET("/health", healthCheck)
	router.GET("/version", versionHandler)

	// Start server
	port := cfg.Port

	log.Printf("Server running on port %s", port)
	log.Fatal(router.Run(":" + port))
}

func healthCheck(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status":    "healthy",
		"timestamp": time.Now().UTC(),
	})
}

func versionHandler(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"version": "1.0.0",
		"go":      goVersion(),
	})
}

func goVersion() string {
	return runtime.Version()
}
