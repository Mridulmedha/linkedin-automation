# LinkedIn Automation Tool - Setup and Run Script

Write-Host "==================================" -ForegroundColor Cyan
Write-Host "LinkedIn Automation Tool Setup" -ForegroundColor Cyan
Write-Host "==================================" -ForegroundColor Cyan
Write-Host ""

# Check if Go is installed
Write-Host "[1/5] Checking Go installation..." -ForegroundColor Yellow
$goVersion = go version 2>$null
if ($LASTEXITCODE -eq 0) {
    Write-Host "✓ Go is installed: $goVersion" -ForegroundColor Green
} else {
    Write-Host "✗ Go is not installed!" -ForegroundColor Red
    Write-Host "Please install Go from: https://golang.org/dl/" -ForegroundColor Yellow
    exit 1
}

# Create required directories
Write-Host ""
Write-Host "[2/5] Creating required directories..." -ForegroundColor Yellow
$directories = @("data", "logs", "browser-data")
foreach ($dir in $directories) {
    if (!(Test-Path $dir)) {
        New-Item -ItemType Directory -Path $dir -Force | Out-Null
        Write-Host "✓ Created directory: $dir" -ForegroundColor Green
    } else {
        Write-Host "✓ Directory exists: $dir" -ForegroundColor Green
    }
}

# Check for .env file
Write-Host ""
Write-Host "[3/5] Checking environment configuration..." -ForegroundColor Yellow
if (!(Test-Path ".env")) {
    Write-Host "! .env file not found. Copying from .env.example..." -ForegroundColor Yellow
    Copy-Item ".env.example" ".env"
    Write-Host "✓ Created .env file" -ForegroundColor Green
    Write-Host ""
    Write-Host "⚠️  IMPORTANT: Please edit .env file with your LinkedIn credentials!" -ForegroundColor Red
    Write-Host "   Then run this script again." -ForegroundColor Yellow
    exit 0
} else {
    Write-Host "✓ .env file exists" -ForegroundColor Green
}

# Install dependencies
Write-Host ""
Write-Host "[4/5] Installing Go dependencies..." -ForegroundColor Yellow
go mod download
if ($LASTEXITCODE -eq 0) {
    Write-Host "✓ Dependencies installed successfully" -ForegroundColor Green
} else {
    Write-Host "✗ Failed to install dependencies" -ForegroundColor Red
    exit 1
}

# Build the application
Write-Host ""
Write-Host "[5/5] Building application..." -ForegroundColor Yellow
go build -o linkedin-automation.exe cmd/automation/main.go
if ($LASTEXITCODE -eq 0) {
    Write-Host "✓ Application built successfully: linkedin-automation.exe" -ForegroundColor Green
} else {
    Write-Host "✗ Build failed" -ForegroundColor Red
    exit 1
}

Write-Host ""
Write-Host "==================================" -ForegroundColor Cyan
Write-Host "Setup Complete!" -ForegroundColor Green
Write-Host "==================================" -ForegroundColor Cyan
Write-Host ""
Write-Host "Next steps:" -ForegroundColor Yellow
Write-Host "1. Edit .env file with your LinkedIn credentials" -ForegroundColor White
Write-Host "2. Review and customize config.yaml" -ForegroundColor White
Write-Host "3. Run the tool:" -ForegroundColor White
Write-Host "   .\linkedin-automation.exe" -ForegroundColor Cyan
Write-Host ""
Write-Host "⚠️  REMEMBER: This is for EDUCATIONAL purposes only!" -ForegroundColor Red
Write-Host "   Using automation on LinkedIn violates their Terms of Service" -ForegroundColor Yellow
Write-Host ""
