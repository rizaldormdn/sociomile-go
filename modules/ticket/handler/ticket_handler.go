package handler

import (
	"log/slog"
	"net/http"
	"sociomile/middleware"
	"sociomile/modules/ticket/dto"
	"sociomile/modules/ticket/services"
	"sociomile/pkg/response"
	"strconv"

	"github.com/gin-gonic/gin"
)

type TicketHandler struct {
	ticketService *services.TicketService
}

func NewTicketHandler(ticketService *services.TicketService) *TicketHandler {
	return &TicketHandler{ticketService: ticketService}
}

// @Summary     Escalate conversation to ticket
// @Tags        Ticket
// @Security    BearerAuth
// @Accept      json
// @Produce     json
// @Param       id path int true "Conversation ID"
// @Param       request body dto.EscalateRequest true "Escalate request"
// @Success     201 {object} response.DataWrapper[dto.TicketResponse]
// @Failure     400 {object} response.DataWrapper[any]
// @Failure     404 {object} response.DataWrapper[any]
// @Failure     409 {object} response.DataWrapper[any]
// @Router      /conversations/{id}/escalate [post]
func (h *TicketHandler) Escalate(c *gin.Context) {
	ctx := c.Request.Context()
	tenantID := middleware.GetTenantIDFromContext(ctx)
	agentID := middleware.GetUserIDFromContext(ctx)

	conversationID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		slog.WarnContext(ctx, "Invalid conversation ID", "error", err)
		response.ErrorWithCode(c, http.StatusBadRequest, "Invalid conversation ID")
		return
	}

	var req dto.EscalateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		slog.WarnContext(ctx, "Invalid request payload", "error", err)
		response.ErrorWithCode(c, http.StatusBadRequest, "Invalid request payload")
		return
	}

	slog.InfoContext(ctx, "Escalating conversation to ticket",
		"tenant_id", tenantID,
		"conversation_id", conversationID,
		"agent_id", agentID,
		"title", req.Title,
		"priority", req.Priority,
	)

	ticket, err := h.ticketService.Escalate(ctx, tenantID, uint(conversationID), agentID, req)
	if err != nil {
		slog.ErrorContext(ctx, "Failed to escalate conversation", "error", err)
		response.HandleError(c, err)
		return
	}

	slog.InfoContext(ctx, "Conversation escalated successfully",
		"ticket_id", ticket.ID,
		"conversation_id", conversationID,
	)

	response.Created(c, "Conversation escalated to ticket", ticket)
}

// @Summary     Get all tickets
// @Tags        Ticket
// @Security    BearerAuth
// @Produce     json
// @Param       page query int false "Page number" default(1)
// @Param       limit query int false "Items per page" default(10)
// @Success     200 {object} response.DataWrapper[dto.TicketResponse]
// @Router      /tickets [get]
func (h *TicketHandler) GetAll(c *gin.Context) {
	ctx := c.Request.Context()
	tenantID := middleware.GetTenantIDFromContext(ctx)

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))

	slog.InfoContext(ctx, "Fetching tickets",
		"tenant_id", tenantID,
		"page", page,
		"limit", limit,
	)

	tickets, total, err := h.ticketService.GetAll(ctx, tenantID, page, limit)
	if err != nil {
		slog.ErrorContext(ctx, "Failed to fetch tickets", "error", err)
		response.ErrorWithCode(c, http.StatusInternalServerError, "Failed to fetch tickets")
		return
	}

	response.Success(c, "Tickets fetched", tickets, response.Metadata(page, limit, int(total)))
}

// @Summary     Update ticket status (admin only)
// @Tags        Ticket
// @Security    BearerAuth
// @Accept      json
// @Produce     json
// @Param       id path int true "Ticket ID"
// @Param       request body dto.UpdateTicketStatusRequest true "Update status request"
// @Success     200 {object} response.DataWrapper[any]
// @Failure     403 {object} response.DataWrapper[any]
// @Failure     404 {object} response.DataWrapper[any]
// @Router      /tickets/{id}/status [patch]
func (h *TicketHandler) UpdateStatus(c *gin.Context) {
	ctx := c.Request.Context()
	tenantID := middleware.GetTenantIDFromContext(ctx)
	userID := middleware.GetUserIDFromContext(ctx)
	role := middleware.GetRoleFromContext(ctx)

	ticketID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		slog.WarnContext(ctx, "Invalid ticket ID", "error", err)
		response.ErrorWithCode(c, http.StatusBadRequest, "Invalid ticket ID")
		return
	}

	var req dto.UpdateTicketStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		slog.WarnContext(ctx, "Invalid request payload", "error", err)
		response.ErrorWithCode(c, http.StatusBadRequest, "Invalid request payload")
		return
	}

	slog.InfoContext(ctx, "Updating ticket status",
		"tenant_id", tenantID,
		"ticket_id", ticketID,
		"user_id", userID,
		"role", role,
		"new_status", req.Status,
	)

	if err := h.ticketService.UpdateStatus(ctx, tenantID, uint(ticketID), userID, role, req.Status); err != nil {
		slog.ErrorContext(ctx, "Failed to update ticket status", "error", err)
		response.HandleError(c, err)
		return
	}

	slog.InfoContext(ctx, "Ticket status updated successfully",
		"ticket_id", ticketID,
		"new_status", req.Status,
	)

	response.Success[any](c, "Ticket status updated", nil, nil)
}
