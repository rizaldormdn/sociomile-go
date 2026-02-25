package app

import (
	"context"
	"log"
	"log/slog"
	"os"
	_ "sociomile/docs"
	"sociomile/internal/router"
	authHandler "sociomile/modules/auth/handler"
	authRepositories "sociomile/modules/auth/repositories"
	authServices "sociomile/modules/auth/services"

	channelHandler "sociomile/modules/channel/handler"
	channelRepositories "sociomile/modules/channel/repositories"
	channelServices "sociomile/modules/channel/services"

	conversationHandler "sociomile/modules/conversation/handler"
	conversationRepositories "sociomile/modules/conversation/repositories"
	conversationServices "sociomile/modules/conversation/services"

	ticketHandler "sociomile/modules/ticket/handler"
	ticketRepositories "sociomile/modules/ticket/repositories"
	ticketServices "sociomile/modules/ticket/services"

	tenantHandler "sociomile/modules/tenant/handler"
	tenentRepositories "sociomile/modules/tenant/repositories"
	tenentServices "sociomile/modules/tenant/services"

	"sociomile/pkg/database"
	"sociomile/pkg/events"
	"sociomile/pkg/redis"
	"sociomile/pkg/websocket"
)

func Run() {
	ctx := context.Background()

	redisConfig := redis.LoadRedisConfig()
	if err := redis.InitClient(ctx, redisConfig); err != nil {
		slog.Warn("Redis not available, continuing without rate limiting",
			"error", err,
		)

	}
	db := database.ConnectDatabase()

	hub := websocket.NewHub()
	go hub.Run()

	publisher := events.NewPublisher()

	activityLogger := events.NewActivityLogger(db)

	wsSubscriber := websocket.NewWebSocketSubscriber(hub)

	publisher.Subscribe(activityLogger)
	publisher.Subscribe(wsSubscriber)

	// Repositories
	authRepo := authRepositories.NewAuthRepository(db)
	channelRepo := channelRepositories.NewChannelRepository(db)
	conversationRepo := conversationRepositories.NewConversationRepository(db)
	ticketRepo := ticketRepositories.NewTicketRepository(db)
	tenantRepo := tenentRepositories.NewTenantRepository(db)

	// Services
	authService := authServices.NewAuthService(authRepo, os.Getenv("JWT_SECRET"), publisher)
	channelService := channelServices.NewChannelService(channelRepo, publisher)
	conversationService := conversationServices.NewConversationService(conversationRepo, publisher)
	ticketService := ticketServices.NewTicketService(ticketRepo, conversationRepo, publisher)
	tenantService := tenentServices.NewTenantService(tenantRepo, publisher)

	// Handlers
	handlers := &router.Handlers{
		Auth:         authHandler.NewAuthHandler(authService),
		Channel:      channelHandler.NewChannelHandler(channelService),
		Conversation: conversationHandler.NewConversationHandler(conversationService),
		Ticket:       ticketHandler.NewTicketHandler(ticketService),
		AuthService:  authService,
		Tenant:       tenantHandler.NewTenantHandler(tenantService),
		WebSocket:    websocket.NewWSHandler(hub),
	}

	slog.Info("Activity Logger registered",
		"subscribers", "ActivityLogger",
		"websocket_hub", "running",
	)

	// Router
	r := router.Setup(handlers, redis.GetClient())
	port := os.Getenv("APP_PORT")
	if port == "" {
		port = "7001"
	}

	// Start Server
	slog.Info("server starting", "port", port)
	if err := r.Run(":" + port); err != nil {
		log.Fatalf("failed to start server: %v", err)
	}
}
