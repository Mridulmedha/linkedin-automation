package search

import (
	"fmt"
	"strings"
	"time"

	"linkedin-automation/internal/storage"
	"linkedin-automation/pkg/config"
	"linkedin-automation/pkg/logger"

	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/proto"
)

type Searcher struct {
	page   *rod.Page
	config *config.Config
	logger *logger.Logger
	db     *storage.Database
}

func NewSearcher(page *rod.Page, cfg *config.Config, log *logger.Logger, db *storage.Database) *Searcher {
	return &Searcher{
		page:   page,
		config: cfg,
		logger: log,
		db:     db,
	}
}

func (s *Searcher) SearchProfiles() ([]*storage.Profile, error) {
	s.logger.Info("Starting profile search...")

	// Build search URL
	searchURL := s.buildSearchURL()
	s.logger.Info(fmt.Sprintf("Search URL: %s", searchURL))

	// Navigate to search
	if err := s.page.Navigate(searchURL); err != nil {
		return nil, fmt.Errorf("failed to navigate to search: %w", err)
	}

	s.page.MustWaitLoad()
	time.Sleep(3 * time.Second)

	var allProfiles []*storage.Profile
	page := 1
	maxPages := s.config.Search.MaxResults / 10 // ~10 results per page

	for page <= maxPages {
		s.logger.Info(fmt.Sprintf("Scraping page %d...", page))

		// Extract profiles from current page
		profiles, err := s.extractProfilesFromPage()
		if err != nil {
			s.logger.Error(fmt.Sprintf("Error extracting profiles: %v", err))
			break
		}

		if len(profiles) == 0 {
			s.logger.Info("No more profiles found")
			break
		}

		allProfiles = append(allProfiles, profiles...)

		// Check if we've reached the limit
		if len(allProfiles) >= s.config.Search.MaxResults {
			allProfiles = allProfiles[:s.config.Search.MaxResults]
			break
		}

		// Try to go to next page
		if !s.goToNextPage() {
			break
		}

		page++

		// Random delay between pages
		time.Sleep(time.Duration(3+randomInt(5)) * time.Second)
	}

	s.logger.Info(fmt.Sprintf("Total profiles collected: %d", len(allProfiles)))
	return allProfiles, nil
}

func (s *Searcher) buildSearchURL() string {
	baseURL := "https://www.linkedin.com/search/results/people/?"

	// Build query parameters
	params := []string{}

	// Keywords (job title)
	if s.config.Search.JobTitle != "" {
		keywords := strings.ReplaceAll(s.config.Search.JobTitle, " ", "%20")
		params = append(params, fmt.Sprintf("keywords=%s", keywords))
	}

	// Location
	if s.config.Search.Location != "" {
		location := strings.ReplaceAll(s.config.Search.Location, " ", "%20")
		params = append(params, fmt.Sprintf("geoUrn=%s", location))
	}

	return baseURL + strings.Join(params, "&")
}

func (s *Searcher) extractProfilesFromPage() ([]*storage.Profile, error) {
	// Wait for search results to load
	time.Sleep(2 * time.Second)

	// Find all profile cards
	elements, err := s.page.Elements(".reusable-search__result-container")
	if err != nil {
		return nil, fmt.Errorf("failed to find profile elements: %w", err)
	}

	var profiles []*storage.Profile

	for _, element := range elements {
		profile, err := s.extractProfileFromElement(element)
		if err != nil {
			s.logger.Debug(fmt.Sprintf("Failed to extract profile: %v", err))
			continue
		}

		// Check for duplicates
		existing, _ := s.db.GetProfileByURL(profile.URL)
		if existing != nil {
			s.logger.Debug(fmt.Sprintf("Skipping duplicate profile: %s", profile.URL))
			continue
		}

		// Save to database
		profile.Status = "discovered"
		if err := s.db.SaveProfile(profile); err != nil {
			s.logger.Error(fmt.Sprintf("Failed to save profile: %v", err))
			continue
		}

		profiles = append(profiles, profile)
		s.logger.Debug(fmt.Sprintf("Found profile: %s - %s", profile.Name, profile.Title))
	}

	return profiles, nil
}

func (s *Searcher) extractProfileFromElement(element *rod.Element) (*storage.Profile, error) {
	profile := &storage.Profile{}

	// Extract profile URL
	linkElement, err := element.Element("a.app-aware-link")
	if err != nil {
		return nil, fmt.Errorf("failed to find profile link: %w", err)
	}

	href, err := linkElement.Property("href")
	if err != nil {
		return nil, fmt.Errorf("failed to get href: %w", err)
	}

	profileURL := href.String()
	// Clean URL (remove query parameters)
	if idx := strings.Index(profileURL, "?"); idx != -1 {
		profileURL = profileURL[:idx]
	}
	profile.URL = profileURL

	// Extract name
	nameElement, err := element.Element(".entity-result__title-text a span[aria-hidden='true']")
	if err == nil {
		nameText, _ := nameElement.Text()
		profile.Name = strings.TrimSpace(nameText)
	}

	// Extract title
	titleElement, err := element.Element(".entity-result__primary-subtitle")
	if err == nil {
		titleText, _ := titleElement.Text()
		profile.Title = strings.TrimSpace(titleText)
	}

	// Extract company and location
	secondaryElement, err := element.Element(".entity-result__secondary-subtitle")
	if err == nil {
		secondaryText, _ := secondaryElement.Text()
		profile.Company = strings.TrimSpace(secondaryText)
	}

	return profile, nil
}

func (s *Searcher) goToNextPage() bool {
	// Find next button
	nextButton, err := s.page.Timeout(5 * time.Second).Element("button[aria-label='Next']")
	if err != nil {
		return false
	}

	// Check if button is disabled
	disabled, err := nextButton.Property("disabled")
	if err == nil && disabled.Bool() {
		return false
	}

	// Click next button
	if err := nextButton.Click(proto.InputMouseButtonLeft, 1); err != nil {
		return false
	}

	s.page.MustWaitLoad()
	return true
}

func randomInt(max int) int {
	return int(time.Now().UnixNano() % int64(max))
}
