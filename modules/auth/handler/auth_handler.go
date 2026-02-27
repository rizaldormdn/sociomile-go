package handler

import (
	"fmt"
	"log"
	"net/http"
	"sociomile/middleware"
	"sociomile/modules/auth/dto"
	"sociomile/modules/auth/services"
	"sociomile/pkg/response"

	"github.com/gin-gonic/gin"
)

type AuthHandler struct {
	authService *services.AuthService
}

func NewAuthHandler(authService *services.AuthService) *AuthHandler {
	return &AuthHandler{authService: authService}
}

// @Summary     Register user
// @Tags        Auth
// @Accept      json
// @Produce     json
// @Param       request body dto.RegisterRequest true "Register request"
// @Success     201 {object} response.DataWrapper[dto.RegisterResponseData]
// @Failure     400 {object} response.DataWrapper[any]
// @Failure     401 {object} response.DataWrapper[any]
// @Router      /auth/register [post]
func (h *AuthHandler) Register(c *gin.Context) {
	var req dto.RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		log.Printf("Register bind error %v", err)
		response.ErrorWithCode(c, http.StatusBadRequest, fmt.Sprintf("invalid request payload %v", err))
		return
	}

	userID, err := h.authService.Register(
		c.Request.Context(),
		uint(req.TenantID),
		req.Username,
		req.Email,
		req.Password,
		req.Role,
	)
	if err != nil {
		response.HandleError(c, err)
		return
	}

	response.Created(c, "user registered successfully", dto.RegisterResponseData{
		UserID: userID,
	})
}

// @Summary     Login user
// @Tags        Auth
// @Accept      json
// @Produce     json
// @Param       request body dto.LoginRequest true "Login request"
// @Success     200 {object} response.DataWrapper[dto.LoginResponseData]
// @Failure     400 {object} response.DataWrapper[any]
// @Failure     401 {object} response.DataWrapper[any]
// @Router      /auth/login [post]
func (h *AuthHandler) Login(c *gin.Context) {
	var req dto.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		log.Printf("Login bin error: %v", err)
		response.ErrorWithCode(c, http.StatusBadRequest, fmt.Sprintf("invalid request payload %v", err))
		return
	}

	token, err := h.authService.Login(c.Request.Context(), req.Email, req.Password)
	if err != nil {
		response.HandleError(c, err)
		return
	}

	response.Success(c, "Login successful", dto.LoginResponseData{
		AccessToken:  token.AccessToken,
		RefreshToken: token.RefreshToken,
	}, nil)
}

func (h *AuthHandler) FindAgent(c *gin.Context) {
	ctx := c.Request.Context()
	tenantID := middleware.GetTenantIDFromContext(ctx)
	log.Printf("AuthHandler FindAgent called with tenantID=%d", tenantID)
	agents, err := h.authService.FindAgent(ctx, tenantID)
	log.Printf("AuthHandler FindAgent called with tenantID=%d", tenantID)
	if err != nil {
		response.HandleError(c, err)
		return
	}
	log.Printf("AuthHandler FindAgent called with tenantID=%d", tenantID)
	response.Success(c, "Agents retrieved successfully", agents, nil)
}
