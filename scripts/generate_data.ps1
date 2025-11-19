# Script to generate and publish test orders

param(
    [int]$Count = 10,
    [string]$Channel = "orders",
    [int]$Delay = 100
)

Write-Host "=== Generating $Count test orders ===" -ForegroundColor Green
Write-Host ""

# Check if service is running
Write-Host "Checking if service is running..." -ForegroundColor Cyan
try {
    $health = Invoke-RestMethod -Uri "http://localhost:8080/health" -Method Get -TimeoutSec 2
    Write-Host "✓ Service is running" -ForegroundColor Green
    Write-Host "  Current cache size: $($health.cache_size)" -ForegroundColor Gray
} catch {
    Write-Host "⚠ Warning: Service might not be running on localhost:8080" -ForegroundColor Yellow
    Write-Host "  Continue anyway? (Y/N)" -ForegroundColor Yellow
    $response = Read-Host
    if ($response -ne "Y" -and $response -ne "y") {
        exit 1
    }
}

Write-Host ""
Write-Host "Publishing $Count orders to channel '$Channel'..." -ForegroundColor Cyan
Write-Host "Delay between orders: $Delay ms" -ForegroundColor Gray
Write-Host ""

# Run publisher
$startTime = Get-Date

go run cmd/publisher/main.go -count=$Count -channel=$Channel

$endTime = Get-Date
$duration = ($endTime - $startTime).TotalSeconds

Write-Host ""
Write-Host "=== Generation complete! ===" -ForegroundColor Green
Write-Host "  Orders published: $Count" -ForegroundColor White
Write-Host "  Duration: $([math]::Round($duration, 2)) seconds" -ForegroundColor White
Write-Host "  Rate: $([math]::Round($Count / $duration, 2)) orders/sec" -ForegroundColor Cyan

# Check cache size after publishing
Start-Sleep -Seconds 1

try {
    $health = Invoke-RestMethod -Uri "http://localhost:8080/health" -Method Get
    Write-Host ""
    Write-Host "Service status:" -ForegroundColor Cyan
    Write-Host "  Cache size: $($health.cache_size)" -ForegroundColor White
    Write-Host "  Status: $($health.status)" -ForegroundColor White
} catch {
    Write-Host ""
    Write-Host "⚠ Could not check service status" -ForegroundColor Yellow
}

Write-Host ""
Write-Host "Check web interface: http://localhost:8080" -ForegroundColor Cyan