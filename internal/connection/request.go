package connection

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

type Connector struct {
	page   *rod.Page
	config *config.Config
	logger *logger.Logger
	db     *storage.Database
}

func NewConnector(page *rod.Page, cfg *config.Config, log *logger.Logger, db *storage.Database) *Connector {
	return &Connector{
		page:   page,
		config: cfg,
		logger: log,
		db:     db,
	}
}

func (c *Connector) SendConnectionRequests(profiles []*storage.Profile) (int, error) {
	// Check daily limit
	dailyCount, err := c.db.GetDailyConnectionCount()
	if err != nil {
		return 0, fmt.Errorf("failed to get daily count: %w", err)
	}

	if dailyCount >= c.config.RateLimits.MaxDailyConnections {
		c.logger.Warn(fmt.Sprintf("Daily connection limit reached (%d/%d)",
			dailyCount, c.config.RateLimits.MaxDailyConnections))
		return 0, nil
	}

	remaining := c.config.RateLimits.MaxDailyConnections - dailyCount
	if len(profiles) > remaining {
		profiles = profiles[:remaining]
	}

	sentCount := 0

	for i, profile := range profiles {
		c.logger.Info(fmt.Sprintf("[%d/%d] Processing: %s", i+1, len(profiles), profile.Name))

		if err := c.sendConnectionRequest(profile); err != nil {
			c.logger.Error(fmt.Sprintf("Failed to send request to %s: %v", profile.Name, err))
			continue
		}

		sentCount++

		// Log activity
		c.db.LogActivity("connection_request", fmt.Sprintf("Sent to %s (%s)", profile.Name, profile.URL))

		// Random delay before next request
		minDelay := c.config.RateLimits.ConnectionDelay.Min
		maxDelay := c.config.RateLimits.ConnectionDelay.Max
		delay := time.Duration(minDelay+randomInt(maxDelay-minDelay)) * time.Second

		c.logger.Info(fmt.Sprintf("Waiting %d seconds before next request...", int(delay.Seconds())))
		time.Sleep(delay)
	}

	return sentCount, nil
}

func (c *Connector) sendConnectionRequest(profile *storage.Profile) error {
	// Navigate to profile
	if err := c.page.Navigate(profile.URL); err != nil {
		return fmt.Errorf("failed to navigate to profile: %w", err)
	}

	c.page.MustWaitLoad()
	time.Sleep(time.Duration(2+randomInt(3)) * time.Second)

	// Find Connect button
	connectButton, err := c.findConnectButton()
	if err != nil {
		return fmt.Errorf("connect button not found: %w", err)
	}

	// Random mouse movement before clicking
	c.randomMouseMovement()

	// Click connect button
	if err := connectButton.Click(proto.InputMouseButtonLeft, 1); err != nil {
		return fmt.Errorf("failed to click connect: %w", err)
	}

	time.Sleep(time.Duration(1+randomInt(2)) * time.Second)

	// Check if "Add note" option appears
	addNoteButton, err := c.page.Timeout(3 * time.Second).Element("button[aria-label='Add a note']")
	if err == nil {
		// Click "Add note"
		addNoteButton.Click(proto.InputMouseButtonLeft, 1)
		time.Sleep(1 * time.Second)

		// Type personalized note
		note := c.generateNote(profile)
		noteTextarea, err := c.page.Element("textarea[name='message']")
		if err == nil {
			c.typeWithDelay(noteTextarea, note)
		}

		time.Sleep(1 * time.Second)
	}

	// Click final Send button
	sendButton, err := c.page.Timeout(3 * time.Second).Element("button[aria-label='Send now']")
	if err != nil {
		// Try alternative selector
		sendButton, err = c.page.Element("button[aria-label='Send invitation']")
	}

	if err != nil {
		return fmt.Errorf("send button not found: %w", err)
	}

	if err := sendButton.Click(proto.InputMouseButtonLeft, 1); err != nil {
		return fmt.Errorf("failed to click send: %w", err)
	}

	// Save connection to database
	connection := &storage.Connection{
		ProfileID: profile.ID,
		SentAt:    time.Now(),
		Note:      c.generateNote(profile),
		Status:    "pending",
	}

	if err := c.db.SaveConnection(connection); err != nil {
		return fmt.Errorf("failed to save connection: %w", err)
	}

	c.logger.Info(fmt.Sprintf("✓ Connection request sent to %s", profile.Name))
	return nil
}

func (c *Connector) findConnectButton() (*rod.Element, error) {
	// Try multiple selectors for Connect button
	selectors := []string{
		"button[aria-label*='Connect']",
		"button:has-text('Connect')",
		".pvs-profile-actions button:has-text('Connect')",
	}

	for _, selector := range selectors {
		element, err := c.page.Timeout(5 * time.Second).Element(selector)
		if err == nil {
			return element, nil
		}
	}

	return nil, fmt.Errorf("connect button not found with any selector")
}

func (c *Connector) generateNote(profile *storage.Profile) string {
	template := c.config.Messages.ConnectionTemplate

	// Replace template variables
	note := strings.ReplaceAll(template, "{{.Name}}", profile.Name)
	note = strings.ReplaceAll(note, "{{.Company}}", profile.Company)
	note = strings.ReplaceAll(note, "{{.Title}}", profile.Title)

	// Ensure note is within LinkedIn's 300 character limit
	if len(note) > 300 {
		note = note[:297] + "..."
	}

	return note
}

func (c *Connector) randomMouseMovement() {
	// Simulate random mouse movement (implementation in stealth package)
	time.Sleep(time.Duration(100+randomInt(300)) * time.Millisecond)
}

func (c *Connector) typeWithDelay(element *rod.Element, text string) error {
	minDelay := c.config.Stealth.TypingDelay.Min
	maxDelay := c.config.Stealth.TypingDelay.Max

	for _, char := range text {
		element.Input(string(char))
		delay := time.Duration(minDelay+randomInt(maxDelay-minDelay)) * time.Millisecond
		time.Sleep(delay)
	}

	return nil
}

func randomInt(max int) int {
	return int(time.Now().UnixNano() % int64(max))
}
