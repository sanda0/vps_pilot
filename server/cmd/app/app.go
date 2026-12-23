package app

import (
	"context"
	"embed"
	"io/fs"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/sanda0/vps_pilot/internal/db"
	"github.com/sanda0/vps_pilot/internal/handlers"
	"github.com/sanda0/vps_pilot/internal/mcpserver"
	"github.com/sanda0/vps_pilot/internal/middleware"
	"github.com/sanda0/vps_pilot/internal/roles"
	"github.com/sanda0/vps_pilot/internal/services"
	"github.com/sanda0/vps_pilot/internal/tcpserver"
	"github.com/sanda0/vps_pilot/internal/utils"
)

//go:embed all:dist
var staticFiles embed.FS

// hasEmbeddedUI checks if the UI files are embedded
func hasEmbeddedUI() bool {
	_, err := staticFiles.ReadDir("dist")
	return err == nil
}

func Run(ctx context.Context, repo *db.Repo, addr string, enroll services.AgentEnrollment, agents services.ProjectAgents, runner services.CommandRunner, logs services.LogReader, backups services.Backupper, serviceAgents services.ServiceAgents) {

	utils.WarnTokenConfig()

	//init services
	userService := services.NewUserService(ctx, repo)
	nodeService := services.NewNodeService(ctx, repo, enroll)
	alertService := services.NewAlertService(ctx, repo)
	projectService := services.NewProjectService(repo, ctx)
	projectScanService := services.NewProjectScanService(ctx, repo, agents)
	commandRunService := services.NewCommandRunService(ctx, repo, runner)
	logService := services.NewLogService(ctx, repo, logs)
	backupService := services.NewBackupService(ctx, repo, backups)
	cronService := services.NewCronService(ctx, repo)
	serviceService := services.NewServiceService(ctx, repo, serviceAgents)

	//init handlers
	userHandler := handlers.NewAuthHandler(userService)
	usersHandler := handlers.NewUserHandler(services.NewUserManagementService(ctx, repo))
	nodeHandler := handlers.NewNodeHandler(nodeService)
	alertHandler := handlers.NewAlertHandler(alertService)
	projectHandler := handlers.NewProjectHandler(projectService)
	projectScanHandler := handlers.NewProjectScanHandler(projectScanService)
	commandRunHandler := handlers.NewCommandRunHandler(commandRunService)
	logHandler := handlers.NewLogHandler(logService)
	backupHandler := handlers.NewBackupHandler(backupService)
	cronHandler := handlers.NewCronHandler(cronService)
	serviceHandler := handlers.NewServiceHandler(serviceService)
	apiTokenService := services.NewApiTokenService(ctx, repo)
	apiTokenHandler := handlers.NewApiTokenHandler(apiTokenService)
	mcpAuditService := services.NewMcpAuditService(ctx, repo)
	mcpCallHandler := handlers.NewMcpCallHandler(mcpAuditService)
	notificationHandler := handlers.NewNotificationHandler(services.NewNotificationService(ctx, repo, tcpserver.Notifier{}))

	server := gin.Default()

	// CORS configuration - allow frontend origin in development
	server.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:5173", "http://127.0.0.1:5173"}, // Vite dev server; the embedded UI is same-origin
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	//routes
	api := server.Group("/api/v1")
	// api.

	//auth routes
	auth := api.Group("/auth")
	{
		auth.POST("/login", userHandler.Login)
		auth.POST("/logout", userHandler.Logout)
	}

	//dashboard routes
	dashboard := api.Group("/")
	dashboard.Use(middleware.JwtAuthMiddleware(repo.Queries))
	// Signed-in users can read everything; changes need a role (see roles).
	operator := middleware.RequireRole(roles.Operator)
	admin := middleware.RequireRole(roles.Admin)
	{
		dashboard.GET("/profile", userHandler.Profile)

		nodes := dashboard.Group("/nodes")
		{
			nodes.GET("", nodeHandler.GetNodes)
			nodes.PUT("/change-name", admin, nodeHandler.UpdateName)
			nodes.GET("/:id", nodeHandler.GetNode)
			nodes.GET("/ws/system-stat", nodeHandler.SystemStatWSHandler)
			nodes.GET("/:id/projects", projectHandler.ListProjectsByNode)
			nodes.POST("/join-tokens", admin, nodeHandler.CreateJoinToken)
			nodes.DELETE("/:id/key", admin, nodeHandler.RevokeNodeKey)
			nodes.GET("/:id/project-settings", projectScanHandler.Get)
			nodes.PUT("/:id/project-settings", admin, projectScanHandler.UpdateSettings)
			nodes.POST("/:id/rescan-projects", operator, projectScanHandler.Rescan)
			nodes.POST("/:id/project-paths", admin, projectScanHandler.AddPath)
			nodes.DELETE("/:id/project-paths/:pathId", admin, projectScanHandler.DeletePath)
			nodes.GET("/:id/services", serviceHandler.List)
			nodes.PUT("/:id/services/:name/star", operator, serviceHandler.Star)
		}
		alerts := dashboard.Group("/alerts")
		{
			alerts.GET("/:id", alertHandler.GetAlert)
			alerts.POST("", operator, alertHandler.CreateAlert)
			alerts.GET("", alertHandler.GetAlerts)
			alerts.PUT("/activate", operator, alertHandler.ActivateAlert)
			alerts.PUT("/deactivate", operator, alertHandler.DeactivateAlert)
			alerts.DELETE("/:id", operator, alertHandler.DeleteAlert)
			alerts.PUT("", operator, alertHandler.UpdateAlert)
		}
		projects := dashboard.Group("/projects")
		{
			projects.GET("", projectHandler.ListProjects)
			projects.GET("/:id", projectHandler.GetProject)
			projects.DELETE("/:id", admin, projectHandler.DeleteProject)
			projects.POST("/:id/runs", operator, commandRunHandler.Start)
			projects.GET("/:id/runs", commandRunHandler.List)
			projects.GET("/:id/logs", logHandler.List)
			projects.GET("/:id/logs/ws", logHandler.Watch)
			projects.POST("/:id/backups", operator, backupHandler.Start)
			projects.GET("/:id/backups", backupHandler.List)
			projects.GET("/:id/cron", cronHandler.Jobs)
			projects.GET("/:id/cron/runs", cronHandler.Runs)
		}
		runs := dashboard.Group("/runs")
		{
			runs.GET("/:runId", commandRunHandler.Get)
			runs.POST("/:runId/cancel", operator, commandRunHandler.Cancel)
			runs.GET("/:runId/ws", commandRunHandler.Watch)
		}
		// Each user's own API tokens, whatever their role.
		tokens := dashboard.Group("/tokens")
		{
			tokens.GET("", apiTokenHandler.List)
			tokens.POST("", apiTokenHandler.Create)
			tokens.DELETE("/:id", apiTokenHandler.Revoke)
		}
		dashboard.GET("/mcp-calls", admin, mcpCallHandler.List)
		users := dashboard.Group("/users", admin)
		{
			users.GET("", usersHandler.List)
			users.POST("", usersHandler.Create)
			users.PUT("/:id/role", usersHandler.UpdateRole)
			users.PUT("/:id/password", usersHandler.ResetPassword)
			users.DELETE("/:id", usersHandler.Delete)
		}
		notifications := dashboard.Group("/notifications", admin)
		{
			notifications.GET("", notificationHandler.List)
			notifications.POST("", notificationHandler.Create)
			notifications.PUT("/:id", notificationHandler.Update)
			notifications.DELETE("/:id", notificationHandler.Delete)
			notifications.POST("/:id/test", notificationHandler.Test)
		}
	}

	// MCP for AI assistants: signs in with API tokens, not sessions.
	mcpServer := mcpserver.New(enroll.Version, apiTokenService, mcpAuditService, mcpserver.Services{
		Nodes:    nodeService,
		Alerts:   alertService,
		Services: serviceService,
		Projects: projectService,
		Runs:     commandRunService,
		Backups:  backupService,
		Cron:     cronService,
		Logs:     logService,
		Scans:    projectScanService,
	})
	server.Any("/mcp", gin.WrapH(mcpServer.Handler()))

	// Serve embedded static files
	serveEmbeddedFiles(server)

	server.Run(addr)
}

