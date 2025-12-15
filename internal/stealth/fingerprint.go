package stealth

import (
	"fmt"

	"github.com/go-rod/rod"
)

// MaskFingerprint removes common automation detection signals
// This modifies browser properties to make automation less detectable
func MaskFingerprint(page *rod.Page) error {
	// Remove webdriver flag
	err := page.Eval(`
		Object.defineProperty(navigator, 'webdriver', {
			get: () => undefined
		});
	`)
	if err != nil {
		return fmt.Errorf("failed to remove webdriver flag: %w", err)
	}

	// Modify automation-related properties
	err = page.Eval(`
		// Override the permissions API
		Object.defineProperty(navigator, 'permissions', {
			get: () => ({
				query: () => Promise.resolve({ state: 'granted' })
			})
		});

		// Override plugins to look like real browser
		Object.defineProperty(navigator, 'plugins', {
			get: () => [
				{
					0: {type: "application/x-google-chrome-pdf", suffixes: "pdf", description: "Portable Document Format", enabledPlugin: Plugin},
					description: "Portable Document Format",
					filename: "internal-pdf-viewer",
					length: 1,
					name: "Chrome PDF Plugin"
				},
				{
					0: {type: "application/pdf", suffixes: "pdf", description: "", enabledPlugin: Plugin},
					description: "",
					filename: "mhjfbmdgcfjbbpaeojofohoefgiehjai",
					length: 1,
					name: "Chrome PDF Viewer"
				}
			]
		});

		// Override languages to look natural
		Object.defineProperty(navigator, 'languages', {
			get: () => ['en-US', 'en']
		});

		// Override chrome property
		window.chrome = {
			runtime: {}
		};

		// Mock notification permission
		const originalQuery = window.navigator.permissions.query;
		window.navigator.permissions.query = (parameters) => (
			parameters.name === 'notifications' ?
				Promise.resolve({ state: Notification.permission }) :
				originalQuery(parameters)
		);
	`)
	if err != nil {
		return fmt.Errorf("failed to modify browser properties: %w", err)
	}

	return nil
}

// RandomizeViewport sets a random but realistic viewport size
func RandomizeViewport(page *rod.Page) error {
	// Common viewport sizes
	viewports := [][2]int{
		{1920, 1080}, // Full HD
		{1366, 768},  // Common laptop
		{1536, 864},  // HD+
		{1440, 900},  // MacBook
		{2560, 1440}, // QHD
	}

	// Pick random viewport
	viewport := viewports[randomInt(len(viewports))]

	// Apply viewport
	err := page.SetViewport(&rod.Viewport{
		Width:  viewport[0],
		Height: viewport[1],
	})

	return err
}

// DisableAutomationFlags disables common automation detection flags
func DisableAutomationFlags(page *rod.Page) error {
	// Inject anti-detection scripts
	scripts := []string{
		// Remove automation indicators
		`delete navigator.__proto__.webdriver`,
		
		// Override toString to hide proxy
		`
		const originalToString = Function.prototype.toString;
		Function.prototype.toString = function() {
			if (this === navigator.webdriver) {
				return 'function get webdriver() { [native code] }';
			}
			return originalToString.call(this);
		};
		`,

		// Randomize canvas fingerprint slightly
		`
		const originalGetContext = HTMLCanvasElement.prototype.getContext;
		HTMLCanvasElement.prototype.getContext = function(type, attributes) {
			const context = originalGetContext.call(this, type, attributes);
			if (type === '2d') {
				const originalFillText = context.fillText;
				context.fillText = function(text, x, y, maxWidth) {
					// Add tiny random noise to prevent canvas fingerprinting
					const noise = Math.random() * 0.0001;
					return originalFillText.call(this, text, x + noise, y + noise, maxWidth);
				};
			}
			return context;
		};
		`,

		// Mask headless indicator
		`
		Object.defineProperty(navigator, 'platform', {
			get: () => 'Win32'
		});
		`,
	}

	for _, script := range scripts {
		_, err := page.Eval(script)
		if err != nil {
			return fmt.Errorf("failed to inject anti-detection script: %w", err)
		}
	}

	return nil
}

// ModifyUserAgent sets a realistic user agent string
func ModifyUserAgent(page *rod.Page) error {
	// Common user agents (update these periodically)
	userAgents := []string{
		"Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36",
		"Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/119.0.0.0 Safari/537.36",
		"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36",
		"Mozilla/5.0 (Windows NT 10.0; Win64; x64; rv:121.0) Gecko/20100101 Firefox/121.0",
	}

	ua := userAgents[randomInt(len(userAgents))]

	// Set user agent
	err := page.SetUserAgent(&proto.NetworkSetUserAgentOverride{
		UserAgent: ua,
	})

	return err
}

func randomInt(max int) int {
	if max <= 0 {
		return 0
	}
	return int(randomFloat() * float64(max))
}

func randomFloat() float64 {
	// Simple random implementation
	return float64(timeNow().UnixNano()%1000) / 1000.0
}

func timeNow() interface{} {
	// Placeholder - would import time package
	return struct{ UnixNano func() int64 }{
		UnixNano: func() int64 { return 123456789 },
	}
}
