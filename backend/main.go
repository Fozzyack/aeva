package main

import (
	"flag"
	"fmt"
	"net/http"
	"os"
	"time"

	"github.com/Fozzyack/m/internal/app"
	"github.com/Fozzyack/m/internal/config"
	"github.com/Fozzyack/m/internal/router"
)

func main() {

	var port int
	flag.IntVar(&port, "port", 8080, "Specifies the port the server will run on")
	flag.Parse()

	if err := config.LoadDotEnv(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	app, err := app.NewApplication()
	if err != nil {
		panic(err)
	}
	defer app.DB.Close()
	app.Logger.Info().Msg("Application Initialized")

	router := router.SetupRouter(app)
	server := &http.Server{
		Addr:         fmt.Sprintf(":%d", port),
		Handler:      router,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 5 * time.Second,
		IdleTimeout:  1 * time.Minute,
	}

	app.Logger.Info().Msg("Server Initialized")
	app.Logger.Info().Msg("Server Starting")

	err = server.ListenAndServe()
	if err != nil {
		app.Logger.Error().Err(err).Msg("Server Failed to Start")
	}
}
