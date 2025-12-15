package config

import (
	"fmt"
	"os"

	"github.com/joho/godotenv"
	"gopkg.in/yaml.v3"
)

type Config struct {
	Browser    BrowserConfig    `yaml:"browser"`
	RateLimits RateLimitsConfig `yaml:"rate_limits"`
	Search     SearchConfig     `yaml:"search"`
	Stealth    StealthConfig    `yaml:"stealth"`
	Database   DatabaseConfig   `yaml:"database"`
	Logging    LoggingConfig    `yaml:"logging"`
	Schedule   ScheduleConfig   `yaml:"schedule"`
	Messages   MessagesConfig   `yaml:"messages"`
	LinkedIn   LinkedInConfig   // From environment variables
}

type BrowserConfig struct {
	Headless    bool `yaml:"headless"`
	UserDataDir string `yaml:"userDataDir"`
	Viewport    struct {
		Width  int `yaml:"width"`
		Height int `yaml:"height"`
	} `yaml:"viewport"`
}

type RateLimitsConfig struct {
	MaxDailyConnections int `yaml:"max_daily_connections"`
	MaxDailyMessages    int `yaml:"max_daily_messages"`
	ConnectionDelay     struct {
		Min int `yaml:"min"`
		Max int `yaml:"max"`
	} `yaml:"connection_delay"`
	MessageDelay struct {
		Min int `yaml:"min"`
		Max int `yaml:"max"`
	} `yaml:"message_delay"`
}

type SearchConfig struct {
	JobTitle   string   `yaml:"job_title"`
	Location   string   `yaml:"location"`
	Keywords   []string `yaml:"keywords"`
	MaxResults int      `yaml:"max_results"`
}

type StealthConfig struct {
	RandomMouseMovement bool `yaml:"random_mouse_movement"`
	TypingSimulation    bool `yaml:"typing_simulation"`
	RandomScrolling     bool `yaml:"random_scrolling"`
	HoverBehavior       bool `yaml:"hover_behavior"`
	ActivityScheduling  bool `yaml:"activity_scheduling"`
	TypingDelay         struct {
		Min int `yaml:"min"`
		Max int `yaml:"max"`
	} `yaml:"typing_delay"`
	ScrollDelay struct {
		Min int `yaml:"min"`
		Max int `yaml:"max"`
	} `yaml:"scroll_delay"`
}

type DatabaseConfig struct {
	Path string `yaml:"path"`
}

type LoggingConfig struct {
	Level string `yaml:"level"`
	File  string `yaml:"file"`
}

type ScheduleConfig struct {
	WorkHoursStart int   `yaml:"work_hours_start"`
	WorkHoursEnd   int   `yaml:"work_hours_end"`
	WorkDays       []int `yaml:"work_days"`
}

type MessagesConfig struct {
	ConnectionTemplate string `yaml:"connection_template"`
	FollowUpTemplate   string `yaml:"follow_up_template"`
}

type LinkedInConfig struct {
	Email    string
	Password string
}

func LoadConfig(path string) (*Config, error) {
	// Load environment variables
	godotenv.Load()

	// Read YAML file
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	// Parse YAML
	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("failed to parse config: %w", err)
	}

	// Load credentials from environment
	cfg.LinkedIn.Email = os.Getenv("LINKEDIN_EMAIL")
	cfg.LinkedIn.Password = os.Getenv("LINKEDIN_PASSWORD")

	// Validate configuration
	if err := cfg.Validate(); err != nil {
		return nil, err
	}

	return &cfg, nil
}

func (c *Config) Validate() error {
	// Credentials are now optional for test mode
	if c.RateLimits.MaxDailyConnections <= 0 {
		return fmt.Errorf("max_daily_connections must be positive")
	}
	if c.Search.MaxResults <= 0 {
		return fmt.Errorf("max_results must be positive")
	}
	return nil
}
