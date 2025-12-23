package messaging

import (
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/go-rod/rod"
	"linkedin-automation/utils"
)

// MessageManager handles LinkedIn messaging
type MessageManager struct {
	page       *rod.Page
	logger     *utils.Logger
	tracking   *utils.TrackingData
	dailyLimit int
}

// NewMessageManager creates a new message manager
func NewMessageManager(page *rod.Page, logger *utils.Logger, tracking *utils.TrackingData, dailyLimit int) *MessageManager {
	return &MessageManager{
		page:       page,
		logger:     logger,
		tracking:   tracking,
		dailyLimit: dailyLimit,
	}
}

// ProfileInfo holds extracted profile information
type ProfileInfo struct {
	Name     string
	Company  string
	JobTitle string
	URL      string
}

// ExtractProfileInfo extracts name, company, and job title from a profile page
func (mm *MessageManager) ExtractProfileInfo(profileURL string) (*ProfileInfo, error) {
	mm.logger.Info("Extracting profile info from %s", profileURL)

	if err := mm.page.Navigate(profileURL); err != nil {
		return nil, fmt.Errorf("failed to navigate to profile: %w", err)
	}

	utils.RandomWait(2000, 4000)

	info := &ProfileInfo{URL: profileURL}

	// Extract name (usually in h1 or main heading)
	nameSelectors := []string{
		"h1.text-heading-xlarge",
		"h1[class*='text-heading']",
		"h1",
		"span[class*='text-heading-xlarge']",
	}

	for _, selector := range nameSelectors {
		nameElement, err := mm.page.Timeout(3 * time.Second).Element(selector)
		if err == nil && nameElement != nil {
			name, err := nameElement.Text()
			if err == nil && name != "" {
				info.Name = strings.TrimSpace(name)
				break
			}
		}
	}

	// Extract job title
	titleSelectors := []string{
		"div[class*='text-body-medium']",
		"div.text-body-medium",
		"span[class*='text-body-medium']",
	}

	for _, selector := range titleSelectors {
		titleElements, err := mm.page.Elements(selector)
		if err == nil {
			for _, elem := range titleElements {
				text, err := elem.Text()
				if err == nil && text != "" && len(text) < 200 {
					// Usually the first non-empty text-body-medium is the job title
					info.JobTitle = strings.TrimSpace(text)
					break
				}
			}
			if info.JobTitle != "" {
				break
			}
		}
	}

	// Extract company (usually in experience section or near job title)
	companySelectors := []string{
		"span[class*='experience-item']",
		"div[class*='experience']",
		"a[href*='/company/']",
	}

	for _, selector := range companySelectors {
		companyElements, err := mm.page.Elements(selector)
		if err == nil {
			for _, elem := range companyElements {
				text, err := elem.Text()
				if err == nil && text != "" && len(text) < 100 {
					// Try to find company link
					link, err := elem.Attribute("href")
					if err == nil && link != nil && strings.Contains(*link, "/company/") {
						info.Company = strings.TrimSpace(text)
						break
					}
				}
			}
			if info.Company != "" {
				break
			}
		}
	}

	mm.logger.Info("Extracted profile info: Name=%s, Title=%s, Company=%s", info.Name, info.JobTitle, info.Company)
	return info, nil
}

// ReplaceTemplateVariables replaces template variables with actual values
func ReplaceTemplateVariables(template string, info *ProfileInfo) string {
	message := template
	message = strings.ReplaceAll(message, "{{name}}", info.Name)
	message = strings.ReplaceAll(message, "{{Name}}", info.Name)
	message = strings.ReplaceAll(message, "{{NAME}}", info.Name)
	message = strings.ReplaceAll(message, "{{company}}", info.Company)
	message = strings.ReplaceAll(message, "{{Company}}", info.Company)
	message = strings.ReplaceAll(message, "{{COMPANY}}", info.Company)
	message = strings.ReplaceAll(message, "{{jobTitle}}", info.JobTitle)
	message = strings.ReplaceAll(message, "{{JobTitle}}", info.JobTitle)
	message = strings.ReplaceAll(message, "{{JOB_TITLE}}", info.JobTitle)
	return message
}

// DetectAcceptedConnections detects newly accepted connections from the connections page
func (mm *MessageManager) DetectAcceptedConnections() ([]string, error) {
	mm.logger.Info("Detecting newly accepted connections...")

	if err := mm.page.Navigate("https://www.linkedin.com/mynetwork/invite-connect/connections/"); err != nil {
		return nil, fmt.Errorf("failed to navigate to connections page: %w", err)
	}

	utils.RandomWait(3000, 5000)

	// Scroll to load more connections
	utils.NaturalScroll(mm.page, 1000)
	utils.RandomWait(2000, 3000)

	// Find all connection profile links
	profileLinks, err := mm.page.Elements("a[href*='/in/']")
	if err != nil {
		return nil, fmt.Errorf("failed to find connection links: %w", err)
	}

	profileURLs := make([]string, 0)
	seen := make(map[string]bool)
	profileURLRegex := regexp.MustCompile(`/in/[^/?]+`)

	for _, link := range profileLinks {
		href, err := link.Attribute("href")
		if err != nil || href == nil {
			continue
		}

		matches := profileURLRegex.FindString(*href)
		if matches == "" {
			continue
		}

		fullURL := "https://www.linkedin.com" + matches

		if !seen[fullURL] {
			seen[fullURL] = true
			profileURLs = append(profileURLs, fullURL)
		}
	}

	mm.logger.Info("Found %d connections", len(profileURLs))
	return profileURLs, nil
}

