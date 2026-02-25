package handler

import (
	"fmt"
	"log/slog"
	"net/http"
	"sociomile/modules/channel/dto"
	"sociomile/modules/channel/services"
	"sociomile/pkg/response"

	"github.com/gin-gonic/gin"
)

type ChannelHandler struct {
	channelService *services.ChannelService
}

func NewChannelHandler(channelService *services.ChannelService) *ChannelHandler {
	return &ChannelHandler{channelService: channelService}
}

// @Summary     Incoming message webhook
// @Tags        Channel
// @Accept      json
// @Produce     json
// @Param       request body dto.WebhookRequest true "Webhook request"
// @Success     200 {object} response.DataWrapper[dto.WebhookResponse]
// @Failure     400 {object} response.DataWrapper[any]
// @Router      /channel/webhook [post]
func (h *ChannelHandler) Webhook(c *gin.Context) {
	var req dto.WebhookRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		slog.Error("Webhook bind error", "error", err)
		response.ErrorWithCode(c, http.StatusBadRequest, fmt.Sprintf("Invalid request payload: %v", err))
		return
	}

	slog.Info("Webhook received",
		"tenant_id", req.TenantID,
		"channel", req.Channel,
		"customer", req.CustomerExternalID,
		"message_length", len(req.Message),
	)

	result, err := h.channelService.HandleIncomingMessage(c.Request.Context(), req)
	if err != nil {
		slog.Error("Webhook processing failed", "error", err)
		response.ErrorWithCode(c, http.StatusInternalServerError, "Failed to process incoming message")
		return
	}
	response.Success(c, "Message received", result, nil)
}
