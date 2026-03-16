package usecases

import (
	"context"
	"errors"
	"sort"
	"time"

	"github.com/google/uuid"

	"crossxhub_project/services/games-api/internal/application/ports"
	"crossxhub_project/services/games-api/internal/domain/entities"
)

type WeeklyGameUseCase struct {
	cycles ports.GameCycleRepository
	scores ports.ScoreRepository
}

func NewWeeklyGameUseCase(cycles ports.GameCycleRepository, scores ports.ScoreRepository) *WeeklyGameUseCase {
	return &WeeklyGameUseCase{cycles: cycles, scores: scores}
}

func (u *WeeklyGameUseCase) CreateCycle(
	ctx context.Context,
	weekKey string,
	bettingOpenAt, bettingCloseAt time.Time,
	featuredPilotIDs []int64,
) (entities.GameCycle, error) {
	if weekKey == "" {
		return entities.GameCycle{}, errors.New("weekKey is required")
	}
	if !bettingCloseAt.After(bettingOpenAt) {
		return entities.GameCycle{}, errors.New("bettingCloseAt must be after bettingOpenAt")
	}
	if len(featuredPilotIDs) != 5 {
		return entities.GameCycle{}, errors.New("exactly 5 featured pilots are required")
	}

	cycle := entities.NewGameCycle(weekKey, bettingOpenAt, bettingCloseAt)
	return u.cycles.CreateCycle(ctx, cycle, featuredPilotIDs)
}

func (u *WeeklyGameUseCase) GetActiveCycle(ctx context.Context, now time.Time) (entities.GameCycleWithPilots, error) {
	return u.cycles.GetActiveCycle(ctx, now)
}

func (u *WeeklyGameUseCase) GetUserPicks(ctx context.Context, cycleID uuid.UUID, userID uuid.UUID) (entities.UserCyclePicks, error) {
	return u.cycles.GetUserPicks(ctx, cycleID, userID)
}

func (u *WeeklyGameUseCase) SubmitPicks(ctx context.Context, picks entities.UserCyclePicks) error {
	if picks.UserID == uuid.Nil || picks.CycleID == uuid.Nil {
		return errors.New("cycleId and userId are required")
	}
	if len(picks.Game1) != 5 {
		return errors.New("game1 requires 5 predictions")
	}
	if len(picks.Game2) != 2 {
		return errors.New("game2 requires 2 categories")
	}
	if picks.Game3.PilotID == 0 || picks.Game3.PredictedPosition <= 0 {
		return errors.New("game3 prediction is invalid")
	}

	for _, prediction := range picks.Game1 {
		if prediction.PilotID == 0 || prediction.PredictedPosition <= 0 {
			return errors.New("game1 prediction contains invalid pilot or position")
		}
	}

	for _, categoryPrediction := range picks.Game2 {
		if categoryPrediction.Category == "" {
			return errors.New("game2 category is required")
		}
		if len(categoryPrediction.PositionToPilotID) != 5 {
			return errors.New("game2 each category must contain top5 predictions")
		}
		for position, pilotID := range categoryPrediction.PositionToPilotID {
			if position < 1 || position > 5 || pilotID == 0 {
				return errors.New("game2 contains invalid position or pilot")
			}
		}
	}

	return u.cycles.SaveUserPicks(ctx, picks)
}

func (u *WeeklyGameUseCase) LockCycle(ctx context.Context, cycleID uuid.UUID) error {
	if cycleID == uuid.Nil {
		return errors.New("cycleId is required")
	}
	return u.cycles.LockCycle(ctx, cycleID)
}

func (u *WeeklyGameUseCase) SettleCycle(ctx context.Context, input entities.CycleSettlementInput) error {
	if input.CycleID == uuid.Nil {
		return errors.New("cycleId is required")
	}

	userIDs, err := u.cycles.ListCycleUserIDs(ctx, input.CycleID)
	if err != nil {
		return err
	}

	for _, userID := range userIDs {
		picks, err := u.cycles.GetUserPicks(ctx, input.CycleID, userID)
		if err != nil {
			return err
		}

		game1Penalty := scoreGame1Penalty(picks.Game1, input.FeaturedPilotPosition)
		game1Score := scoreGame1Final(game1Penalty)
		game2Score := scoreGame2(picks.Game2, input.CategoryTop5)
		game3Score := scoreGame3(picks.Game3, input.PilotFinalPosition)
		total := game1Score + game2Score + game3Score

		settlement := entities.CycleUserSettlement{
			CycleID:      input.CycleID,
			UserID:       userID,
			Game1Penalty: game1Penalty,
			Game1Score:   game1Score,
			Game2Score:   game2Score,
			Game3Score:   game3Score,
			TotalScore:   total,
			CalculatedAt: time.Now().UTC(),
		}

		if err := u.cycles.UpsertCycleSettlement(ctx, settlement); err != nil {
			return err
		}

		if err := u.scores.UpsertCycleScore(ctx, input.CycleID, userID, total, "weekly_cycle_settlement"); err != nil {
			return err
		}
	}

	return u.cycles.MarkCycleSettled(ctx, input.CycleID, time.Now().UTC())
}

func scoreGame1Penalty(predictions []entities.Game1Prediction, actualPositions map[int64]int) int {
	total := 0
	for _, prediction := range predictions {
		actualPosition, ok := actualPositions[prediction.PilotID]
		if !ok || actualPosition <= 0 {
			continue
		}
		diff := actualPosition - prediction.PredictedPosition
		if diff < 0 {
			diff *= -1
		}
		total += diff
	}
	return total
}

func scoreGame1Final(penalty int) int {
	if penalty <= 5 {
		return 10
	}
	deduction := (penalty - 1) / 5
	score := 10 - deduction
	if score < 0 {
		return 0
	}
	return score
}

func scoreGame2(predictions []entities.Game2CategoryPrediction, actual []entities.CategoryTop5Result) int {
	actualMap := map[string][]int64{}
	for _, category := range actual {
		actualMap[normalizeCategory(category.Category)] = category.Top5
	}

	total := 0
	for _, categoryPrediction := range predictions {
		top5, ok := actualMap[normalizeCategory(categoryPrediction.Category)]
		if !ok {
			continue
		}

		actualPositions := map[int64]int{}
		for idx, pilotID := range top5 {
			actualPositions[pilotID] = idx + 1
		}

		keys := make([]int, 0, len(categoryPrediction.PositionToPilotID))
		for position := range categoryPrediction.PositionToPilotID {
			keys = append(keys, position)
		}
		sort.Ints(keys)

		for _, predictedPosition := range keys {
			pilotID := categoryPrediction.PositionToPilotID[predictedPosition]
			actualPosition, exists := actualPositions[pilotID]
			if !exists {
				continue
			}
			total++
			if actualPosition == predictedPosition {
				total++
			}
		}
	}

	return total
}

func scoreGame3(prediction entities.Game3Prediction, actual map[int64]int) int {
	actualPosition, ok := actual[prediction.PilotID]
	if !ok {
		return 0
	}
	if actualPosition == prediction.PredictedPosition {
		return 3
	}
	return 0
}

func normalizeCategory(value string) string {
	switch value {
	case "450SX", "450sx", "450":
		return "450SX"
	case "250SX", "250sx", "250":
		return "250SX"
	default:
		return value
	}
}
