package utils

import (
	"fmt"
	"math/rand"
	"time"

	"github.com/go-rod/rod"
)

// HumanType types text character by character with random delays to simulate human typing
func HumanType(element *rod.Element, text string) error {
	for _, char := range text {
		if err := element.Input(string(char)); err != nil {
			return err
		}
		// Random delay between 50-150ms per character
		time.Sleep(time.Duration(50+rand.Intn(100)) * time.Millisecond)
	}
	return nil
}

// HumanWait waits for a random duration within the specified range
func HumanWait(minMs, maxMs int) {
	if minMs >= maxMs {
		minMs = maxMs - 1
	}
	delay := minMs + rand.Intn(maxMs-minMs)
	time.Sleep(time.Duration(delay) * time.Millisecond)
}

// RandomWait waits for a random duration between min and max milliseconds
func RandomWait(minMs, maxMs int) {
	HumanWait(minMs, maxMs)
}

// HoverBeforeClick hovers over an element before clicking it to simulate human behavior
func HoverBeforeClick(element *rod.Element) error {
	// Check if element is visible first
	visible, err := element.Visible()
	if err != nil {
		return fmt.Errorf("failed to check element visibility: %w", err)
	}
	if !visible {
		// Try scrolling to element first
		if err := element.ScrollIntoView(); err != nil {
			return fmt.Errorf("element not visible and failed to scroll: %w", err)
		}
		HumanWait(300, 600)
	}

	// Try to hover, but don't fail if hover doesn't work
	if err := element.Hover(); err != nil {
		// Hover might fail if element is not interactable, but we can still try clicking
		// Log warning but continue
		return nil
	}
	// Small random delay after hover
	HumanWait(100, 300)
	return nil
}

// NaturalScroll scrolls the page naturally with variable speed and pauses
func NaturalScroll(page *rod.Page, pixels int) error {
	// Break scrolling into smaller chunks with random pauses
	chunkSize := 200 + rand.Intn(300)
	remaining := pixels

	for remaining > 0 {
		scrollAmount := chunkSize
		if scrollAmount > remaining {
			scrollAmount = remaining
		}

		if err := page.Mouse.Scroll(0, float64(scrollAmount), 1); err != nil {
			return err
		}

		remaining -= scrollAmount
		if remaining > 0 {
			// Random pause between scroll chunks
			HumanWait(200, 500)
		}
	}

	return nil
}

// ScrollToElement scrolls to an element naturally
func ScrollToElement(element *rod.Element) error {
	if err := element.ScrollIntoView(); err != nil {
		return err
	}
	// Small random delay after scrolling
	HumanWait(300, 600)
	return nil
}

// RandomDelay adds a random delay between min and max milliseconds
func RandomDelay(minMs, maxMs int) {
	HumanWait(minMs, maxMs)
}

// InitRandomSeed initializes the random seed (call this once at startup)
func InitRandomSeed() {
	rand.Seed(time.Now().UnixNano())
}

