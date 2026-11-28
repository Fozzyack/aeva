package app

import (
	"database/sql"
	"fmt"
	"os"

	"github.com/Fozzyack/m/database"
	"github.com/Fozzyack/m/internal/api"
	"github.com/Fozzyack/m/internal/store"
	"github.com/rs/zerolog"
)

type Application struct {
	DB     *sql.DB
	Logger *zerolog.Logger

	UserStore             store.UserStore
	SessionStore          store.SessionStore
	BranchStore           store.BranchStore
	ElectionStore         store.ElectionStore
	ElectionPositionStore store.ElectionPositionStore
	CandidacyStore        store.CandidacyStore

	AuthHandler   *api.AuthHandler
	ServerHandler *api.ServerHandler
}

func NewApplication() (*Application, error) {

	writer := zerolog.ConsoleWriter{Out: os.Stderr}
	logger := zerolog.New(writer)

	pgDB, err := database.Open()
	if err != nil {
		return nil, fmt.Errorf("initialize database: %w", err)
	}
	if _, err := database.Migrate(pgDB); err != nil {
		_ = pgDB.Close()
		return nil, fmt.Errorf("initialize migrations: %w", err)
	}

	userStore := store.NewUserStore(pgDB)
	sessionStore := store.NewSessionStore(pgDB)
	branchStore := store.NewBranchStore(pgDB)
	electionStore := store.NewElectionStore(pgDB)
	electionPositionStore := store.NewElectionPositionStore(pgDB)
	candidacyStore := store.NewCandidacyStore(pgDB)

	serverHandler := api.NewServerHandler()
	authHandler := api.NewAuthHandler(userStore, sessionStore)

	app := &Application{
		DB:                    pgDB,
		Logger:                &logger,
		UserStore:             userStore,
		SessionStore:          sessionStore,
		BranchStore:           branchStore,
		ElectionStore:         electionStore,
		ElectionPositionStore: electionPositionStore,
		CandidacyStore:        candidacyStore,
		ServerHandler:         serverHandler,
		AuthHandler:           authHandler,
	}
	return app, nil

}
