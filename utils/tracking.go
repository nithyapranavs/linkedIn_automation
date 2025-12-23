package utils

import (
	"encoding/json"
	"fmt"
	"os"
	"sync"
	"time"
)

// TrackingData stores sent connections and messages
type TrackingData struct {
	SentConnections map[string]time.Time `json:"sent_connections"`
	SentMessages    map[string]time.Time `json:"sent_messages"`
	LastResetDate   string               `json:"last_reset_date"`
	mu              sync.RWMutex
}

// LoadTrackingData loads tracking data from file
func LoadTrackingData(filePath string) (*TrackingData, error) {
	data := &TrackingData{
		SentConnections: make(map[string]time.Time),
		SentMessages:    make(map[string]time.Time),
		LastResetDate:   time.Now().Format("2006-01-02"),
	}

	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		return data, nil
	}

	file, err := os.ReadFile(filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to read tracking file: %w", err)
	}

	if len(file) == 0 {
		return data, nil
	}

	// Parse timestamps from JSON
	var rawData struct {
		SentConnections map[string]string `json:"sent_connections"`
		SentMessages    map[string]string `json:"sent_messages"`
		LastResetDate   string            `json:"last_reset_date"`
	}

	if err := json.Unmarshal(file, &rawData); err != nil {
		return nil, fmt.Errorf("failed to parse tracking file: %w", err)
	}

	data.LastResetDate = rawData.LastResetDate
	data.SentConnections = make(map[string]time.Time)
	data.SentMessages = make(map[string]time.Time)

	// Convert string timestamps to time.Time
	for k, v := range rawData.SentConnections {
		if t, err := time.Parse(time.RFC3339, v); err == nil {
			data.SentConnections[k] = t
		}
	}

	for k, v := range rawData.SentMessages {
		if t, err := time.Parse(time.RFC3339, v); err == nil {
			data.SentMessages[k] = t
		}
	}

	// Reset daily limits if it's a new day
	today := time.Now().Format("2006-01-02")
	if data.LastResetDate != today {
		data.SentConnections = make(map[string]time.Time)
		data.SentMessages = make(map[string]time.Time)
		data.LastResetDate = today
	}

	return data, nil
}

// SaveTrackingData saves tracking data to file
func (td *TrackingData) SaveTrackingData(filePath string) error {
	td.mu.Lock()
	defer td.mu.Unlock()

	// Convert time.Time to string for JSON serialization
	rawData := struct {
		SentConnections map[string]string `json:"sent_connections"`
		SentMessages    map[string]string `json:"sent_messages"`
		LastResetDate   string            `json:"last_reset_date"`
	}{
		SentConnections: make(map[string]string),
		SentMessages:    make(map[string]string),
		LastResetDate:   td.LastResetDate,
	}

	for k, v := range td.SentConnections {
		rawData.SentConnections[k] = v.Format(time.RFC3339)
	}

	for k, v := range td.SentMessages {
		rawData.SentMessages[k] = v.Format(time.RFC3339)
	}

	data, err := json.MarshalIndent(rawData, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal tracking data: %w", err)
	}

	if err := os.WriteFile(filePath, data, 0644); err != nil {
		return fmt.Errorf("failed to write tracking file: %w", err)
	}

	return nil
}

// HasSentConnection checks if a connection request was already sent to a profile
func (td *TrackingData) HasSentConnection(profileURL string) bool {
	td.mu.RLock()
	defer td.mu.RUnlock()
	_, exists := td.SentConnections[profileURL]
	return exists
}

// RecordConnection records a sent connection request
func (td *TrackingData) RecordConnection(profileURL string) {
	td.mu.Lock()
	defer td.mu.Unlock()
	td.SentConnections[profileURL] = time.Now()
}

// HasSentMessage checks if a message was already sent to a profile
func (td *TrackingData) HasSentMessage(profileURL string) bool {
	td.mu.RLock()
	defer td.mu.RUnlock()
	_, exists := td.SentMessages[profileURL]
	return exists
}

// RecordMessage records a sent message
func (td *TrackingData) RecordMessage(profileURL string) {
	td.mu.Lock()
	defer td.mu.Unlock()
	td.SentMessages[profileURL] = time.Now()
}

// GetConnectionCount returns the number of connections sent today
func (td *TrackingData) GetConnectionCount() int {
	td.mu.RLock()
	defer td.mu.RUnlock()
	return len(td.SentConnections)
}

// GetMessageCount returns the number of messages sent today
func (td *TrackingData) GetMessageCount() int {
	td.mu.RLock()
	defer td.mu.RUnlock()
	return len(td.SentMessages)
}

