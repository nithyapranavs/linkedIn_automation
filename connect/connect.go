package connect

import (
	"fmt"
	"strings"
	"time"

	"github.com/go-rod/rod"
	"linkedin-automation/utils"
)

// ConnectionManager handles LinkedIn connection requests
type ConnectionManager struct {
	page         *rod.Page
	logger       *utils.Logger
	tracking     *utils.TrackingData
	dailyLimit   int
}

// NewConnectionManager creates a new connection manager
func NewConnectionManager(page *rod.Page, logger *utils.Logger, tracking *utils.TrackingData, dailyLimit int) *ConnectionManager {
	return &ConnectionManager{
		page:       page,
		logger:     logger,
		tracking:   tracking,
		dailyLimit: dailyLimit,
	}
}

// NavigateToProfile navigates to a LinkedIn profile
func (cm *ConnectionManager) NavigateToProfile(profileURL string) error {
	cm.logger.Info("Navigating to profile: %s", profileURL)

	if err := cm.page.Navigate(profileURL); err != nil {
		return fmt.Errorf("failed to navigate to profile: %w", err)
	}

	utils.RandomWait(2000, 4000)

	// Wait for profile to load
	profileSelectors := []string{
		"main[role='main']",
		"div[class*='profile']",
		"section[data-test-id='profile-section']",
	}

	for _, selector := range profileSelectors {
		_, err := cm.page.Timeout(5 * time.Second).Element(selector)
		if err == nil {
			cm.logger.Info("Profile loaded successfully")
			return nil
		}
	}

	cm.logger.Warn("Profile may not have loaded completely")
	return nil
}

// GetConnectionStatus checks the current connection status with a profile
func (cm *ConnectionManager) GetConnectionStatus() (ConnectionStatus, error) {
	// Check for "Connected" indicator
	connectedSelectors := []string{
		"span:has-text('Connected')",
		"button[aria-label*='Connected']",
		"div:has-text('Connected')",
	}

	for _, selector := range connectedSelectors {
		element, err := cm.page.Timeout(2 * time.Second).Element(selector)
		if err == nil && element != nil {
			return StatusConnected, nil
		}
	}

	// Check for "Pending" indicator
	pendingSelectors := []string{
		"span:has-text('Pending')",
		"button[aria-label*='Pending']",
		"div:has-text('Pending')",
	}

	for _, selector := range pendingSelectors {
		element, err := cm.page.Timeout(2 * time.Second).Element(selector)
		if err == nil && element != nil {
			return StatusPending, nil
		}
	}

	// Check for "Follow" button (not connectable)
	followSelectors := []string{
		"button[aria-label*='Follow']",
		"button:has-text('Follow')",
	}

	for _, selector := range followSelectors {
		element, err := cm.page.Timeout(2 * time.Second).Element(selector)
		if err == nil && element != nil {
			return StatusFollowOnly, nil
		}
	}

	return StatusNotConnected, nil
}

// ConnectionStatus represents the connection status with a profile
type ConnectionStatus int

const (
	StatusNotConnected ConnectionStatus = iota
	StatusConnected
	StatusPending
	StatusFollowOnly
)

