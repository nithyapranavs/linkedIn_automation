package search

import (
	"fmt"
	"net/url"
	"regexp"
	"strings"
	"time"

	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/input"
	"linkedin-automation/utils"
)

// SearchManager handles LinkedIn search operations
type SearchManager struct {
	page   *rod.Page
	logger *utils.Logger
}

// NewSearchManager creates a new search manager
func NewSearchManager(page *rod.Page, logger *utils.Logger) *SearchManager {
	return &SearchManager{
		page:   page,
		logger: logger,
	}
}

// SearchPeople searches for people by job title and keywords
func (sm *SearchManager) SearchPeople(jobTitle string, keywords []string) error {
	sm.logger.Info("Starting people search: jobTitle=%s, keywords=%v", jobTitle, keywords)

	// Build search query
	query := jobTitle
	if len(keywords) > 0 {
		query += " " + strings.Join(keywords, " ")
	}

	// Directly navigate to people search results - more reliable than using search bar
	searchURL := "https://www.linkedin.com/search/results/people/?keywords=" + url.QueryEscape(query)
	sm.logger.Info("Navigating directly to people search: %s", searchURL)
	if err := sm.page.Navigate(searchURL); err != nil {
		return fmt.Errorf("failed to navigate to people search: %w", err)
	}

	// Wait for page to load
	sm.page.MustWaitLoad()
	utils.RandomWait(3000, 5000)
	
	// Verify we're on the people search page
	currentURL := sm.page.MustInfo().URL
	if !strings.Contains(currentURL, "/search/results/people/") {
		sm.logger.Warn("Not on people search page, URL: %s", currentURL)
		// Fallback: try using search bar
		return sm.searchPeopleViaSearchBar(query)
	}

	sm.logger.Info("Successfully navigated to people search results")
	return nil
}

// searchPeopleViaSearchBar is a fallback method that uses the search bar
func (sm *SearchManager) searchPeopleViaSearchBar(query string) error {
	sm.logger.Info("Using search bar fallback method...")

	// Navigate to LinkedIn home/feed first to ensure we're logged in
	sm.logger.Info("Navigating to LinkedIn home page...")
	if err := sm.page.Navigate("https://www.linkedin.com/feed"); err != nil {
		return fmt.Errorf("failed to navigate to home page: %w", err)
	}

	// Wait for page to load
	sm.page.MustWaitLoad()
	utils.RandomWait(3000, 5000)

	// Find the search input in the top search bar
	// LinkedIn's search bar is usually at the top
	searchSelectors := []string{
		"input[aria-label*='Search']",
		"input[placeholder*='Search']",
		"input.search-global-typeahead__input",
		"input[type='text'][role='combobox']",
		"input.search-global-typeahead__input[type='text']",
		"input[data-control-name='nav.typeahead_input']",
		"input.nav-search-typeahead__input",
	}

	var searchInput *rod.Element
	var err error
	var lastErr error

	sm.logger.Info("Looking for search input...")
	for i, selector := range searchSelectors {
		sm.logger.Debug("Trying selector %d: %s", i+1, selector)
		searchInput, err = sm.page.Timeout(10 * time.Second).Element(selector)
		if err == nil && searchInput != nil {
			// Verify element is visible
			visible, err := searchInput.Visible()
			if err == nil && visible {
				sm.logger.Info("Found search input with selector: %s", selector)
				break
			}
			sm.logger.Debug("Element found but not visible, trying next selector")
		}
		lastErr = err
	}

	if searchInput == nil {
		return fmt.Errorf("failed to find search input after trying all selectors: %w", lastErr)
	}

	// Scroll to element to ensure it's in view
	if err := utils.ScrollToElement(searchInput); err != nil {
		sm.logger.Warn("Failed to scroll to search input: %v", err)
	}

	sm.logger.Info("Typing search query: %s", query)

	// Click and clear search input
	// Try clicking directly first, hover might fail if element is not fully ready
	utils.RandomWait(500, 1000)
	searchInput.MustClick()

	utils.RandomWait(300, 600)
	if err := searchInput.SelectAllText(); err != nil {
		searchInput.MustInput("")
	}
	utils.RandomWait(200, 400)

	// Type search query
	if err := utils.HumanType(searchInput, query); err != nil {
		return fmt.Errorf("failed to type search query: %w", err)
	}

	utils.RandomWait(1500, 2500)

	// Wait for search suggestions dropdown to appear, then look for "People" option
	sm.logger.Info("Waiting for search suggestions...")
	utils.RandomWait(1000, 2000)

	// Try to click "People" in the dropdown, or just press Enter
	peopleSelectors := []string{
		"button[aria-label*='People']",
		"span:has-text('People')",
		"div:has-text('People')",
	}

	clickedPeople := false
	for _, selector := range peopleSelectors {
		peopleOption, err := sm.page.Timeout(2 * time.Second).Element(selector)
		if err == nil && peopleOption != nil {
			peopleOption.MustClick()
			clickedPeople = true
			sm.logger.Info("Clicked 'People' option in dropdown")
			break
		}
	}

	if !clickedPeople {
		// If no People option found, press Enter to submit search
		sm.logger.Info("No 'People' option found, pressing Enter...")
		// Use page keyboard instead of element input to avoid stale element issues
		// Focus on the search input first, then press Enter
		searchInput.MustFocus()
		utils.RandomWait(200, 400)
		sm.page.KeyActions().Press(input.Enter).MustDo()
		utils.RandomWait(2000, 3000)

		// Navigate to people filter if we're on general search results
		sm.page.MustWaitLoad()
		currentURL := sm.page.MustInfo().URL
		if !strings.Contains(currentURL, "/search/results/people/") {
			sm.logger.Info("Navigating to people search results...")
			if err := sm.page.Navigate("https://www.linkedin.com/search/results/people/?keywords=" + url.QueryEscape(query)); err != nil {
				sm.logger.Warn("Failed to navigate to people results: %v", err)
			} else {
				sm.page.MustWaitLoad()
				utils.RandomWait(2000, 3000)
			}
		}
	}

	sm.logger.Info("Search submitted, waiting for results...")
	sm.page.MustWaitLoad()
	utils.RandomWait(3000, 5000)

	return nil
}

