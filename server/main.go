package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net"
	"os"
	"path/filepath"

	"github.com/joho/godotenv"
	"github.com/sanda0/vps_pilot/cmd/app"
	"github.com/sanda0/vps_pilot/cmd/cli"
	"github.com/sanda0/vps_pilot/internal/agentauth"
	"github.com/sanda0/vps_pilot/internal/db"
	"github.com/sanda0/vps_pilot/internal/services"
	"github.com/sanda0/vps_pilot/internal/tcpserver"
	"github.com/sanda0/vps_pilot/internal/utils"
)

// Version is set at build time: go build -ldflags "-X main.Version=v0.1.0".
var Version = "dev"

func main() {

	err := godotenv.Load(".env")
	if err != nil {
		log.Println("Warning: Error loading .env file, using environment variables")
	}

	// Parse flags first
	port := flag.String("port", envOr("HUB_PORT", "8080"), "dashboard and API port")
	host := flag.String("host", os.Getenv("HUB_HOST"), "dashboard and API address; empty for all interfaces, 127.0.0.1 behind a reverse proxy")
	createSuperuser := flag.Bool("create-superuser", false, "create superuser")
	createMakefile := flag.Bool("create-makefile", false, "create makefile")
	migrate := flag.Bool("migrate", false, "run database migrations")
	agentPort := flag.String("agent-port", envOr("TCP_SERVER_PORT", "55001"), "agent channel (TLS) port")
	agentTLSCert := flag.String("agent-tls-cert", "", "agent channel TLS cert (default: self-signed in $DB_PATH/tls)")
	agentTLSKey := flag.String("agent-tls-key", "", "agent channel TLS key")
	showVersion := flag.Bool("version", false, "print the version and exit")
	flag.Parse()

	if *showVersion {
		fmt.Println("vps_pilot", Version)
		return
	}

	// Get database directory from environment or use default
	dbDir := os.Getenv("DB_PATH")
	if dbDir == "" {
		// Use current directory by default
		dbDir = "./data"
	}

	// Expand home directory if present
	if dbDir[0] == '~' {
		homeDir, err := os.UserHomeDir()
		if err != nil {
			log.Fatal("Failed to get home directory:", err)
		}
		dbDir = filepath.Join(homeDir, dbDir[1:])
	}

	// Handle migrate flag early
	if *migrate {
		if err := cli.RunMigrations(dbDir); err != nil {
			log.Fatal("Migration failed:", err)
		}
		return
	}

	// Handle makefile creation early
	if *createMakefile {
		err := cli.CreateMakeFile()
		if err != nil {
			log.Fatal("Error creating Makefile")
		}
		return
	}

	log.Printf("VPS Pilot %s\n", Version)

	// Initialize databases
	log.Printf("Initializing databases in: %s\n", dbDir)
	operationalDB, timeseriesDB, err := db.InitializeDatabases(dbDir)
	if err != nil {
		log.Fatal("Failed to initialize databases:", err)
	}
	defer operationalDB.Close()
	defer timeseriesDB.Close()

	//init ctx
	ctx := context.Background()
	repo := db.NewRepo(operationalDB, timeseriesDB)

	//start retention policy service
	go db.StartRetentionPolicyService(ctx, repo)

	if *createSuperuser {
		cli.CreateSuperuser(ctx, repo)
		return
	}

	if err := utils.InitTokenSecret(dbDir); err != nil {
		log.Fatal(err)
	}

	//init tcp server
	cert, err := agentauth.LoadOrCreateCert(filepath.Join(dbDir, "tls"), *agentTLSCert, *agentTLSKey)
	if err != nil {
		log.Fatal(err)
	}
	agents := tcpserver.NewRegistry()
	runs := tcpserver.NewRuns(ctx, repo, agents)
	logs := tcpserver.NewLogs(agents)
	backups := tcpserver.NewBackups(ctx, repo, agents)
	go tcpserver.StartTcpServer(ctx, repo, agents, runs, logs, backups, cert, *agentPort)

	app.Run(ctx, repo, net.JoinHostPort(*host, *port), services.AgentEnrollment{
		Fingerprint: cert.Fingerprint,
		AgentPort:   *agentPort,
		Version:     Version,
		Agents:      agents,
	}, agents, runs, logs, backups, agents)

}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