// SendConnectionRequest sends a connection request with an optional personalized note
func (cm *ConnectionManager) SendConnectionRequest(profileURL string, note string) error {
	// Check daily limit
	if cm.tracking.GetConnectionCount() >= cm.dailyLimit {
		cm.logger.Warn("Daily connection limit reached (%d)", cm.dailyLimit)
		return fmt.Errorf("daily connection limit reached")
	}

	// Check if already sent
	if cm.tracking.HasSentConnection(profileURL) {
		cm.logger.Info("Connection request already sent to %s", profileURL)
		return fmt.Errorf("connection request already sent")
	}

	// Navigate to profile
	if err := cm.NavigateToProfile(profileURL); err != nil {
		return fmt.Errorf("failed to navigate to profile: %w", err)
	}

	// Check current status
	status, err := cm.GetConnectionStatus()
	if err != nil {
		return fmt.Errorf("failed to check connection status: %w", err)
	}

	switch status {
	case StatusConnected:
		cm.logger.Info("Already connected to %s", profileURL)
		return nil
	case StatusPending:
		cm.logger.Info("Connection request already pending for %s", profileURL)
		return nil
	case StatusFollowOnly:
		cm.logger.Warn("Profile %s is follow-only, cannot send connection request", profileURL)
		return fmt.Errorf("profile is follow-only")
	}

	// Find and click Connect button
	if err := cm.clickConnectButton(); err != nil {
		return fmt.Errorf("failed to click connect button: %w", err)
	}

	utils.RandomWait(1000, 2000)

	// Handle personalized note if provided
	if note != "" {
		if err := cm.addPersonalizedNote(note); err != nil {
			cm.logger.Warn("Failed to add personalized note: %v", err)
			// Continue anyway, note is optional
		}
	}

	// Send the request
	if err := cm.sendRequest(); err != nil {
		return fmt.Errorf("failed to send connection request: %w", err)
	}

	// Record the connection
	cm.tracking.RecordConnection(profileURL)
	cm.logger.Info("Connection request sent successfully to %s", profileURL)

	utils.RandomWait(2000, 4000)
	return nil
}

// clickConnectButton finds and clicks the Connect button, handling "More" menu if needed
func (cm *ConnectionManager) clickConnectButton() error {
	cm.logger.Info("Looking for Connect button...")

	// First, try to find Connect button directly
	connectSelectors := []string{
		"button[aria-label*='Connect']",
		"button:has-text('Connect')",
		"span:has-text('Connect')",
	}

	for _, selector := range connectSelectors {
		connectButton, err := cm.page.Timeout(3 * time.Second).Element(selector)
		if err == nil && connectButton != nil {
			if err := utils.HoverBeforeClick(connectButton); err != nil {
				return fmt.Errorf("failed to hover connect button: %w", err)
			}

			connectButton.MustClick()

			cm.logger.Info("Clicked Connect button directly")
			return nil
		}
	}

	// If Connect button not found, try "More" menu
	cm.logger.Info("Connect button not found, trying 'More' menu...")

	moreSelectors := []string{
		"button[aria-label*='More']",
		"button:has-text('More')",
		"button[aria-expanded='false'][aria-label*='More']",
	}

	for _, selector := range moreSelectors {
		moreButton, err := cm.page.Timeout(3 * time.Second).Element(selector)
		if err == nil && moreButton != nil {
			if err := utils.HoverBeforeClick(moreButton); err != nil {
				continue
			}

			moreButton.MustClick()

			cm.logger.Info("Clicked More menu")
			utils.RandomWait(500, 1000)

			// Now look for Connect in the dropdown
			connectInMenu, err := cm.page.Timeout(3 * time.Second).Element("button:has-text('Connect')")
			if err == nil && connectInMenu != nil {
				if err := utils.HoverBeforeClick(connectInMenu); err != nil {
					return fmt.Errorf("failed to hover connect in menu: %w", err)
				}

				connectInMenu.MustClick()

				cm.logger.Info("Clicked Connect from More menu")
				return nil
			}
		}
	}

	return fmt.Errorf("failed to find Connect button")
}

