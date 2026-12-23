package cli

import (
	"context"
	"fmt"
	"os"

	"github.com/sanda0/vps_pilot/internal/db"
	"github.com/sanda0/vps_pilot/internal/roles"
	"github.com/sanda0/vps_pilot/internal/utils"
)

func RunMigrations(dbPath string) error {
	if dbPath == "" {
		dbPath = "./data"
	}

	fmt.Println("Running migrations...")
	fmt.Printf("Database path: %s\n", dbPath)

	// Initialize databases (this runs migrations automatically)
	operationalDB, timeseriesDB, err := db.InitializeDatabases(dbPath)
	if err != nil {
		return fmt.Errorf("failed to run migrations: %w", err)
	}
	defer operationalDB.Close()
	defer timeseriesDB.Close()

	fmt.Println("✓ All migrations completed successfully")
	return nil
}

func CreateSuperuser(ctx context.Context, repo *db.Repo) {

	email, password, err := askSuperuser(os.Stdin)
	if err != nil {
		fmt.Println("Error reading the email and password:", err)
		return
	}

	hashedPassword, err := utils.HashString(password)
	if err != nil {
		fmt.Println("Error hashing password")
		return
	}

	user, err := repo.Queries.CreateUser(ctx, db.CreateUserParams{
		Email:        email,
		PasswordHash: string(hashedPassword),
		Username:     "admin",
		Role:         string(roles.Admin),
	})
	if err != nil {
		fmt.Println("Error creating user")
		return
	}

	fmt.Println("User created with id: ", user.ID)

}
