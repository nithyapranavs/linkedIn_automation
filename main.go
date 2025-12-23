package main

import (
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/go-rod/rod"

	"linkedin-automation/auth"
	"linkedin-automation/connect"
	"linkedin-automation/messaging"
	"linkedin-automation/search"
	"linkedin-automation/utils"
)

func main() {
	// Initialize random seed for human-like behavior
	utils.InitRandomSeed()

	// Initialize logger
	logger := utils.NewLogger()
	logger.Info("Starting LinkedIn Automation POC")

	// Load configuration
	config, err := utils.LoadConfig()
	if err != nil {
		logger.Error("Failed to load configuration: %v", err)
		os.Exit(1)
	}

	// Load tracking data
	tracking, err := utils.LoadTrackingData("tracking.json")
	if err != nil {
		logger.Error("Failed to load tracking data: %v", err)
		os.Exit(1)
	}

	// Setup graceful shutdown
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)

	go func() {
		<-sigChan
		logger.Info("Shutdown signal received, saving tracking data...")
		if err := tracking.SaveTrackingData("tracking.json"); err != nil {
			logger.Error("Failed to save tracking data: %v", err)
		}
		os.Exit(0)
	}()

	// Initialize session manager
	sessionMgr := auth.NewSessionManager(config.CookieFile, logger)

	// Initialize authentication manager
	authMgr := auth.NewAuthManager(
		config.LinkedInEmail,
		config.LinkedInPassword,
		config.ChromeProfilePath,
		sessionMgr,
		logger,
	)

	// Initialize browser
	if err := authMgr.InitializeBrowser(); err != nil {
		logger.Error("Failed to initialize browser: %v", err)
		os.Exit(1)
	}
	defer func() {
		if err := authMgr.Close(); err != nil {
			logger.Error("Failed to close browser: %v", err)
		}
	}()

	page := authMgr.GetPage()

	// Load cookies if available
	if err := sessionMgr.LoadCookies(page); err != nil {
		logger.Warn("Failed to load cookies: %v", err)
	}

	// Check if already logged in
	loggedIn, err := authMgr.IsLoggedIn()
	if err != nil {
		logger.Error("Failed to check login status: %v", err)
		os.Exit(1)
	}

	if !loggedIn {
		logger.Info("Not logged in, attempting login...")
		if err := authMgr.Login(); err != nil {
			logger.Error("Login failed: %v", err)
			os.Exit(1)
		}
	} else {
		logger.Info("Already logged in, skipping login")
	}

	// Save cookies after successful login check
	if err := sessionMgr.SaveCookies(page); err != nil {
		logger.Warn("Failed to save cookies: %v", err)
	}

	// Example usage - customize based on your needs
	if err := runExampleWorkflow(page, logger, tracking, config); err != nil {
		logger.Error("Workflow failed: %v", err)
		os.Exit(1)
	}

	// Save tracking data before exit
	if err := tracking.SaveTrackingData("tracking.json"); err != nil {
		logger.Error("Failed to save tracking data: %v", err)
	}

	logger.Info("LinkedIn Automation POC completed successfully")
}

// runExampleWorkflow demonstrates the automation workflow
// Customize this function based on your specific needs
func runExampleWorkflow(
	page *rod.Page,
	logger *utils.Logger,
	tracking *utils.TrackingData,
	config *utils.Config,
) error {
	logger.Info("Starting example workflow...")

	// Initialize managers
	searchMgr := search.NewSearchManager(page, logger)
	connectMgr := connect.NewConnectionManager(page, logger, tracking, config.DailyConnectionLimit)
	messageMgr := messaging.NewMessageManager(page, logger, tracking, config.DailyMessageLimit)

	// Example: Search for profiles
	jobTitle := "Software Engineer"
	keywords := []string{"Go", "backend"}
	location := "Bangalore"
	company := "" // Leave empty to search all companies

	logger.Info("Searching for profiles: jobTitle=%s, keywords=%v, location=%s", jobTitle, keywords, location)

	profileURLs, err := searchMgr.SearchAllPages(jobTitle, keywords, location, company, 3)
	if err != nil {
		return fmt.Errorf("search failed: %w", err)
	}

	logger.Info("Found %d profiles", len(profileURLs))

	// Example: Send connection requests
	if len(profileURLs) > 0 {
		// Limit to first 10 for demo
		maxConnections := 10
		if len(profileURLs) > maxConnections {
			profileURLs = profileURLs[:maxConnections]
		}

		noteTemplate := "Hi {{name}}, I noticed your experience with {{company}} and thought we might have some common interests. Would love to connect!"

		logger.Info("Sending connection requests to %d profiles", len(profileURLs))
		successCount, errors := connectMgr.SendBulkConnectionRequests(profileURLs, noteTemplate)

		logger.Info("Connection requests sent: %d successful, %d errors", successCount, len(errors))
		if len(errors) > 0 {
			logger.Warn("Some connection requests failed:")
			for _, err := range errors {
				logger.Warn("  - %v", err)
			}
		}
	}

	// Example: Detect and send follow-up messages to accepted connections
	logger.Info("Checking for newly accepted connections...")
	acceptedConnections, err := messageMgr.DetectAcceptedConnections()
	if err != nil {
		logger.Warn("Failed to detect accepted connections: %v", err)
	} else {
		logger.Info("Found %d accepted connections", len(acceptedConnections))

		if len(acceptedConnections) > 0 {
			// Limit to first 5 for demo
			maxMessages := 5
			if len(acceptedConnections) > maxMessages {
				acceptedConnections = acceptedConnections[:maxMessages]
			}

			messageTemplate := "Hi {{name}}, thanks for connecting! I noticed you're a {{jobTitle}} at {{company}}. Would love to learn more about your work!"

			logger.Info("Sending follow-up messages to %d connections", len(acceptedConnections))
			successCount, errors := messageMgr.SendFollowUpMessages(acceptedConnections, messageTemplate)

			logger.Info("Follow-up messages sent: %d successful, %d errors", successCount, len(errors))
			if len(errors) > 0 {
				logger.Warn("Some messages failed:")
				for _, err := range errors {
					logger.Warn("  - %v", err)
				}
			}
		}
	}

	return nil
}