// SendMessage sends a message to a LinkedIn profile
func (mm *MessageManager) SendMessage(profileURL string, message string) error {
	// Check daily limit
	if mm.tracking.GetMessageCount() >= mm.dailyLimit {
		mm.logger.Warn("Daily message limit reached (%d)", mm.dailyLimit)
		return fmt.Errorf("daily message limit reached")
	}

	// Check if already sent
	if mm.tracking.HasSentMessage(profileURL) {
		mm.logger.Info("Message already sent to %s", profileURL)
		return fmt.Errorf("message already sent")
	}

	mm.logger.Info("Sending message to %s", profileURL)

	// Navigate to profile
	if err := mm.page.Navigate(profileURL); err != nil {
		return fmt.Errorf("failed to navigate to profile: %w", err)
	}

	utils.RandomWait(2000, 4000)

	// Find and click Message button
	if err := mm.clickMessageButton(); err != nil {
		return fmt.Errorf("failed to click message button: %w", err)
	}

	utils.RandomWait(2000, 3000)

	// Type the message
	if err := mm.typeMessage(message); err != nil {
		return fmt.Errorf("failed to type message: %w", err)
	}

	utils.RandomWait(1000, 2000)

	// Send the message
	if err := mm.sendMessage(); err != nil {
		return fmt.Errorf("failed to send message: %w", err)
	}

	// Record the message
	mm.tracking.RecordMessage(profileURL)
	mm.logger.Info("Message sent successfully to %s", profileURL)

	utils.RandomWait(2000, 4000)
	return nil
}

// clickMessageButton finds and clicks the Message button
func (mm *MessageManager) clickMessageButton() error {
	mm.logger.Info("Looking for Message button...")

	messageSelectors := []string{
		"button[aria-label*='Message']",
		"button:has-text('Message')",
		"a[aria-label*='Message']",
		"a:has-text('Message')",
	}

	for _, selector := range messageSelectors {
		messageButton, err := mm.page.Timeout(5 * time.Second).Element(selector)
		if err == nil && messageButton != nil {
			if err := utils.HoverBeforeClick(messageButton); err != nil {
				return fmt.Errorf("failed to hover message button: %w", err)
			}

			messageButton.MustClick()

			mm.logger.Info("Clicked Message button")
			return nil
		}
	}

	return fmt.Errorf("failed to find Message button")
}

// typeMessage types the message into the message input
func (mm *MessageManager) typeMessage(message string) error {
	mm.logger.Info("Typing message...")

	// Find message input/textarea
	messageSelectors := []string{
		"div[contenteditable='true'][aria-label*='message']",
		"div[contenteditable='true'][aria-label*='Message']",
		"div[contenteditable='true'][role='textbox']",
		"textarea[aria-label*='message']",
		"textarea[placeholder*='message']",
	}

	var messageInput *rod.Element
	var err error

	for _, selector := range messageSelectors {
		messageInput, err = mm.page.Timeout(5 * time.Second).Element(selector)
		if err == nil && messageInput != nil {
			break
		}
	}

	if messageInput == nil {
		return fmt.Errorf("failed to find message input")
	}

	// Click and focus
	if err := utils.HoverBeforeClick(messageInput); err != nil {
		return fmt.Errorf("failed to hover message input: %w", err)
	}

	messageInput.MustClick()

	utils.RandomWait(300, 600)

	// Type the message
	if err := utils.HumanType(messageInput, message); err != nil {
		return fmt.Errorf("failed to type message: %w", err)
	}

	mm.logger.Info("Message typed successfully")
	return nil
}

// sendMessage sends the typed message
func (mm *MessageManager) sendMessage() error {
	mm.logger.Info("Sending message...")

	// Find Send button
	sendSelectors := []string{
		"button[aria-label*='Send']",
		"button:has-text('Send')",
		"button[type='submit']",
		"button[data-control-name='send']",
	}

	for _, selector := range sendSelectors {
		sendButton, err := mm.page.Timeout(5 * time.Second).Element(selector)
		if err == nil && sendButton != nil {
			// Check if button is enabled
			disabled, err := sendButton.Attribute("disabled")
			if err == nil && disabled != nil && *disabled == "true" {
				continue
			}

			if err := utils.HoverBeforeClick(sendButton); err != nil {
				return fmt.Errorf("failed to hover send button: %w", err)
			}

			sendButton.MustClick()

			mm.logger.Info("Message sent")
			return nil
		}
	}

	return fmt.Errorf("failed to find Send button")
}

// SendFollowUpMessages sends follow-up messages to newly accepted connections
func (mm *MessageManager) SendFollowUpMessages(profileURLs []string, messageTemplate string) (int, []error) {
	successCount := 0
	errors := make([]error, 0)

	for i, profileURL := range profileURLs {
		// Check daily limit
		if mm.tracking.GetMessageCount() >= mm.dailyLimit {
			mm.logger.Warn("Daily message limit reached, stopping")
			break
		}

		mm.logger.Info("Processing follow-up message %d/%d", i+1, len(profileURLs))

		// Extract profile info for template
		info, err := mm.ExtractProfileInfo(profileURL)
		if err != nil {
			mm.logger.Warn("Failed to extract profile info for %s: %v", profileURL, err)
			info = &ProfileInfo{URL: profileURL} // Use empty info if extraction fails
		}

		// Replace template variables
		message := ReplaceTemplateVariables(messageTemplate, info)

		if err := mm.SendMessage(profileURL, message); err != nil {
			mm.logger.Error("Failed to send message to %s: %v", profileURL, err)
			errors = append(errors, fmt.Errorf("%s: %w", profileURL, err))
		} else {
			successCount++
		}

		// Random delay between messages
		utils.RandomWait(8000, 15000)
	}

	return successCount, errors
}

