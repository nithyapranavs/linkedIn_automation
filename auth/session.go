package auth

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/proto"
	"linkedin-automation/utils"
)

// SessionManager handles browser session persistence
type SessionManager struct {
	cookieFile string
	logger     *utils.Logger
}

// NewSessionManager creates a new session manager
func NewSessionManager(cookieFile string, logger *utils.Logger) *SessionManager {
	return &SessionManager{
		cookieFile: cookieFile,
		logger:     logger,
	}
}

// SaveCookies saves browser cookies to file
func (sm *SessionManager) SaveCookies(page *rod.Page) error {
	cookies, err := page.Cookies([]string{})
	if err != nil {
		return fmt.Errorf("failed to get cookies: %w", err)
	}

	// Convert cookies to JSON-serializable format
	cookieData := make([]map[string]interface{}, 0, len(cookies))
	for _, cookie := range cookies {
		cookieData = append(cookieData, map[string]interface{}{
			"name":     cookie.Name,
			"value":    cookie.Value,
			"domain":   cookie.Domain,
			"path":     cookie.Path,
			"expires":  cookie.Expires,
			"httpOnly": cookie.HTTPOnly,
			"secure":   cookie.Secure,
			"sameSite": cookie.SameSite,
		})
	}

	data, err := json.MarshalIndent(cookieData, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal cookies: %w", err)
	}

	// Ensure directory exists
	if err := os.MkdirAll(filepath.Dir(sm.cookieFile), 0755); err != nil {
		return fmt.Errorf("failed to create directory: %w", err)
	}

	if err := os.WriteFile(sm.cookieFile, data, 0644); err != nil {
		return fmt.Errorf("failed to write cookie file: %w", err)
	}

	sm.logger.Info("Cookies saved to %s", sm.cookieFile)
	return nil
}

// LoadCookies loads cookies from file and sets them in the browser
func (sm *SessionManager) LoadCookies(page *rod.Page) error {
	if _, err := os.Stat(sm.cookieFile); os.IsNotExist(err) {
		sm.logger.Info("No cookie file found, starting fresh session")
		return nil
	}

	data, err := os.ReadFile(sm.cookieFile)
	if err != nil {
		return fmt.Errorf("failed to read cookie file: %w", err)
	}

	if len(data) == 0 {
		return nil
	}

	var cookieData []map[string]interface{}
	if err := json.Unmarshal(data, &cookieData); err != nil {
		return fmt.Errorf("failed to parse cookie file: %w", err)
	}

	cookies := make([]*proto.NetworkCookieParam, 0, len(cookieData))
	for _, c := range cookieData {
		cookie := &proto.NetworkCookieParam{
			Name:     c["name"].(string),
			Value:    c["value"].(string),
			Domain:   c["domain"].(string),
			Path:     c["path"].(string),
			HTTPOnly: c["httpOnly"].(bool),
			Secure:   c["secure"].(bool),
		}

		if expires, ok := c["expires"].(float64); ok && expires > 0 {
			cookie.Expires = proto.TimeSinceEpoch(expires)
		}

		if sameSite, ok := c["sameSite"].(string); ok {
			cookie.SameSite = proto.NetworkCookieSameSite(sameSite)
		}

		cookies = append(cookies, cookie)
	}

	if err := page.SetCookies(cookies); err != nil {
		return fmt.Errorf("failed to set cookies: %w", err)
	}

	sm.logger.Info("Loaded %d cookies from %s", len(cookies), sm.cookieFile)
	return nil
}

