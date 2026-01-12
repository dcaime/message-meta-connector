package handlers

import (
	"net/http"

	"github.com/biteminds/msg-meta-conn/internal/models"
	"github.com/biteminds/msg-meta-conn/internal/service"
	"github.com/gin-gonic/gin"
)

type MessageHandler struct {
	messageService service.MessageService
}

func NewMessageHandler(s service.MessageService) *MessageHandler {
	return &MessageHandler{messageService: s}
}

func (h *MessageHandler) CreateMessage(c *gin.Context) {
	var req models.MessageRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	msg := req.ToMessage()
	message, err := h.messageService.CreateMessage(c, msg)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, message)
}
