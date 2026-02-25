package main

import (
	"log"
	"os"
	_ "sociomile/docs"
	"sociomile/internal/app"

	"sociomile/pkg/logger"

	"github.com/joho/godotenv"
)

// @title           Sociomile API
// @version         1.0
// @description     Customer support platform
// @host            localhost:7001
// @BasePath        /
// @securityDefinitions.apikey BearerAuth
// @in              header
// @name            Authorization
func main() {
	log.Println("DB_HOST:", os.Getenv("DB_HOST"))
	log.Println("DB_PORT:", os.Getenv("DB_PORT"))
	log.Println("REDIS_ADDR:", os.Getenv("REDIS_ADDR"))
	logger.Init()

	if err := godotenv.Load(); err != nil {
		log.Println("no .env file found, using system env")
	}

	app.Run()
}
