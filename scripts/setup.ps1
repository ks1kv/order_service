# Setup script for L0 Order Service (Windows)
# Automatically sets up the development environment

Write-Host "=== L0 Order Service Setup ===" -ForegroundColor Green
Write-Host ""

# Check Go installation
Write-Host "Checking Go installation..." -ForegroundColor Cyan
if (Get-Command go -ErrorAction SilentlyContinue) {
    $goVersion = go version
    Write-Host "✓ $goVersion" -ForegroundColor Green
} else {
    Write-Host "✗ Go is not installed!" -ForegroundColor Red
    Write-Host "  Install from: https://go.dev/dl/" -ForegroundColor Yellow
    exit 1
}

# Check Docker installation
Write-Host "Checking Docker installation..." -ForegroundColor Cyan
if (Get-Command docker -ErrorAction SilentlyContinue) {
    $dockerVersion = docker --version
    Write-Host "✓ $dockerVersion" -ForegroundColor Green
} else {
    Write-Host "✗ Docker is not installed!" -ForegroundColor Red
    Write-Host "  Install Docker Desktop from: https://www.docker.com/products/docker-desktop" -ForegroundColor Yellow
    exit 1
}

# Check Docker Compose
Write-Host "Checking Docker Compose..." -ForegroundColor Cyan
if (Get-Command docker-compose -ErrorAction SilentlyContinue) {
    $composeVersion = docker-compose --version
    Write-Host "✓ $composeVersion" -ForegroundColor Green
} else {
    Write-Host "✗ Docker Compose is not installed!" -ForegroundColor Red
    exit 1
}

# Install Go dependencies
Write-Host ""
Write-Host "Installing Go dependencies..." -ForegroundColor Cyan
go mod download
go mod tidy
Write-Host "✓ Go dependencies installed" -ForegroundColor Green

# Start Docker services
Write-Host ""
Write-Host "Starting PostgreSQL and NATS Streaming..." -ForegroundColor Cyan
docker-compose up -d

Write-Host "Waiting for services to be ready..." -ForegroundColor Yellow
Start-Sleep -Seconds 10

# Check PostgreSQL
Write-Host "Checking PostgreSQL..." -ForegroundColor Cyan
$pgCheck = docker exec order_postgres pg_isready -U orders_user -d orders_db 2>&1
if ($LASTEXITCODE -eq 0) {
    Write-Host "✓ PostgreSQL is ready" -ForegroundColor Green
} else {
    Write-Host "⚠ PostgreSQL check failed" -ForegroundColor Yellow
}

# Check NATS
Write-Host "Checking NATS Streaming..." -ForegroundColor Cyan
try {
    $natsCheck = Invoke-WebRequest -Uri "http://localhost:8222/streaming/channelsz" -UseBasicParsing -ErrorAction SilentlyContinue
    Write-Host "✓ NATS Streaming is ready" -ForegroundColor Green
} catch {
    Write-Host "⚠ NATS Streaming check failed" -ForegroundColor Yellow
}

# Build binaries
Write-Host ""
Write-Host "Building binaries..." -ForegroundColor Cyan
if (-not (Test-Path "bin")) {
    New-Item -ItemType Directory -Path "bin" | Out-Null
}
go build -o bin/service.exe cmd/service/main.go
go build -o bin/publisher.exe cmd/publisher/main.go
Write-Host "✓ Binaries built successfully" -ForegroundColor Green

# Summary
Write-Host ""
Write-Host "=== Setup Complete! ===" -ForegroundColor Green
Write-Host ""
Write-Host "Next steps:" -ForegroundColor Cyan
Write-Host "  1. Run the service:" -ForegroundColor White
Write-Host "     go run cmd/service/main.go" -ForegroundColor Gray
Write-Host "     or" -ForegroundColor Gray
Write-Host "     .\bin\service.exe" -ForegroundColor Gray
Write-Host ""
Write-Host "  2. Publish test data:" -ForegroundColor White
Write-Host "     go run cmd/publisher/main.go -count=10" -ForegroundColor Gray
Write-Host "     or" -ForegroundColor Gray
Write-Host "     .\bin\publisher.exe -count=10" -ForegroundColor Gray
Write-Host ""
Write-Host "  3. Open browser:" -ForegroundColor White
Write-Host "     http://localhost:8080" -ForegroundColor Gray
Write-Host ""