// ClickAllFilters clicks the "All filters" button
func (sm *SearchManager) ClickAllFilters() error {
	sm.logger.Info("Clicking 'All filters' button...")

	filterSelectors := []string{
		"button[aria-label*='All filters']",
		"button[aria-label*='Show all filters']",
		"button:has-text('All filters')",
		"button.search-reusables__all-filters-pill-button",
	}

	for _, selector := range filterSelectors {
		filterButton, err := sm.page.Timeout(5 * time.Second).Element(selector)
		if err == nil && filterButton != nil {
			if err := utils.HoverBeforeClick(filterButton); err != nil {
				return fmt.Errorf("failed to hover filter button: %w", err)
			}

			filterButton.MustClick()

			sm.logger.Info("Clicked 'All filters' button")
			utils.RandomWait(1000, 2000)
			return nil
		}
	}

	return fmt.Errorf("failed to find 'All filters' button")
}

// ApplyLocationFilter applies a location filter
func (sm *SearchManager) ApplyLocationFilter(location string) error {
	sm.logger.Info("Applying location filter: %s", location)

	// Find location input in filters modal
	locationSelectors := []string{
		"input[aria-label*='Location']",
		"input[placeholder*='Location']",
		"input[id*='location']",
	}

	var locationInput *rod.Element
	var err error

	for _, selector := range locationSelectors {
		locationInput, err = sm.page.Timeout(3 * time.Second).Element(selector)
		if err == nil && locationInput != nil {
			break
		}
	}

	if locationInput == nil {
		return fmt.Errorf("failed to find location input")
	}

	// Type location
	if err := utils.HoverBeforeClick(locationInput); err != nil {
		return fmt.Errorf("failed to hover location input: %w", err)
	}

	locationInput.MustClick()

	utils.RandomWait(300, 600)
	if err := locationInput.SelectAllText(); err != nil {
		locationInput.MustInput("")
	}
	utils.RandomWait(200, 400)

	if err := utils.HumanType(locationInput, location); err != nil {
		return fmt.Errorf("failed to type location: %w", err)
	}

	utils.RandomWait(1500, 2500)

	// Select from dropdown (first result)
	locationOption, err := sm.page.Timeout(3 * time.Second).Element("li[role='option']")
	if err == nil && locationOption != nil {
		if err := utils.HoverBeforeClick(locationOption); err == nil {
			locationOption.MustClick()
			sm.logger.Info("Selected location from dropdown")
			utils.RandomWait(500, 1000)
		}
	}

	return nil
}

