package cli

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"strings"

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

	reader := bufio.NewReader(os.Stdin)

	fmt.Print("Enter email: ")
	email, _ := reader.ReadString('\n')

	fmt.Print("Enter password: ")
	password, _ := reader.ReadString('\n')

	hashedPassword, err := utils.HashString(strings.Trim(password, "\n"))
	if err != nil {
		fmt.Println("Error hashing password")
		return
	}

	user, err := repo.Queries.CreateUser(ctx, db.CreateUserParams{
		Email:        strings.Trim(email, "\n"),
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
