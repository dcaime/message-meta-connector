package handlers

import "github.com/gin-gonic/gin"

func SetupRoutes(router *gin.Engine, messageHandler *MessageHandler) {
	api := router.Group("/api/v1")
	{
		api.POST("/messages", messageHandler.CreateMessage)
		// api.GET("/messages/:id", messageHandler.GetMessage)
		// api.PUT("/messages/:id", messageHandler.UpdateMessage)
		// api.DELETE("/messages/:id", messageHandler.DeleteMessage)
	}
}
