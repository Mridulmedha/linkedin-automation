package messaging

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

type Messenger struct {
	page   *rod.Page
	config *config.Config
	logger *logger.Logger
	db     *storage.Database
}

func NewMessenger(page *rod.Page, cfg *config.Config, log *logger.Logger, db *storage.Database) *Messenger {
	return &Messenger{
		page:   page,
		config: cfg,
		logger: log,
		db:     db,
	}
}

func (m *Messenger) SendFollowUpMessages() (int, error) {
	// Check daily limit
	dailyCount, err := m.db.GetDailyMessageCount()
	if err != nil {
		return 0, fmt.Errorf("failed to get daily message count: %w", err)
	}

	if dailyCount >= m.config.RateLimits.MaxDailyMessages {
		m.logger.Warn(fmt.Sprintf("Daily message limit reached (%d/%d)",
			dailyCount, m.config.RateLimits.MaxDailyMessages))
		return 0, nil
	}

	// Get accepted connections that haven't been messaged
	connections, err := m.db.GetAcceptedConnections()
	if err != nil {
		return 0, fmt.Errorf("failed to get accepted connections: %w", err)
	}

	if len(connections) == 0 {
		m.logger.Info("No new accepted connections to message")
		return 0, nil
	}

	remaining := m.config.RateLimits.MaxDailyMessages - dailyCount
	if len(connections) > remaining {
		connections = connections[:remaining]
	}

	sentCount := 0

	for i, conn := range connections {
		m.logger.Info(fmt.Sprintf("[%d/%d] Sending follow-up message...", i+1, len(connections)))

		if err := m.sendMessage(conn); err != nil {
			m.logger.Error(fmt.Sprintf("Failed to send message: %v", err))
			continue
		}

		sentCount++

		// Random delay before next message
		minDelay := m.config.RateLimits.MessageDelay.Min
		maxDelay := m.config.RateLimits.MessageDelay.Max
		delay := time.Duration(minDelay+randomInt(maxDelay-minDelay)) * time.Second

		m.logger.Info(fmt.Sprintf("Waiting %d seconds before next message...", int(delay.Seconds())))
		time.Sleep(delay)
	}

	return sentCount, nil
}

func (m *Messenger) sendMessage(conn *storage.Connection) error {
	// Navigate to messaging page
	messageURL := "https://www.linkedin.com/messaging/"
	if err := m.page.Navigate(messageURL); err != nil {
		return fmt.Errorf("failed to navigate to messages: %w", err)
	}

	m.page.MustWaitLoad()
	time.Sleep(2 * time.Second)

	// Click "New message" button
	newMessageBtn, err := m.page.Timeout(5 * time.Second).Element("button[aria-label*='New message']")
	if err != nil {
		return fmt.Errorf("new message button not found: %w", err)
	}

	newMessageBtn.Click(proto.InputMouseButtonLeft, 1)
	time.Sleep(1 * time.Second)

	// Type recipient (would need profile info - simplified for demo)
	// In real implementation, navigate to profile and click Message button

	// Generate message content
	messageContent := m.generateFollowUpMessage(conn)

	// Find message input and type
	messageInput, err := m.page.Timeout(5 * time.Second).Element("div[role='textbox']")
	if err != nil {
		return fmt.Errorf("message input not found: %w", err)
	}

	m.typeWithDelay(messageInput, messageContent)
	time.Sleep(1 * time.Second)

	// Click send button
	sendButton, err := m.page.Element("button[type='submit']")
	if err != nil {
		return fmt.Errorf("send button not found: %w", err)
	}

	if err := sendButton.Click(proto.InputMouseButtonLeft, 1); err != nil {
		return fmt.Errorf("failed to send message: %w", err)
	}

	// Save message to database
	message := &storage.Message{
		ConnectionID: conn.ID,
		Content:      messageContent,
		SentAt:       time.Now(),
		Status:       "sent",
	}

	if err := m.db.SaveMessage(message); err != nil {
		return fmt.Errorf("failed to save message: %w", err)
	}

	m.logger.Info("✓ Follow-up message sent")

	// Log activity
	m.db.LogActivity("message_sent", fmt.Sprintf("Connection ID: %d", conn.ID))

	return nil
}

func (m *Messenger) generateFollowUpMessage(conn *storage.Connection) string {
	template := m.config.Messages.FollowUpTemplate

	// In real implementation, fetch profile details and replace variables
	message := strings.ReplaceAll(template, "{{.Field}}", "software development")

	return message
}

func (m *Messenger) typeWithDelay(element *rod.Element, text string) error {
	minDelay := m.config.Stealth.TypingDelay.Min
	maxDelay := m.config.Stealth.TypingDelay.Max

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
