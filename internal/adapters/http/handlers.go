package http

import (
	"database/sql"
	"errors"
	"net/http"
	"sort"
	"strconv"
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

type registerResultRequest struct {
	Championship string `json:"championship" binding:"required"`
	StageName    string `json:"stageName" binding:"required"`
	PilotID      int64  `json:"pilotId" binding:"required"`
	Position     int    `json:"position" binding:"required"`
	Points       int    `json:"points" binding:"required"`
}

type addScoreRequest struct {
	UserID string `json:"userId" binding:"required"`
	Score  int    `json:"score" binding:"required"`
}

type createGameCycleRequest struct {
	WeekKey          string  `json:"weekKey" binding:"required"`
	BettingOpenAt    string  `json:"bettingOpenAt" binding:"required"`
	BettingCloseAt   string  `json:"bettingCloseAt" binding:"required"`
	FeaturedPilotIDs []int64 `json:"featuredPilotIds" binding:"required"`
}

type game1PickRequest struct {
	PilotID  int64 `json:"pilotId" binding:"required"`
	Position int   `json:"position" binding:"required"`
}

type game2CategoryPickRequest struct {
	Category string  `json:"category" binding:"required"`
	Top5     []int64 `json:"top5" binding:"required"`
}

type submitGamePicksRequest struct {
	Game1 []game1PickRequest         `json:"game1" binding:"required"`
	Game2 []game2CategoryPickRequest `json:"game2" binding:"required"`
	Game3 game1PickRequest           `json:"game3" binding:"required"`
}

type settleCategoryResultRequest struct {
	Category string  `json:"category" binding:"required"`
	Top5     []int64 `json:"top5" binding:"required"`
}

type settleCycleRequest struct {
	FeaturedPilotPosition map[string]int                `json:"featuredPilotPosition" binding:"required"`
	CategoryTop5          []settleCategoryResultRequest `json:"categoryTop5" binding:"required"`
	PilotFinalPosition    map[string]int                `json:"pilotFinalPosition" binding:"required"`
}

type game1PickResponse struct {
	PilotID  int64 `json:"pilotId"`
	Position int   `json:"position"`
}

type game2CategoryResponse struct {
	Category string  `json:"category"`
	Top5     []int64 `json:"top5"`
}

type game3PickResponse struct {
	PilotID  int64 `json:"pilotId"`
	Position int   `json:"position"`
}

type myPicksResponse struct {
	Game1 []game1PickResponse     `json:"game1"`
	Game2 []game2CategoryResponse `json:"game2"`
	Game3 game3PickResponse       `json:"game3"`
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

	user, err := h.app.Users.UpsertBySupabaseUID(c.Request.Context(), claims.UID, displayName)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to sync user"})
		return
	}

	c.JSON(http.StatusOK, user)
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

	result, err := h.app.Results.RegisterResult(c.Request.Context(), req.Championship, req.StageName, req.PilotID, req.Position, req.Points)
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

	cycle, err := h.app.Games.CreateCycle(c.Request.Context(), req.WeekKey, openAt, closeAt, req.FeaturedPilotIDs)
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

	picks := entities.UserCyclePicks{CycleID: cycleID, UserID: userID}

	for _, item := range req.Game1 {
		picks.Game1 = append(picks.Game1, entities.Game1Prediction{PilotID: item.PilotID, PredictedPosition: item.Position})
	}

	for _, category := range req.Game2 {
		if len(category.Top5) != 5 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "game2 top5 must contain 5 pilots"})
			return
		}
		mapping := map[int]int64{}
		for idx, pilotID := range category.Top5 {
			mapping[idx+1] = pilotID
		}
		picks.Game2 = append(picks.Game2, entities.Game2CategoryPrediction{Category: category.Category, PositionToPilotID: mapping})
	}

	picks.Game3 = entities.Game3Prediction{PilotID: req.Game3.PilotID, PredictedPosition: req.Game3.Position}

	if err := h.app.Games.SubmitPicks(c.Request.Context(), picks); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.Status(http.StatusNoContent)
}

func (h *Handler) GetMyPicks(c *gin.Context) {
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

	picks, err := h.app.Games.GetUserPicks(c.Request.Context(), cycleID, userID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			c.JSON(http.StatusNotFound, gin.H{"error": "no picks found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to load picks"})
		return
	}

	game1 := make([]game1PickResponse, 0, len(picks.Game1))
	for _, p := range picks.Game1 {
		game1 = append(game1, game1PickResponse{PilotID: p.PilotID, Position: p.PredictedPosition})
	}

	game2 := make([]game2CategoryResponse, 0, len(picks.Game2))
	for _, cat := range picks.Game2 {
		keys := make([]int, 0, len(cat.PositionToPilotID))
		for pos := range cat.PositionToPilotID {
			keys = append(keys, pos)
		}
		sort.Ints(keys)
		top5 := make([]int64, 0, 5)
		for _, pos := range keys {
			top5 = append(top5, cat.PositionToPilotID[pos])
		}
		game2 = append(game2, game2CategoryResponse{Category: cat.Category, Top5: top5})
	}

	c.JSON(http.StatusOK, myPicksResponse{
		Game1: game1,
		Game2: game2,
		Game3: game3PickResponse{PilotID: picks.Game3.PilotID, Position: picks.Game3.PredictedPosition},
	})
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
		FeaturedPilotPosition: map[int64]int{},
		PilotFinalPosition:    map[int64]int{},
	}

	for rawID, position := range req.FeaturedPilotPosition {
		pilotID, err := strconv.ParseInt(rawID, 10, 64)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid featured pilot id in settlement"})
			return
		}
		input.FeaturedPilotPosition[pilotID] = position
	}

	for rawID, position := range req.PilotFinalPosition {
		pilotID, err := strconv.ParseInt(rawID, 10, 64)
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
		input.CategoryTop5 = append(input.CategoryTop5, entities.CategoryTop5Result{Category: category.Category, Top5: category.Top5})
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

	user, err := h.app.Users.UpsertBySupabaseUID(c.Request.Context(), claims.UID, displayName)
	if err != nil {
		return uuid.Nil, err
	}

	return user.ID, nil
}
