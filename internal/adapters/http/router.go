package http

import (
	"github.com/gin-gonic/gin"

	"crossxhub_project/services/games-api/internal/application/usecases"
)

func NewRouter(app usecases.App) *gin.Engine {
	router := gin.New()
	router.Use(gin.Recovery())
	router.Use(gin.Logger())

	h := NewHandler(app)
	router.GET("/health", h.Health)

	v1 := router.Group("/v1")
	{
		v1.GET("/pilots", h.ListPilots)
		v1.GET("/leaderboard", h.GetLeaderboard)
		v1.GET("/game/cycles/active", h.GetActiveGameCycle)
	}

	protected := v1.Group("/")
	protected.Use(AuthMiddleware(app.Auth))
	{
		protected.GET("/me", h.Me)
		protected.POST("/pilots", h.CreatePilot)
		protected.POST("/results", h.RegisterResult)
		protected.POST("/scores", h.AddScore)
		protected.POST("/game/cycles", h.CreateGameCycle)
		protected.POST("/game/cycles/:id/picks", h.SubmitGameCyclePicks)
		protected.POST("/game/cycles/:id/lock", h.LockGameCycle)
		protected.POST("/game/cycles/:id/settle", h.SettleGameCycle)
	}

	return router
}