// ApplyCompanyFilter applies a company filter
func (sm *SearchManager) ApplyCompanyFilter(company string) error {
	sm.logger.Info("Applying company filter: %s", company)

	// Find company input in filters modal
	companySelectors := []string{
		"input[aria-label*='Company']",
		"input[placeholder*='Company']",
		"input[id*='company']",
	}

	var companyInput *rod.Element
	var err error

	for _, selector := range companySelectors {
		companyInput, err = sm.page.Timeout(3 * time.Second).Element(selector)
		if err == nil && companyInput != nil {
			break
		}
	}

	if companyInput == nil {
		return fmt.Errorf("failed to find company input")
	}

	// Type company name
	if err := utils.HoverBeforeClick(companyInput); err != nil {
		return fmt.Errorf("failed to hover company input: %w", err)
	}

	companyInput.MustClick()

	utils.RandomWait(300, 600)
	if err := companyInput.SelectAllText(); err != nil {
		companyInput.MustInput("")
	}
	utils.RandomWait(200, 400)

	if err := utils.HumanType(companyInput, company); err != nil {
		return fmt.Errorf("failed to type company: %w", err)
	}

	utils.RandomWait(1500, 2500)

	// Select from dropdown (first result)
	companyOption, err := sm.page.Timeout(3 * time.Second).Element("li[role='option']")
	if err == nil && companyOption != nil {
		if err := utils.HoverBeforeClick(companyOption); err == nil {
			companyOption.MustClick()
			sm.logger.Info("Selected company from dropdown")
			utils.RandomWait(500, 1000)
		}
	}

	return nil
}

// ApplyFilters applies filters and shows results
func (sm *SearchManager) ApplyFilters() error {
	sm.logger.Info("Applying filters and showing results...")

	// Find "Show results" or "Apply" button
	applySelectors := []string{
		"button[aria-label*='Show results']",
		"button[aria-label*='Apply']",
		"button:has-text('Show results')",
		"button:has-text('Apply')",
	}

	for _, selector := range applySelectors {
		applyButton, err := sm.page.Timeout(3 * time.Second).Element(selector)
		if err == nil && applyButton != nil {
			if err := utils.HoverBeforeClick(applyButton); err != nil {
				return fmt.Errorf("failed to hover apply button: %w", err)
			}

			applyButton.MustClick()

			sm.logger.Info("Filters applied")
			utils.RandomWait(3000, 5000)
			return nil
		}
	}

	return fmt.Errorf("failed to find apply/show results button")
}

// ExtractProfileURLs extracts profile URLs from the current search results page
func (sm *SearchManager) ExtractProfileURLs() ([]string, error) {
	sm.logger.Info("Extracting profile URLs from search results...")

	// Scroll to load more results
	utils.NaturalScroll(sm.page, 500)
	utils.RandomWait(1000, 2000)

	// Find all profile links
	// LinkedIn profile links are typically in anchor tags with href="/in/..."
	profileLinks, err := sm.page.Elements("a[href*='/in/']")
	if err != nil {
		return nil, fmt.Errorf("failed to find profile links: %w", err)
	}

	profileURLs := make([]string, 0)
	seen := make(map[string]bool)
	profileURLRegex := regexp.MustCompile(`/in/[^/?]+`)

	for _, link := range profileLinks {
		href, err := link.Attribute("href")
		if err != nil || href == nil {
			continue
		}

		// Extract profile path
		matches := profileURLRegex.FindString(*href)
		if matches == "" {
			continue
		}

		// Build full URL
		fullURL := "https://www.linkedin.com" + matches

		// Deduplicate
		if !seen[fullURL] {
			seen[fullURL] = true
			profileURLs = append(profileURLs, fullURL)
		}
	}

	sm.logger.Info("Extracted %d unique profile URLs", len(profileURLs))
	return profileURLs, nil
}

