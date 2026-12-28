package handlers

import (
	"net/http"
	"server/internal/apperr"
	"server/internal/apputil"
	"server/internal/dto"
	"server/internal/models"
	"server/internal/service"
	"server/internal/websocket"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type MessageHandler struct {
	messageService service.MessageService
}

func NewMessageHandler(messageService service.MessageService) *MessageHandler {
	return &MessageHandler{
		messageService: messageService,
	}
}

func (h *MessageHandler) ChannelSocket(hub *websocket.Hub) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, err := apputil.GetUserID(c)
		if err != nil {
			dto.RespondError(c, err)
			return
		}
		channelID, err := uuid.Parse(c.Param("channelId"))
		if err != nil {
			dto.RespondError(c, apperr.BadRequest("INVALID_ID", "Invalid channel ID format"))
			return
		}
		client := hub.BeginJoin(userID.String(), channelID.String())
		defer client.CancelJoin()
		if err := h.messageService.RequireChannelAccess(c.Request.Context(), channelID, userID); err != nil {
			dto.RespondError(c, err)
			return
		}
		client.ServeWs(c.Writer, c.Request)
	}
}

func (h *MessageHandler) HandleSendMessage(c *gin.Context) {
	channelIdParam := c.Param("channelId")
	channelId, err := uuid.Parse(channelIdParam)
	if err != nil {
		dto.RespondError(c, apperr.BadRequest("INVALID_ID", "Invalid channel ID format"))
		return
	}

	userId, err := apputil.GetUserID(c)
	if err != nil {
		dto.RespondError(c, err)
		return
	}

	var req dto.SendMessageRequest
	if !apputil.BindAndValidate(c, &req) {
		return
	}

	message, err := h.messageService.SendMessage(c.Request.Context(), channelId, userId, req.Content)
	if err != nil {
		dto.RespondError(c, err)
		return
	}
	dto.RespondSuccess(c, http.StatusOK, "Message sent", message)

}

func (h *MessageHandler) HandleGetChannelMessages(c *gin.Context) {
	channelIdParam := c.Param("channelId")
	channelId, err := uuid.Parse(channelIdParam)
	if err != nil {
		dto.RespondError(c, apperr.BadRequest("INVALID_ID", "Invalid channel ID format"))
		return
	}

	userId, err := apputil.GetUserID(c)
	if err != nil {
		dto.RespondError(c, err)
		return
	}

	var before *models.MessageCursor
	if beforeQuery := c.Query("before"); beforeQuery != "" {
		before, err = dto.ParseMessageCursor(beforeQuery)
		if err != nil {
			dto.RespondError(c, apperr.BadRequest("INVALID_CURSOR", "Expected a next_cursor value or RFC3339 timestamp for before"))
			return
		}
	}
	limit := 50
	if limitQuery := c.Query("limit"); limitQuery != "" {
		if parsedLimit, err := strconv.Atoi(limitQuery); err == nil && parsedLimit > 0 {
			limit = parsedLimit
		}
	}

	result, err := h.messageService.GetChannelMessages(c.Request.Context(), channelId, userId, before, limit)
	if err != nil {
		dto.RespondError(c, err)
		return
	}

	dto.RespondSuccess(c, http.StatusOK, "Messages retrieved successfully", result)
}
