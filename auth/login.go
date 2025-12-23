package auth

import (
	"fmt"
	"strings"
	"time"

	"linkedin-automation/utils"

	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/launcher"
)

// AuthManager handles LinkedIn authentication
type AuthManager struct {
	email         string
	password      string
	browser       *rod.Browser
	page          *rod.Page
	sessionMgr    *SessionManager
	logger        *utils.Logger
	chromeProfile string
}

// NewAuthManager creates a new authentication manager
func NewAuthManager(email, password, chromeProfile string, sessionMgr *SessionManager, logger *utils.Logger) *AuthManager {
	return &AuthManager{
		email:         email,
		password:      password,
		sessionMgr:    sessionMgr,
		logger:        logger,
		chromeProfile: chromeProfile,
	}
}

// InitializeBrowser initializes the browser with optional profile persistence
func (am *AuthManager) InitializeBrowser() error {
	launcher := launcher.New().
		Headless(false). // Set to true for production, false for debugging
		NoSandbox(true)

	// Use Chrome profile if specified
	if am.chromeProfile != "" {
		launcher = launcher.UserDataDir(am.chromeProfile)
		am.logger.Info("Using Chrome profile: %s", am.chromeProfile)
	}

	browserURL, err := launcher.Launch()
	if err != nil {
		return fmt.Errorf("failed to launch browser: %w", err)
	}

	am.browser = rod.New().ControlURL(browserURL)
	if err := am.browser.Connect(); err != nil {
		return fmt.Errorf("failed to connect to browser: %w", err)
	}

	am.page = am.browser.MustPage()

	am.logger.Info("Browser initialized successfully")
	return nil
}

// IsLoggedIn checks if the user is already logged in to LinkedIn
func (am *AuthManager) IsLoggedIn() (bool, error) {
	if am.page == nil {
		return false, fmt.Errorf("browser page not initialized")
	}

	am.logger.Info("Checking login status...")
	if err := am.page.Navigate("https://www.linkedin.com/feed"); err != nil {
		return false, fmt.Errorf("failed to navigate to LinkedIn: %w", err)
	}

	utils.RandomWait(2000, 3000)

	// Check for login indicators
	// Look for feed elements that only appear when logged in
	feedSelectors := []string{
		"main[aria-label*='Feed']",
		"[data-test-id='feed-container']",
		"div.feed-container",
		"nav[aria-label*='Main']", // Main navigation bar
	}

	for _, selector := range feedSelectors {
		element, err := am.page.Timeout(3 * time.Second).Element(selector)
		if err == nil && element != nil {
			am.logger.Info("User is already logged in (found feed element)")
			return true, nil
		}
	}

	// Check for login page indicators
	loginSelectors := []string{
		"input[type='password']",
		"input[name='session_password']",
		"form[action*='checkpoint']",
		"button[aria-label*='Sign in']",
	}

	for _, selector := range loginSelectors {
		element, err := am.page.Timeout(2 * time.Second).Element(selector)
		if err == nil && element != nil {
			am.logger.Info("User is not logged in (found login form)")
			return false, nil
		}
	}

	// If URL contains login or auth, user is not logged in
	currentURL := am.page.MustInfo().URL
	if strings.Contains(currentURL, "/login") || strings.Contains(currentURL, "/checkpoint") {
		am.logger.Info("User is not logged in (on login page)")
		return false, nil
	}

	// Default to logged in if we're on LinkedIn and not on login page
	am.logger.Info("Assuming user is logged in (on LinkedIn but not login page)")
	return true, nil
}

