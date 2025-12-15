package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"linkedin-automation/internal/auth"
	"linkedin-automation/internal/connection"
	"linkedin-automation/internal/messaging"
	"linkedin-automation/internal/search"
	"linkedin-automation/internal/storage"
	"linkedin-automation/pkg/config"
	"linkedin-automation/pkg/logger"

	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/launcher"
	"github.com/go-rod/stealth"
)

var (
	configPath = flag.String("config", "config.yaml", "Path to configuration file")
	headless   = flag.Bool("headless", false, "Run browser in headless mode")
	dryRun     = flag.Bool("dry-run", false, "Run without performing actual actions")
)

func main() {
	flag.Parse()

	// Initialize logger
	logger := logger.NewLogger()
	logger.Info("Starting LinkedIn Automation Tool")
	logger.Warn("⚠️  EDUCATIONAL PURPOSE ONLY - DO NOT USE IN PRODUCTION")

	// Load configuration
	cfg, err := config.LoadConfig(*configPath)
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	// Override headless mode if flag is set
	if *headless {
		cfg.Browser.Headless = true
	}

	// Initialize database (optional in test mode)
	var db *storage.Database
	if cfg.LinkedIn.Email != "" && cfg.LinkedIn.Password != "" {
		var err error
		db, err = storage.NewDatabase(cfg.Database.Path)
		if err != nil {
			log.Fatalf("Failed to initialize database: %v", err)
		}
		defer db.Close()
		logger.Info("Database initialized successfully")
	} else {
		logger.Info("Skipping database initialization (test mode)")
	}

	// Setup browser
	browser := setupBrowser(cfg, logger)
	defer browser.MustClose()

	logger.Info("Browser launched successfully")

	// Setup graceful shutdown
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)

	go func() {
		<-sigChan
		logger.Info("Shutdown signal received, cleaning up...")
		browser.MustClose()
		db.Close()
		os.Exit(0)
	}()

	// Create page with stealth mode
	page := stealth.MustPage(browser)
	defer page.MustClose()

	// Check if credentials are provided
	if cfg.LinkedIn.Email == "" || cfg.LinkedIn.Password == "" {
		logger.Warn("⚠️  No LinkedIn credentials provided - running in test mode")
		logger.Info("✓ Application started successfully (test mode)")
		logger.Info("To use automation features, add LINKEDIN_EMAIL and LINKEDIN_PASSWORD to .env file")
		return
	}

	// Authentication
	logger.Info("Authenticating with LinkedIn...")
	authenticator := auth.NewAuthenticator(page, cfg, logger)
	
	if err := authenticator.Login(); err != nil {
		log.Fatalf("Authentication failed: %v", err)
	}

	logger.Info("✓ Successfully authenticated")

	// Check if dry run
	if *dryRun {
		logger.Info("Dry run mode - no actions will be performed")
		logger.Info("Configuration validated successfully")
		return
	}

	// Search for profiles
	logger.Info("Searching for profiles...")
	searcher := search.NewSearcher(page, cfg, logger, db)
	
	profiles, err := searcher.SearchProfiles()
	if err != nil {
		log.Fatalf("Search failed: %v", err)
	}

	logger.Info(fmt.Sprintf("Found %d profiles", len(profiles)))

	// Send connection requests
	logger.Info("Sending connection requests...")
	connector := connection.NewConnector(page, cfg, logger, db)
	
	sentCount, err := connector.SendConnectionRequests(profiles)
	if err != nil {
		logger.Error(fmt.Sprintf("Error sending connections: %v", err))
	}

	logger.Info(fmt.Sprintf("✓ Sent %d connection requests", sentCount))

	// Send follow-up messages
	logger.Info("Checking for new connections and sending messages...")
	messenger := messaging.NewMessenger(page, cfg, logger, db)
	
	messageCount, err := messenger.SendFollowUpMessages()
	if err != nil {
		logger.Error(fmt.Sprintf("Error sending messages: %v", err))
	}

	logger.Info(fmt.Sprintf("✓ Sent %d follow-up messages", messageCount))

	logger.Info("Automation cycle completed successfully")
}

func setupBrowser(cfg *config.Config, logger *logger.Logger) *rod.Browser {
	// Try to find an installed browser
	path, _ := launcher.LookPath()
	
	// Setup launcher with options
	l := launcher.New().
		Bin(path).
		Leakless(false).
		Headless(cfg.Browser.Headless).
		Set("disable-blink-features", "AutomationControlled").
		Set("disable-web-security").
		Set("disable-features", "IsolateOrigins,site-per-process").
		UserDataDir(cfg.Browser.UserDataDir)

	// Launch browser
	url := l.MustLaunch()

	// Connect to browser
	browser := rod.New().
		ControlURL(url).
		MustConnect()

	// Set viewport
	return browser
}