// serveEmbeddedFiles serves the embedded frontend files
func serveEmbeddedFiles(router *gin.Engine) {
	// Try to get the dist subdirectory from embedded FS
	distFS, err := fs.Sub(staticFiles, "dist")
	if err != nil {
		log.Println("Warning: Failed to load embedded UI files. Frontend will not be available.")
		log.Println("Run 'make build-ui' to build and embed the frontend.")
		return
	}

	// Serve static files (JS, CSS, images, etc.)
	router.GET("/assets/*filepath", func(c *gin.Context) {
		filePath := strings.TrimPrefix(c.Param("filepath"), "/")
		filePath = "assets/" + filePath
		data, err := fs.ReadFile(distFS, filePath)
		if err != nil {
			c.Status(http.StatusNotFound)
			return
		}
		// Set appropriate content type
		contentType := getContentType(filePath)
		c.Data(http.StatusOK, contentType, data)
	})

	// Serve favicon and other root files
	router.GET("/favicon.ico", func(c *gin.Context) {
		data, err := fs.ReadFile(distFS, "favicon.ico")
		if err != nil {
			c.Status(http.StatusNotFound)
			return
		}
		c.Data(http.StatusOK, "image/x-icon", data)
	})

	// SPA fallback - serve index.html for all other routes (client-side routing)
	router.NoRoute(func(c *gin.Context) {
		// Don't serve index.html for API routes
		if strings.HasPrefix(c.Request.URL.Path, "/api/") {
			c.JSON(http.StatusNotFound, gin.H{"error": "API endpoint not found"})
			return
		}
		// Clients look here for metadata, such as MCP clients for OAuth
		// (which /mcp doesn't use), and would try to read the page as JSON.
		if strings.HasPrefix(c.Request.URL.Path, "/.well-known/") {
			c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
			return
		}

		// Serve index.html for all other routes (SPA)
		data, err := fs.ReadFile(distFS, "index.html")
		if err != nil {
			c.String(http.StatusInternalServerError, "Failed to load frontend")
			return
		}
		c.Data(http.StatusOK, "text/html; charset=utf-8", data)
	})

	log.Println("✓ Embedded UI loaded successfully")
}

// getContentType returns the appropriate content type based on file extension
func getContentType(filename string) string {
	if strings.HasSuffix(filename, ".js") {
		return "application/javascript"
	} else if strings.HasSuffix(filename, ".css") {
		return "text/css"
	} else if strings.HasSuffix(filename, ".json") {
		return "application/json"
	} else if strings.HasSuffix(filename, ".png") {
		return "image/png"
	} else if strings.HasSuffix(filename, ".jpg") || strings.HasSuffix(filename, ".jpeg") {
		return "image/jpeg"
	} else if strings.HasSuffix(filename, ".svg") {
		return "image/svg+xml"
	} else if strings.HasSuffix(filename, ".woff") {
		return "font/woff"
	} else if strings.HasSuffix(filename, ".woff2") {
		return "font/woff2"
	}
	return "application/octet-stream"
}