// HasNextPage checks if there's a next page of results
func (sm *SearchManager) HasNextPage() (bool, error) {
	nextSelectors := []string{
		"button[aria-label*='Next']",
		"button[aria-label*='next']",
		"button:has-text('Next')",
		"button.pagination__button--next",
	}

	for _, selector := range nextSelectors {
		nextButton, err := sm.page.Timeout(2 * time.Second).Element(selector)
		if err == nil && nextButton != nil {
			// Check if button is disabled
			disabled, err := nextButton.Attribute("disabled")
			if err == nil && disabled != nil && *disabled == "true" {
				return false, nil
			}
			return true, nil
		}
	}

	return false, nil
}

// ClickNextPage clicks the next page button
func (sm *SearchManager) ClickNextPage() error {
	sm.logger.Info("Clicking next page...")

	nextSelectors := []string{
		"button[aria-label*='Next']",
		"button[aria-label*='next']",
		"button:has-text('Next')",
		"button.pagination__button--next",
	}

	for _, selector := range nextSelectors {
		nextButton, err := sm.page.Timeout(5 * time.Second).Element(selector)
		if err == nil && nextButton != nil {
			// Check if button is disabled
			disabled, err := nextButton.Attribute("disabled")
			if err == nil && disabled != nil && *disabled == "true" {
				return fmt.Errorf("next button is disabled")
			}

			if err := utils.HoverBeforeClick(nextButton); err != nil {
				return fmt.Errorf("failed to hover next button: %w", err)
			}

			nextButton.MustClick()

			sm.logger.Info("Clicked next page")
			utils.RandomWait(3000, 5000)
			return nil
		}
	}

	return fmt.Errorf("failed to find next page button")
}

// SearchAllPages searches through all pages and collects profile URLs
func (sm *SearchManager) SearchAllPages(jobTitle string, keywords []string, location, company string, maxPages int) ([]string, error) {
	allProfiles := make([]string, 0)
	seen := make(map[string]bool)

	// Perform initial search
	if err := sm.SearchPeople(jobTitle, keywords); err != nil {
		return nil, fmt.Errorf("failed to perform search: %w", err)
	}

	// Apply filters if specified
	if location != "" || company != "" {
		if err := sm.ClickAllFilters(); err != nil {
			return nil, fmt.Errorf("failed to click all filters: %w", err)
		}

		if location != "" {
			if err := sm.ApplyLocationFilter(location); err != nil {
				sm.logger.Warn("Failed to apply location filter: %v", err)
			}
		}

		if company != "" {
			if err := sm.ApplyCompanyFilter(company); err != nil {
				sm.logger.Warn("Failed to apply company filter: %v", err)
			}
		}

		if err := sm.ApplyFilters(); err != nil {
			return nil, fmt.Errorf("failed to apply filters: %w", err)
		}
	}

	// Extract profiles from all pages
	pageCount := 0
	for pageCount < maxPages {
		pageCount++
		sm.logger.Info("Extracting profiles from page %d", pageCount)

		profiles, err := sm.ExtractProfileURLs()
		if err != nil {
			sm.logger.Warn("Failed to extract profiles from page %d: %v", pageCount, err)
			break
		}

		// Deduplicate
		for _, profile := range profiles {
			if !seen[profile] {
				seen[profile] = true
				allProfiles = append(allProfiles, profile)
			}
		}

		// Check for next page
		hasNext, err := sm.HasNextPage()
		if err != nil || !hasNext {
			sm.logger.Info("No more pages available")
			break
		}

		// Click next page
		if err := sm.ClickNextPage(); err != nil {
			sm.logger.Warn("Failed to click next page: %v", err)
			break
		}
	}

	sm.logger.Info("Total unique profiles collected: %d", len(allProfiles))
	return allProfiles, nil
}

// BuildSearchURL builds a LinkedIn search URL (helper function)
func BuildSearchURL(jobTitle string, keywords []string) string {
	query := jobTitle
	if len(keywords) > 0 {
		query += " " + strings.Join(keywords, " ")
	}

	params := url.Values{}
	params.Set("keywords", query)

	return "https://www.linkedin.com/search/results/people/?" + params.Encode()
}

