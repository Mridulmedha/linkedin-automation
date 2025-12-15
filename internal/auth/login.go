package auth

import (
	"fmt"
	"time"

	"linkedin-automation/pkg/config"
	"linkedin-automation/pkg/logger"

	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/proto"
)

type Authenticator struct {
	page   *rod.Page
	config *config.Config
	logger *logger.Logger
}

func NewAuthenticator(page *rod.Page, cfg *config.Config, log *logger.Logger) *Authenticator {
	return &Authenticator{
		page:   page,
		config: cfg,
		logger: log,
	}
}

func (a *Authenticator) Login() error {
	a.logger.Info("Navigating to LinkedIn login page...")

	// Navigate to LinkedIn
	err := a.page.Navigate("https://www.linkedin.com/login")
	if err != nil {
		return fmt.Errorf("failed to navigate to login page: %w", err)
	}

	// Wait for page to load
	a.page.MustWaitLoad()
	time.Sleep(2 * time.Second)

	// Check if already logged in
	if a.isLoggedIn() {
		a.logger.Info("Already logged in (session restored)")
		return nil
	}

	// Find and fill email field
	a.logger.Info("Entering credentials...")
	
	emailInput, err := a.page.Element("#username")
	if err != nil {
		return fmt.Errorf("failed to find email input: %w", err)
	}

	// Type email with human-like delays
	if err := a.typeHumanLike(emailInput, a.config.LinkedIn.Email); err != nil {
		return fmt.Errorf("failed to type email: %w", err)
	}

	// Find and fill password field
	passwordInput, err := a.page.Element("#password")
	if err != nil {
		return fmt.Errorf("failed to find password input: %w", err)
	}

	// Type password with human-like delays
	if err := a.typeHumanLike(passwordInput, a.config.LinkedIn.Password); err != nil {
		return fmt.Errorf("failed to type password: %w", err)
	}

	// Random delay before clicking
	time.Sleep(time.Duration(500+randomInt(1000)) * time.Millisecond)

	// Click login button
	loginButton, err := a.page.Element("button[type='submit']")
	if err != nil {
		return fmt.Errorf("failed to find login button: %w", err)
	}

	if err := loginButton.Click(proto.InputMouseButtonLeft, 1); err != nil {
		return fmt.Errorf("failed to click login button: %w", err)
	}

	// Wait for navigation
	a.logger.Info("Waiting for authentication...")
	time.Sleep(5 * time.Second)

	// Check for security checkpoint
	if a.hasSecurityCheckpoint() {
		a.logger.Warn("⚠️  Security checkpoint detected (2FA/Captcha)")
		a.logger.Warn("Please complete the security challenge manually")
		
		// Wait for user to complete challenge
		a.waitForSecurityCheckpoint()
	}

	// Verify login success
	if !a.isLoggedIn() {
		return fmt.Errorf("login failed - credentials may be incorrect")
	}

	a.logger.Info("Login successful")
	return nil
}

func (a *Authenticator) isLoggedIn() bool {
	// Check if we're on the feed page or if nav bar exists
	_, err := a.page.Timeout(3 * time.Second).Element("nav.global-nav")
	return err == nil
}

func (a *Authenticator) hasSecurityCheckpoint() bool {
	// Check for common security checkpoint elements
	selectors := []string{
		"#email-pin-challenge",
		"div[data-test-id='captcha-challenge']",
		"input[id='input__email_verification_pin']",
	}

	for _, selector := range selectors {
		_, err := a.page.Timeout(2 * time.Second).Element(selector)
		if err == nil {
			return true
		}
	}

	return false
}

func (a *Authenticator) waitForSecurityCheckpoint() {
	// Wait up to 5 minutes for user to complete security challenge
	timeout := time.After(5 * time.Minute)
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-timeout:
			a.logger.Error("Security checkpoint timeout")
			return
		case <-ticker.C:
			if a.isLoggedIn() {
				a.logger.Info("Security checkpoint completed")
				return
			}
		}
	}
}

func (a *Authenticator) typeHumanLike(element *rod.Element, text string) error {
	minDelay := a.config.Stealth.TypingDelay.Min
	maxDelay := a.config.Stealth.TypingDelay.Max

	for _, char := range text {
		if err := element.Input(string(char)); err != nil {
			return err
		}
		
		// Random delay between keystrokes
		delay := time.Duration(minDelay+randomInt(maxDelay-minDelay)) * time.Millisecond
		time.Sleep(delay)
	}

	return nil
}

func randomInt(max int) int {
	// Simple random implementation
	return int(time.Now().UnixNano() % int64(max))
}
