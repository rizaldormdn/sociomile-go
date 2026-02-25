package handler

import (
	"log/slog"
	"net/http"
	"sociomile/middleware"
	"sociomile/modules/conversation/dto"
	"sociomile/modules/conversation/services"
	"sociomile/pkg/response"
	"strconv"

	"github.com/gin-gonic/gin"
)

type ConversationHandler struct {
	conversationService *services.ConversationService
}

func NewConversationHandler(conversationService *services.ConversationService) *ConversationHandler {
	return &ConversationHandler{conversationService: conversationService}
}

// @Summary     List conversations
// @Tags        Conversation
// @Security    BearerAuth
// @Produce     json
// @Param       status query string false "Filter by status (open/assigned/closed)"
// @Param       assigned_agent query int false "Filter by agent ID"
// @Param       page query int false "Page number" default(1)
// @Param       limit query int false "Items per page" default(10)
// @Success     200 {object} response.DataWrapper[dto.ConversationListResponse]
// @Failure     401 {object} response.DataWrapper[any]
// @Router      /conversations [get]
func (h *ConversationHandler) GetAll(c *gin.Context) {
	ctx := c.Request.Context()
	tenantID := middleware.GetTenantIDFromContext(ctx)
	userID := middleware.GetUserIDFromContext(ctx)
	role := middleware.GetRoleFromContext(ctx)

	var req dto.ConversationListRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		slog.WarnContext(ctx, "Invalid query params", "error", err)
		response.ErrorWithCode(c, http.StatusBadRequest, "Invalid query params")
		return
	}

	slog.InfoContext(ctx, "Listing conversations",
		"tenant_id", tenantID,
		"user_id", userID,
		"role", role,
		"page", req.Page,
		"limit", req.Limit,
	)

	items, total, err := h.conversationService.GetAll(ctx, tenantID, userID, req, role)
	if err != nil {
		slog.ErrorContext(ctx, "Failed to list conversations", "error", err)
		response.ErrorWithCode(c, http.StatusInternalServerError, "Failed to fetch conversations")
		return
	}

	response.Success(c, "Conversations list fetched", items, response.Metadata(req.Page, req.Limit, int(total)))
}

// @Summary     Get conversation detail with messages
// @Tags        Conversation
// @Security    BearerAuth
// @Produce     json
// @Param       id path int true "Conversation ID"
// @Success     200 {object} response.DataWrapper[dto.ConversationDetailMessage]
// @Failure     404 {object} response.DataWrapper[any]
// @Router      /conversations/{id} [get]
func (h *ConversationHandler) GetByID(c *gin.Context) {
	ctx := c.Request.Context()
	tenantID := middleware.GetTenantIDFromContext(ctx)

	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		slog.WarnContext(ctx, "Invalid conversation ID", "error", err)
		response.ErrorWithCode(c, http.StatusBadRequest, "Invalid conversation ID")
		return
	}

	slog.InfoContext(ctx, "Fetching conversation detail",
		"tenant_id", tenantID,
		"conversation_id", id,
	)

	conversation, err := h.conversationService.GetByID(ctx, tenantID, uint(id))
	if err != nil {
		slog.ErrorContext(ctx, "Failed to fetch conversation detail", "error", err)
		response.HandleError(c, err)
		return
	}

	response.Success(c, "Conversation detail fetched", conversation, nil)
}

// @Summary     Agent reply to conversation
// @Tags        Conversation
// @Security    BearerAuth
// @Accept      json
// @Produce     json
// @Param       id path int true "Conversation ID"
// @Param       request body dto.AgentReplyRequest true "Reply request"
// @Success     200 {object} response.DataWrapper[any]
// @Failure     400 {object} response.DataWrapper[any]
// @Failure     403 {object} response.DataWrapper[any]
// @Router      /conversations/{id}/messages [post]
func (h *ConversationHandler) AgentReply(c *gin.Context) {
	ctx := c.Request.Context()
	tenantID := middleware.GetTenantIDFromContext(ctx)
	agentID := middleware.GetUserIDFromContext(ctx)

	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		slog.WarnContext(ctx, "Invalid conversation ID", "error", err)
		response.ErrorWithCode(c, http.StatusBadRequest, "Invalid conversation ID")
		return
	}

	var req dto.AgentReplyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		slog.WarnContext(ctx, "Invalid request payload", "error", err)
		response.ErrorWithCode(c, http.StatusBadRequest, "Invalid request payload")
		return
	}

	slog.InfoContext(ctx, "Agent sending reply",
		"tenant_id", tenantID,
		"conversation_id", id,
		"agent_id", agentID,
		"message_length", len(req.Message),
	)

	if err := h.conversationService.AgentReply(ctx, tenantID, uint(id), agentID, req.Message); err != nil {
		slog.ErrorContext(ctx, "Failed to send agent reply", "error", err)
		response.HandleError(c, err)
		return
	}

	response.Success[any](c, "Message sent", nil, nil)
}