// Login performs the login process
func (am *AuthManager) Login() error {
	am.logger.Info("Starting login process...")

	if err := am.page.Navigate("https://www.linkedin.com/login"); err != nil {
		return fmt.Errorf("failed to navigate to login page: %w", err)
	}

	utils.RandomWait(2000, 3000)

	// Wait for login form to appear
	emailInput, err := am.page.Timeout(10 * time.Second).Element("input[name='session_key']")
	if err != nil {
		return fmt.Errorf("failed to find email input: %w", err)
	}

	// Type email
	if err := utils.HoverBeforeClick(emailInput); err != nil {
		return fmt.Errorf("failed to hover email input: %w", err)
	}

	emailInput.MustClick()

	utils.RandomWait(300, 600)
	if err := emailInput.SelectAllText(); err != nil {
		// If select all fails, just clear and type
		emailInput.MustInput("")
	}
	utils.RandomWait(200, 400)

	if err := utils.HumanType(emailInput, am.email); err != nil {
		return fmt.Errorf("failed to type email: %w", err)
	}

	utils.RandomWait(500, 1000)

	// Find and fill password
	passwordInput, err := am.page.Timeout(5 * time.Second).Element("input[name='session_password']")
	if err != nil {
		return fmt.Errorf("failed to find password input: %w", err)
	}

	if err := utils.HoverBeforeClick(passwordInput); err != nil {
		return fmt.Errorf("failed to hover password input: %w", err)
	}

	passwordInput.MustClick()

	utils.RandomWait(300, 600)
	if err := passwordInput.SelectAllText(); err != nil {
		passwordInput.MustInput("")
	}
	utils.RandomWait(200, 400)

	if err := utils.HumanType(passwordInput, am.password); err != nil {
		return fmt.Errorf("failed to type password: %w", err)
	}

	utils.RandomWait(800, 1500)

	// Find and click sign in button
	signInButton, err := am.page.Timeout(5 * time.Second).Element("button[type='submit']")
	if err != nil {
		// Try alternative selector
		signInButton, err = am.page.Element("button[aria-label*='Sign in']")
		if err != nil {
			return fmt.Errorf("failed to find sign in button: %w", err)
		}
	}

	if err := utils.HoverBeforeClick(signInButton); err != nil {
		return fmt.Errorf("failed to hover sign in button: %w", err)
	}

	signInButton.MustClick()

	am.logger.Info("Login form submitted, waiting for response...")
	utils.RandomWait(3000, 5000)

	// Check for security checkpoints
	if err := am.handleSecurityCheckpoints(); err != nil {
		return fmt.Errorf("security checkpoint handling failed: %w", err)
	}

	// Verify login success
	loggedIn, err := am.IsLoggedIn()
	if err != nil {
		return fmt.Errorf("failed to verify login status: %w", err)
	}

	if !loggedIn {
		return fmt.Errorf("login failed - still not logged in")
	}

	am.logger.Info("Login successful!")

	// Save cookies after successful login
	if err := am.sessionMgr.SaveCookies(am.page); err != nil {
		am.logger.Warn("Failed to save cookies: %v", err)
	}

	return nil
}

// handleSecurityCheckpoints handles captcha, 2FA, and other security challenges
func (am *AuthManager) handleSecurityCheckpoints() error {
	am.logger.Info("Checking for security checkpoints...")

	// Wait a bit for any security challenges to appear
	utils.RandomWait(2000, 3000)

	currentURL := am.page.MustInfo().URL

	// Check for captcha
	captchaSelectors := []string{
		"[data-test-id='captcha']",
		"iframe[src*='captcha']",
		"div[id*='captcha']",
		"#captcha",
	}

	for _, selector := range captchaSelectors {
		element, err := am.page.Timeout(2 * time.Second).Element(selector)
		if err == nil && element != nil {
			am.logger.Warn("CAPTCHA detected! Manual intervention required.")
			am.logger.Warn("Please solve the CAPTCHA manually. Waiting 60 seconds...")
			time.Sleep(60 * time.Second)
			break
		}
	}

	// Check for 2FA / "Verify it's you"
	if strings.Contains(currentURL, "/checkpoint") || strings.Contains(currentURL, "/challenge") {
		am.logger.Warn("Security checkpoint detected (2FA/Verification)")
		am.logger.Warn("Please complete the verification manually. Waiting 60 seconds...")
		time.Sleep(60 * time.Second)
	}

	// Check for "Verify it's you" text
	verifyText, err := am.page.Timeout(3 * time.Second).Element("text=Verify it's you")
	if err == nil && verifyText != nil {
		am.logger.Warn("'Verify it's you' challenge detected!")
		am.logger.Warn("Please complete the verification manually. Waiting 60 seconds...")
		time.Sleep(60 * time.Second)
	}

	return nil
}

// GetPage returns the current browser page
func (am *AuthManager) GetPage() *rod.Page {
	return am.page
}

// GetBrowser returns the browser instance
func (am *AuthManager) GetBrowser() *rod.Browser {
	return am.browser
}

// Close closes the browser
func (am *AuthManager) Close() error {
	if am.browser != nil {
		return am.browser.Close()
	}
	return nil
}
