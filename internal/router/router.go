package router

import (
	"time"

	"sociomile/middleware"
	authHandler "sociomile/modules/auth/handler"
	authServices "sociomile/modules/auth/services"
	channelHandler "sociomile/modules/channel/handler"
	conversationHandler "sociomile/modules/conversation/handler"
	tenantHandler "sociomile/modules/tenant/handler"
	ticketHandler "sociomile/modules/ticket/handler"
	"sociomile/pkg/websocket"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

type Handlers struct {
	Auth         *authHandler.AuthHandler
	Channel      *channelHandler.ChannelHandler
	Conversation *conversationHandler.ConversationHandler
	Ticket       *ticketHandler.TicketHandler
	AuthService  *authServices.AuthService
	Tenant       *tenantHandler.TenantHandler
	WebSocket    *websocket.WSHandler
}

func Setup(h *Handlers, redisClient *redis.Client) *gin.Engine {
	r := gin.New()

	r.Use(middleware.LoggerMiddleware())
	r.Use(gin.Recovery())
	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:5173"},
		AllowMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	setupRoutes(r, h)

	return r
}

func setupRoutes(r *gin.Engine, h *Handlers) {
	// Swagger
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
	// Auth
	auth := r.Group("/auth")
	{
		auth.POST("/register", h.Auth.Register)
		auth.POST("/login", h.Auth.Login)
	}

	r.POST("/channel/webhook",
		middleware.RateLimitMiddleware(100, time.Minute),
		h.Channel.Webhook,
	)

	// Tenant
	r.POST("/tenant", h.Tenant.Create)
	r.GET("/tenant", h.Tenant.GetAll)
	r.GET("/tenant/:id", h.Tenant.GetByID)
	r.GET("/ws", h.WebSocket.WebSocket)

	// Protected
	api := r.Group("/", middleware.JWTMiddleware(h.AuthService))
	{
		api.POST("/ws/ticket", h.WebSocket.IssueTicket)
		api.POST("/conversations/:id/subscribe", h.WebSocket.SubscribeToConversation)

		user := api.Group("/user")
		{
			user.GET("/agents", middleware.RoleMiddleware("admin"), h.Auth.FindAgent)
		}
		// Conversations
		conversations := api.Group("/conversations")
		{
			conversations.GET("", h.Conversation.GetAll)
			conversations.GET("/:id", h.Conversation.GetByID)
			conversations.POST("/:id/message", h.Conversation.AgentReply)
			conversations.PATCH("/:id/assign", h.Conversation.AssignAgent)
			conversations.PATCH("/:id/status", middleware.RoleMiddleware("agent", "admin"), h.Conversation.UpdateStatus)
			conversations.PATCH("/:id/read", h.Conversation.MarkAsRead)
			conversations.POST("/:id/escalate",
				middleware.RoleMiddleware("agent"),
				h.Ticket.Escalate,
			)
		}

		// Tickets
		tickets := api.Group("/tickets")
		{
			tickets.GET("", h.Ticket.GetAll)
			tickets.PATCH("/:id/status",
				middleware.RoleMiddleware("admin"),
				h.Ticket.UpdateStatus,
			)
		}
	}
}
