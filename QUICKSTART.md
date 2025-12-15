# LinkedIn Automation Tool - Quick Start Guide

## Prerequisites Checklist

Before starting, ensure you have:

- [ ] Go 1.21 or higher installed ([Download](https://golang.org/dl/))
- [ ] Google Chrome or Chromium browser installed
- [ ] LinkedIn account credentials (test account recommended)
- [ ] Git for version control
- [ ] 7 days to complete the assignment

## Quick Setup (Windows)

### Option 1: Automated Setup

```powershell
# Run the setup script
.\setup.ps1
```

### Option 2: Manual Setup

```powershell
# 1. Install dependencies
go mod download

# 2. Create required directories
mkdir data, logs, browser-data

# 3. Configure environment
cp .env.example .env
# Edit .env with your credentials

# 4. Build the application
go build -o linkedin-automation.exe cmd/automation/main.go

# 5. Run the tool
.\linkedin-automation.exe
```

## Configuration

### Essential Environment Variables

Edit `.env` file:

```env
LINKEDIN_EMAIL=your-email@example.com
LINKEDIN_PASSWORD=your-password
MAX_DAILY_CONNECTIONS=50
MAX_DAILY_MESSAGES=30
```

### Customize Behavior

Edit `config.yaml` to adjust:
- Search parameters (job title, location)
- Rate limits and delays
- Stealth technique settings
- Activity schedule

## Usage Examples

### Basic Run
```powershell
.\linkedin-automation.exe
```

### Headless Mode
```powershell
.\linkedin-automation.exe -headless
```

### Dry Run (Test Configuration)
```powershell
.\linkedin-automation.exe -dry-run
```

### Custom Config
```powershell
.\linkedin-automation.exe -config custom-config.yaml
```

## Project Structure Overview

```
linkedin-automation/
├── cmd/automation/main.go          # Entry point
├── internal/
│   ├── auth/login.go               # Authentication
│   ├── search/profile.go           # Profile search
│   ├── connection/request.go       # Connection requests
│   ├── messaging/sender.go         # Messaging
│   ├── stealth/                    # Anti-detection
│   │   ├── mouse.go                # Bézier mouse movement
│   │   ├── typing.go               # Human-like typing
│   │   ├── scrolling.go            # Natural scrolling
│   │   ├── fingerprint.go          # Fingerprint masking
│   │   └── scheduler.go            # Activity scheduling
│   └── storage/database.go         # SQLite persistence
├── pkg/
│   ├── config/config.go            # Configuration
│   └── logger/logger.go            # Logging
├── config.yaml                     # Main configuration
├── .env                            # Environment variables
└── README.md                       # Documentation
```

## Anti-Detection Features Implemented

### ✓ Mandatory Features (3/3)
1. **Human-like Mouse Movement**: Bézier curves with natural overshoot
2. **Randomized Timing**: Variable delays between all actions
3. **Browser Fingerprint Masking**: User agent, webdriver flag removal

### ✓ Additional Features (5+/5)
4. **Random Scrolling**: Natural scroll patterns with momentum
5. **Realistic Typing**: Variable delays, typos, corrections
6. **Mouse Hovering**: Random hover movements
7. **Activity Scheduling**: Business hours operation
8. **Rate Limiting**: Daily quotas and cooldown periods

## Testing the Tool

### Step 1: Verify Setup
```powershell
go test ./...
```

### Step 2: Dry Run
```powershell
.\linkedin-automation.exe -dry-run
```

### Step 3: Test Authentication
- Run tool with valid credentials
- Check if login succeeds
- Verify session persistence

### Step 4: Monitor Logs
```powershell
Get-Content logs/automation.log -Wait
```

## Troubleshooting

### Login Issues
- ✓ Verify credentials in `.env`
- ✓ Check for 2FA (complete manually)
- ✓ Try non-headless mode: `.\linkedin-automation.exe`

### Build Errors
```powershell
# Clean and rebuild
go clean
go mod tidy
go build -o linkedin-automation.exe cmd/automation/main.go
```

### Database Errors
```powershell
# Reset database
Remove-Item data/linkedin.db
# Run tool again
```

### Browser Not Found
- Install Google Chrome
- Or specify path in config.yaml

## Creating Demonstration Video

Record the following:
1. **Setup**: Show configuration files
2. **Execution**: Run the tool with visible browser
3. **Features**: Demonstrate:
   - Authentication with cookie persistence
   - Profile search with pagination
   - Connection requests with notes
   - Stealth techniques (mouse movement, typing)
4. **Results**: Show database contents and logs

## Submission Checklist

Before submitting:

- [ ] All code committed to GitHub
- [ ] README.md is comprehensive
- [ ] .env.example included (no real credentials)
- [ ] Demonstration video recorded
- [ ] Video uploaded and linked in README
- [ ] Repository is accessible (public or private with access)
- [ ] Submit via form: https://forms.gle/fgbMxgUS19QRKGPa9

## Key Implementation Highlights

### Architecture
- ✅ Modular package structure
- ✅ Clean separation of concerns
- ✅ Interface-based design
- ✅ Comprehensive error handling

### Anti-Detection
- ✅ 8+ stealth techniques
- ✅ Sophisticated implementation
- ✅ Human behavior simulation
- ✅ Realistic timing patterns

### Code Quality
- ✅ Inline documentation
- ✅ Structured logging
- ✅ Configuration management
- ✅ State persistence

## Development Tips

### Add Custom Stealth Technique
Create new file in `internal/stealth/`:
```go
package stealth

func MyStealthTechnique() {
    // Implementation
}
```

### Modify Search Parameters
Edit `config.yaml`:
```yaml
search:
  job_title: "Your Target Title"
  location: "Your Target Location"
  max_results: 100
```

### Adjust Rate Limits
Edit `config.yaml`:
```yaml
rate_limits:
  max_daily_connections: 30
  max_daily_messages: 20
```

## Support & Resources

- Go Documentation: https://golang.org/doc/
- Rod Library: https://go-rod.github.io/
- SQLite: https://www.sqlite.org/docs.html
- Assignment Link: https://forms.gle/fgbMxgUS19QRKGPa9

## Final Notes

⚠️ **CRITICAL REMINDER**: This is an educational project. Never use this on production LinkedIn accounts. The primary goal is demonstrating your technical capabilities in browser automation and anti-detection engineering.

Focus on:
- Clean, maintainable code
- Sophisticated stealth implementation  
- Comprehensive documentation
- Professional presentation

Good luck with your assignment! 🚀
