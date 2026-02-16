package usecases

import "crossxhub_project/services/games-api/internal/application/ports"

type Dependencies struct {
	Users      ports.UserRepository
	Pilots     ports.PilotRepository
	Results    ports.ResultRepository
	Scores     ports.ScoreRepository
	GameCycles ports.GameCycleRepository
	Verifier   ports.AuthVerifier
	ProjectID  string
}

type App struct {
	Users       *UserUseCase
	Pilots      *PilotUseCase
	Results     *ResultUseCase
	Leaderboard *LeaderboardUseCase
	Games       *WeeklyGameUseCase
	Auth        *AuthUseCase
}

func NewApp(dep Dependencies) App {
	return App{
		Users:       NewUserUseCase(dep.Users),
		Pilots:      NewPilotUseCase(dep.Pilots),
		Results:     NewResultUseCase(dep.Results, dep.Scores),
		Leaderboard: NewLeaderboardUseCase(dep.Scores),
		Games:       NewWeeklyGameUseCase(dep.GameCycles, dep.Scores),
		Auth:        NewAuthUseCase(dep.Verifier),
	}
}
