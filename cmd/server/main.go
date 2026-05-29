package main

import (
	"context"
	"log"

	"github.com/gin-gonic/gin"

	"toa-an-ai-backend/internal/config"
	"toa-an-ai-backend/internal/database"
	"toa-an-ai-backend/internal/handler"
	"toa-an-ai-backend/internal/llm"
	"toa-an-ai-backend/internal/repository"
	"toa-an-ai-backend/internal/service"
)

func main() {
	ctx := context.Background()

	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}

	pool, err := database.NewPostgresPool(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("failed to connect database: %v", err)
	}
	defer pool.Close()

	if err := database.Migrate(ctx, pool); err != nil {
		log.Fatalf("failed to migrate database: %v", err)
	}

	caseRepo := repository.NewPostgresCaseRepository(pool)
	llmClient := llm.NewOpenRouterClient(cfg.OpenRouterAPIKey, cfg.OpenRouterModel, cfg.OpenRouterSiteURL, cfg.OpenRouterSiteName)
	judgeService := service.NewJudgeService(llmClient, caseRepo)

	r := gin.Default()
	handler.RegisterRoutes(r, judgeService)

	addr := ":" + cfg.AppPort
	log.Printf("Tòa Án AI backend listening on %s", addr)
	if err := r.Run(addr); err != nil {
		log.Fatalf("server stopped: %v", err)
	}
}
