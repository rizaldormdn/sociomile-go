package handler

import (
	"errors"
	"fmt"
	"log"
	"net/http"
	"sociomile/modules/tenant/dto"
	"sociomile/modules/tenant/services"
	"sociomile/pkg/response"
	"strconv"

	"github.com/gin-gonic/gin"
)

type TenantHandler struct {
	tenantService *services.TenantService
}

func NewTenantHandler(tenantService *services.TenantService) *TenantHandler {
	return &TenantHandler{tenantService: tenantService}
}

// @Summary     Create tenant
// @Tags        Tenant
// @Accept      json
// @Produce     json
// @Param       request body dto.CreateTenantRequest true "Create tenant request"
// @Success     201 {object} response.DataWrapper[dto.TenantResponse]
// @Failure     400 {object} response.DataWrapper[any]
// @Router      /tenants [post]
func (h *TenantHandler) Create(c *gin.Context) {
	var req dto.CreateTenantRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		log.Printf("Create tenant bind error: %v", err)
		response.ErrorWithCode(c, http.StatusBadRequest, fmt.Sprintf("invalid request payload %v", err))
		return
	}

	tenant, err := h.tenantService.Create(c.Request.Context(), req)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Failed to create tenant")
		return
	}

	response.Created(c, "Tenant created", tenant)
}

// @Summary     Get all tenants
// @Tags        Tenant
// @Produce     json
// @Param       page query int false "Page" default(1)
// @Param       limit query int false "Limit" default(10)
// @Success     200 {object} response.DataWrapper[[]dto.TenantResponse]
// @Router      /tenants [get]
func (h *TenantHandler) GetAll(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))

	tenants, total, err := h.tenantService.GetAll(c.Request.Context(), page, limit)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Failed to fetch tenants")
		return
	}

	response.Success(c, "Tenants fetched", tenants, response.Metadata(page, limit, int(total)))
}

// @Summary     Get tenant by ID
// @Tags        Tenant
// @Produce     json
// @Param       id path int true "Tenant ID"
// @Success     200 {object} response.DataWrapper[dto.TenantResponse]
// @Failure     404 {object} response.DataWrapper[any]
// @Router      /tenants/{id} [get]
func (h *TenantHandler) GetByID(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.ErrorWithCode(c, http.StatusBadRequest, "Invalid tenant ID")
		return
	}

	tenant, err := h.tenantService.GetByID(c.Request.Context(), uint(id))
	if err != nil {
		if errors.Is(err, services.ErrTenantNotFound) {
			response.ErrorWithCode(c, http.StatusNotFound, "Tenant not found")
			return
		}
		response.Error(c, http.StatusInternalServerError, "Failed to fetch tenant")
		return
	}

	response.Success(c, "Tenant fetched", tenant, nil)
}
