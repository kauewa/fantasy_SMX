package http

import (
	"database/sql"
	"errors"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"crossxhub_project/services/games-api/internal/application/usecases"
	"crossxhub_project/services/games-api/internal/domain/entities"
)

type Handler struct {
	app usecases.App
}

func NewHandler(app usecases.App) *Handler {
	return &Handler{app: app}
}

type createPilotRequest struct {
	Name   string `json:"name" binding:"required"`
	Number int    `json:"number" binding:"required"`
	Team   string `json:"team" binding:"required"`
}

type registerResultRequest struct {
	Championship string `json:"championship" binding:"required"`
	StageName    string `json:"stageName" binding:"required"`
	PilotID      string `json:"pilotId" binding:"required"`
	Position     int    `json:"position" binding:"required"`
	Points       int    `json:"points" binding:"required"`
}

type addScoreRequest struct {
	UserID string `json:"userId" binding:"required"`
	Score  int    `json:"score" binding:"required"`
}

type createGameCycleRequest struct {
	WeekKey          string   `json:"weekKey" binding:"required"`
	BettingOpenAt    string   `json:"bettingOpenAt" binding:"required"`
	BettingCloseAt   string   `json:"bettingCloseAt" binding:"required"`
	FeaturedPilotIDs []string `json:"featuredPilotIds" binding:"required"`
}

type game1PickRequest struct {
	PilotID  string `json:"pilotId" binding:"required"`
	Position int    `json:"position" binding:"required"`
}

type game2CategoryPickRequest struct {
	Category string   `json:"category" binding:"required"`
	Top5     []string `json:"top5" binding:"required"`
}

type submitGamePicksRequest struct {
	Game1 []game1PickRequest         `json:"game1" binding:"required"`
	Game2 []game2CategoryPickRequest `json:"game2" binding:"required"`
	Game3 game1PickRequest           `json:"game3" binding:"required"`
}

type settleCategoryResultRequest struct {
	Category string   `json:"category" binding:"required"`
	Top5     []string `json:"top5" binding:"required"`
}

type settleCycleRequest struct {
	FeaturedPilotPosition map[string]int                `json:"featuredPilotPosition" binding:"required"`
	CategoryTop5          []settleCategoryResultRequest `json:"categoryTop5" binding:"required"`
	PilotFinalPosition    map[string]int                `json:"pilotFinalPosition" binding:"required"`
}

func (h *Handler) Health(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}

func (h *Handler) Me(c *gin.Context) {
	claims, ok := getClaims(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "auth claims not found"})
		return
	}

	displayName := claims.DisplayName
	if displayName == "" {
		displayName = claims.Email
	}

	user, err := h.app.Users.UpsertByFirebaseUID(c.Request.Context(), claims.UID, displayName)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to sync user"})
		return
	}

	c.JSON(http.StatusOK, user)
}

func (h *Handler) CreatePilot(c *gin.Context) {
	var req createPilotRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	pilot, err := h.app.Pilots.Create(c.Request.Context(), req.Name, req.Number, req.Team)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create pilot"})
		return
	}

	c.JSON(http.StatusCreated, pilot)
}

func (h *Handler) ListPilots(c *gin.Context) {
	pilots, err := h.app.Pilots.List(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to list pilots"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"items": pilots})
}

func (h *Handler) RegisterResult(c *gin.Context) {
	var req registerResultRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	pilotID, err := uuid.Parse(req.PilotID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid pilotId"})
		return
	}

	result, err := h.app.Results.RegisterResult(c.Request.Context(), req.Championship, req.StageName, pilotID, req.Position, req.Points)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, result)
}

func (h *Handler) AddScore(c *gin.Context) {
	var req addScoreRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userID, err := uuid.Parse(req.UserID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid userId"})
		return
	}

	if err := h.app.Results.AddUserScore(c.Request.Context(), userID, req.Score); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.Status(http.StatusNoContent)
}

func (h *Handler) GetLeaderboard(c *gin.Context) {
	entries, err := h.app.Leaderboard.List(c.Request.Context())
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			c.JSON(http.StatusOK, gin.H{"items": []any{}})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to load leaderboard"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"items": entries})
}

func (h *Handler) GetActiveGameCycle(c *gin.Context) {
	cycle, err := h.app.Games.GetActiveCycle(c.Request.Context(), time.Now().UTC())
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			c.JSON(http.StatusNotFound, gin.H{"error": "active cycle not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to load active cycle"})
		return
	}

	c.JSON(http.StatusOK, cycle)
}