// addPersonalizedNote adds a personalized note to the connection request
func (cm *ConnectionManager) addPersonalizedNote(note string) error {
	cm.logger.Info("Adding personalized note...")

	// Find the note textarea
	noteSelectors := []string{
		"textarea[aria-label*='note']",
		"textarea[placeholder*='note']",
		"textarea[id*='note']",
		"textarea[name*='note']",
	}

	var noteTextarea *rod.Element
	var err error

	for _, selector := range noteSelectors {
		noteTextarea, err = cm.page.Timeout(5 * time.Second).Element(selector)
		if err == nil && noteTextarea != nil {
			break
		}
	}

	if noteTextarea == nil {
		// Try to find "Add a note" link first
		addNoteSelectors := []string{
			"button:has-text('Add a note')",
			"span:has-text('Add a note')",
			"a:has-text('Add a note')",
		}

		for _, selector := range addNoteSelectors {
			addNoteLink, err := cm.page.Timeout(2 * time.Second).Element(selector)
			if err == nil && addNoteLink != nil {
				if err := utils.HoverBeforeClick(addNoteLink); err == nil {
					addNoteLink.MustClick()
					utils.RandomWait(500, 1000)
					break
				}
			}
		}

		// Try finding textarea again
		for _, selector := range noteSelectors {
			noteTextarea, err = cm.page.Timeout(3 * time.Second).Element(selector)
			if err == nil && noteTextarea != nil {
				break
			}
		}
	}

	if noteTextarea == nil {
		return fmt.Errorf("failed to find note textarea")
	}

	// LinkedIn note character limit is typically 300 characters
	maxNoteLength := 300
	if len(note) > maxNoteLength {
		note = note[:maxNoteLength]
		cm.logger.Warn("Note truncated to %d characters", maxNoteLength)
	}

	// Type the note
	if err := utils.HoverBeforeClick(noteTextarea); err != nil {
		return fmt.Errorf("failed to hover note textarea: %w", err)
	}

	noteTextarea.MustClick()

	utils.RandomWait(300, 600)
	if err := noteTextarea.SelectAllText(); err != nil {
		noteTextarea.MustInput("")
	}
	utils.RandomWait(200, 400)

	if err := utils.HumanType(noteTextarea, note); err != nil {
		return fmt.Errorf("failed to type note: %w", err)
	}

	cm.logger.Info("Note added successfully")
	utils.RandomWait(500, 1000)
	return nil
}

// sendRequest sends the connection request
func (cm *ConnectionManager) sendRequest() error {
	cm.logger.Info("Sending connection request...")

	// Find Send button
	sendSelectors := []string{
		"button[aria-label*='Send']",
		"button:has-text('Send')",
		"button[type='submit']",
	}

	for _, selector := range sendSelectors {
		sendButton, err := cm.page.Timeout(5 * time.Second).Element(selector)
		if err == nil && sendButton != nil {
			// Check if it's the right Send button (not cancel)
			text, err := sendButton.Text()
			if err == nil && strings.Contains(strings.ToLower(text), "send") {
				if err := utils.HoverBeforeClick(sendButton); err != nil {
					return fmt.Errorf("failed to hover send button: %w", err)
				}

				sendButton.MustClick()

				cm.logger.Info("Connection request sent")
				return nil
			}
		}
	}

	return fmt.Errorf("failed to find Send button")
}

// SendBulkConnectionRequests sends connection requests to multiple profiles
func (cm *ConnectionManager) SendBulkConnectionRequests(profileURLs []string, noteTemplate string) (int, []error) {
	successCount := 0
	errors := make([]error, 0)

	for i, profileURL := range profileURLs {
		// Check daily limit before each request
		if cm.tracking.GetConnectionCount() >= cm.dailyLimit {
			cm.logger.Warn("Daily connection limit reached, stopping")
			break
		}

		cm.logger.Info("Processing connection request %d/%d", i+1, len(profileURLs))

		// Extract name from profile if needed for template
		note := noteTemplate // For now, use template as-is
		// TODO: Extract profile info and replace template variables

		if err := cm.SendConnectionRequest(profileURL, note); err != nil {
			cm.logger.Error("Failed to send connection request to %s: %v", profileURL, err)
			errors = append(errors, fmt.Errorf("%s: %w", profileURL, err))
		} else {
			successCount++
		}

		// Random delay between requests
		utils.RandomWait(5000, 10000)
	}

	return successCount, errors
}

