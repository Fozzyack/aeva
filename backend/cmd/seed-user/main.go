package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/Fozzyack/m/database"
	"github.com/Fozzyack/m/internal/config"
	"github.com/Fozzyack/m/internal/seed"
	"github.com/Fozzyack/m/internal/store"
)

const (
	defaultName     = "Test Member"
	defaultEmail    = "member@example.com"
	defaultPassword = "password123"
)

func main() {
	name := flag.String("name", defaultName, "Name of the new user")
	email := flag.String("email", defaultEmail, "Email address of the new user")
	flag.Parse()

	if err := config.LoadDotEnv(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	password := strings.TrimSpace(os.Getenv("SEED_USER_PASSWORD"))
	if password == "" {
		password = defaultPassword
	}
	if strings.TrimSpace(*name) == "" || strings.TrimSpace(*email) == "" || flag.NArg() != 0 {
		fmt.Fprintln(os.Stderr, "usage: seed-user [-name <name>] [-email <address>]  (password from SEED_USER_PASSWORD, default "+defaultPassword+")")
		os.Exit(2)
	}

	if err := run(*name, *email, password); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Printf("Log in with:\n  email:    %s\n  password: %s\n", strings.TrimSpace(*email), password)
}

func run(name, email, password string) error {
	db, err := database.Open()
	if err != nil {
		return err
	}
	defer db.Close()
	if _, err := database.Migrate(db); err != nil {
		return fmt.Errorf("seed user: migrate database: %w", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	user, err := seed.SeedUser(ctx, store.NewUserStore(db), name, email, password)
	if err != nil {
		return err
	}
	fmt.Printf("Created user ID %s\n", user.ID)
	return nil
}