func (h *Handler) CreateGameCycle(c *gin.Context) {
	var req createGameCycleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	openAt, err := time.Parse(time.RFC3339, req.BettingOpenAt)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid bettingOpenAt"})
		return
	}
	closeAt, err := time.Parse(time.RFC3339, req.BettingCloseAt)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid bettingCloseAt"})
		return
	}

	featuredPilotIDs := make([]uuid.UUID, 0, len(req.FeaturedPilotIDs))
	for _, rawID := range req.FeaturedPilotIDs {
		pilotID, err := uuid.Parse(rawID)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid featured pilot id"})
			return
		}
		featuredPilotIDs = append(featuredPilotIDs, pilotID)
	}

	cycle, err := h.app.Games.CreateCycle(c.Request.Context(), req.WeekKey, openAt, closeAt, featuredPilotIDs)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, cycle)
}

func (h *Handler) SubmitGameCyclePicks(c *gin.Context) {
	userID, err := h.currentUserID(c)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		return
	}

	cycleID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid cycle id"})
		return
	}

	var req submitGamePicksRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	picks := entities.UserCyclePicks{
		CycleID: cycleID,
		UserID:  userID,
	}

	for _, item := range req.Game1 {
		pilotID, err := uuid.Parse(item.PilotID)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid game1 pilotId"})
			return
		}
		picks.Game1 = append(picks.Game1, entities.Game1Prediction{PilotID: pilotID, PredictedPosition: item.Position})
	}

	for _, category := range req.Game2 {
		if len(category.Top5) != 5 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "game2 top5 must contain 5 pilots"})
			return
		}
		mapping := map[int]uuid.UUID{}
		for idx, rawPilotID := range category.Top5 {
			pilotID, err := uuid.Parse(rawPilotID)
			if err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"error": "invalid game2 pilotId"})
				return
			}
			mapping[idx+1] = pilotID
		}
		picks.Game2 = append(picks.Game2, entities.Game2CategoryPrediction{Category: category.Category, PositionToPilotID: mapping})
	}

	game3PilotID, err := uuid.Parse(req.Game3.PilotID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid game3 pilotId"})
		return
	}
	picks.Game3 = entities.Game3Prediction{PilotID: game3PilotID, PredictedPosition: req.Game3.Position}

	if err := h.app.Games.SubmitPicks(c.Request.Context(), picks); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.Status(http.StatusNoContent)
}

func (h *Handler) LockGameCycle(c *gin.Context) {
	cycleID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid cycle id"})
		return
	}

	if err := h.app.Games.LockCycle(c.Request.Context(), cycleID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to lock cycle"})
		return
	}

	c.Status(http.StatusNoContent)
}

func (h *Handler) SettleGameCycle(c *gin.Context) {
	cycleID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid cycle id"})
		return
	}

	var req settleCycleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	input := entities.CycleSettlementInput{
		CycleID:               cycleID,
		FeaturedPilotPosition: map[uuid.UUID]int{},
		PilotFinalPosition:    map[uuid.UUID]int{},
	}

	for rawPilotID, position := range req.FeaturedPilotPosition {
		pilotID, err := uuid.Parse(rawPilotID)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid featured pilot id in settlement"})
			return
		}
		input.FeaturedPilotPosition[pilotID] = position
	}

	for rawPilotID, position := range req.PilotFinalPosition {
		pilotID, err := uuid.Parse(rawPilotID)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid pilot id in final positions"})
			return
		}
		input.PilotFinalPosition[pilotID] = position
	}

	for _, category := range req.CategoryTop5 {
		if len(category.Top5) != 5 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "category top5 must contain exactly 5 pilots"})
			return
		}
		top5 := make([]uuid.UUID, 0, 5)
		for _, rawPilotID := range category.Top5 {
			pilotID, err := uuid.Parse(rawPilotID)
			if err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"error": "invalid pilot id in category top5"})
				return
			}
			top5 = append(top5, pilotID)
		}
		input.CategoryTop5 = append(input.CategoryTop5, entities.CategoryTop5Result{Category: category.Category, Top5: top5})
	}

	if err := h.app.Games.SettleCycle(c.Request.Context(), input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.Status(http.StatusNoContent)
}

func (h *Handler) currentUserID(c *gin.Context) (uuid.UUID, error) {
	claims, ok := getClaims(c)
	if !ok {
		return uuid.Nil, errors.New("auth claims not found")
	}

	displayName := claims.DisplayName
	if displayName == "" {
		displayName = claims.Email
	}

	user, err := h.app.Users.UpsertByFirebaseUID(c.Request.Context(), claims.UID, displayName)
	if err != nil {
		return uuid.Nil, err
	}

	return user.ID, nil
}