// @Summary     Assign agent to conversation
// @Tags        Conversation
// @Security    BearerAuth
// @Accept      json
// @Produce     json
// @Param       id path int true "Conversation ID"
// @Param       request body dto.AssignAgentRequest true "Assign request"
// @Success     200 {object} response.DataWrapper[any]
// @Failure     400 {object} response.DataWrapper[any]
// @Router      /conversations/{id}/assign [post]
func (h *ConversationHandler) AssignAgent(c *gin.Context) {
	ctx := c.Request.Context()
	tenantID := middleware.GetTenantIDFromContext(ctx)

	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		slog.WarnContext(ctx, "Invalid conversation ID", "error", err)
		response.ErrorWithCode(c, http.StatusBadRequest, "Invalid conversation ID")
		return
	}

	var req dto.AssignAgentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		slog.WarnContext(ctx, "Invalid request payload", "error", err)
		response.ErrorWithCode(c, http.StatusBadRequest, "Invalid request payload")
		return
	}

	slog.InfoContext(ctx, "Assigning agent to conversation",
		"tenant_id", tenantID,
		"conversation_id", id,
		"agent_id", req.AgentID,
	)

	if err := h.conversationService.AssignAgent(ctx, tenantID, uint(id), req.AgentID); err != nil {
		slog.ErrorContext(ctx, "Failed to assign agent", "error", err)
		response.HandleError(c, err)
		return
	}

	response.Success[any](c, "Agent assigned", nil, nil)
}

// @Summary     Update conversation status
// @Tags        Conversation
// @Security    BearerAuth
// @Accept      json
// @Produce     json
// @Param       id path int true "Conversation ID"
// @Param       request body dto.ConversationUpdateRequest true "Update request"
// @Success     200 {object} response.DataWrapper[any]
// @Failure     400 {object} response.DataWrapper[any]
// @Router      /conversations/{id}/status [patch]
func (h *ConversationHandler) UpdateStatus(c *gin.Context) {
	ctx := c.Request.Context()
	tenantID := middleware.GetTenantIDFromContext(ctx)

	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		slog.WarnContext(ctx, "Invalid conversation ID", "error", err)
		response.ErrorWithCode(c, http.StatusBadRequest, "Invalid conversation ID")
		return
	}

	var req dto.ConversationUpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		slog.WarnContext(ctx, "Invalid request payload", "error", err)
		response.ErrorWithCode(c, http.StatusBadRequest, "Invalid request payload")
		return
	}

	if req.Status == nil {
		slog.WarnContext(ctx, "Status is required")
		response.ErrorWithCode(c, http.StatusBadRequest, "Status is required")
		return
	}

	slog.InfoContext(ctx, "Updating conversation status",
		"tenant_id", tenantID,
		"conversation_id", id,
		"new_status", *req.Status,
	)

	if err := h.conversationService.UpdateStatus(ctx, tenantID, uint(id), *req.Status); err != nil {
		slog.ErrorContext(ctx, "Failed to update status", "error", err)
		response.HandleError(c, err)
		return
	}

	response.Success[any](c, "Status updated", nil, nil)
}

// @Summary     Mark conversation as read
// @Tags        Conversation
// @Security    BearerAuth
// @Produce     json
// @Param       id path int true "Conversation ID"
// @Success     200 {object} response.DataWrapper[any]
// @Router      /conversations/{id}/read [patch]
func (h *ConversationHandler) MarkAsRead(c *gin.Context) {
	ctx := c.Request.Context()
	tenantID := middleware.GetTenantIDFromContext(ctx)

	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		slog.WarnContext(ctx, "Invalid conversation ID", "error", err)
		response.ErrorWithCode(c, http.StatusBadRequest, "Invalid conversation ID")
		return
	}

	slog.InfoContext(ctx, "Marking conversation as read",
		"tenant_id", tenantID,
		"conversation_id", id,
	)

	if err := h.conversationService.MarkAsRead(ctx, tenantID, uint(id)); err != nil {
		slog.ErrorContext(ctx, "Failed to mark as read", "error", err)
		response.HandleError(c, err)
		return
	}

	response.Success[any](c, "Marked as read", nil, nil)
}
