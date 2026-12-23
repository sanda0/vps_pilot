package cli

import (
	"context"
	"fmt"
	"os"

	"github.com/sanda0/vps_pilot/internal/db"
	"github.com/sanda0/vps_pilot/internal/dto"
	"github.com/sanda0/vps_pilot/internal/roles"
	"github.com/sanda0/vps_pilot/internal/services"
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

// CreateSuperuser asks for an email and a password and adds an admin, with the
// same checks as adding a user in the dashboard.
func CreateSuperuser(ctx context.Context, repo *db.Repo) error {
	email, password, err := askSuperuser(os.Stdin)
	if err != nil {
		return fmt.Errorf("read the email and password: %w", err)
	}
	user, err := services.NewUserManagementService(ctx, repo).Create(dto.CreateUserRequest{
		Username: "admin", Email: email, Password: password, Role: string(roles.Admin),
	})
	if err != nil {
		return err
	}
	// install-hub.sh looks for this line.
	fmt.Println("User created with id: ", user.ID)
	return nil
}
