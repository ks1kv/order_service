# Stress test script for L0 Order Service

Write-Host "=== Stress Testing L0 Order Service ===" -ForegroundColor Green
Write-Host ""

# Check if service is running
Write-Host "Checking if service is running..." -ForegroundColor Cyan
try {
    $health = Invoke-RestMethod -Uri "http://localhost:8080/health" -Method Get
    Write-Host "✓ Service is running" -ForegroundColor Green
    Write-Host "  Cache size: $($health.cache_size)" -ForegroundColor Gray
} catch {
    Write-Host "✗ Service is not running on localhost:8080" -ForegroundColor Red
    Write-Host "  Start the service first: go run cmd/service/main.go" -ForegroundColor Yellow
    exit 1
}

# Publish test data
Write-Host ""
Write-Host "Publishing 100 test orders..." -ForegroundColor Cyan
go run cmd/publisher/main.go -count=100
Write-Host "✓ Test data published" -ForegroundColor Green

Start-Sleep -Seconds 2

# Simple stress test with PowerShell
Write-Host ""
Write-Host "=== Running Stress Test ===" -ForegroundColor Green
Write-Host "Testing /health endpoint with 100 requests..." -ForegroundColor Cyan

$stopwatch = [System.Diagnostics.Stopwatch]::StartNew()
$successCount = 0
$errorCount = 0

for ($i = 1; $i -le 100; $i++) {
    try {
        $response = Invoke-RestMethod -Uri "http://localhost:8080/health" -Method Get -TimeoutSec 5
        $successCount++
        if ($i % 10 -eq 0) {
            Write-Host "  Progress: $i/100" -ForegroundColor Gray
        }
    } catch {
        $errorCount++
    }
}

$stopwatch.Stop()
$elapsed = $stopwatch.Elapsed.TotalSeconds
$rps = [math]::Round(100 / $elapsed, 2)

Write-Host ""
Write-Host "=== Results ===" -ForegroundColor Green
Write-Host "  Total requests: 100" -ForegroundColor White
Write-Host "  Successful: $successCount" -ForegroundColor Green
Write-Host "  Failed: $errorCount" -ForegroundColor $(if ($errorCount -gt 0) { "Red" } else { "Green" })
Write-Host "  Duration: $([math]::Round($elapsed, 2)) seconds" -ForegroundColor White
Write-Host "  Requests/sec: $rps" -ForegroundColor Cyan

# Test specific order endpoint
Write-Host ""
Write-Host "Testing /api/orders/{id} endpoint..." -ForegroundColor Cyan

$stopwatch = [System.Diagnostics.Stopwatch]::StartNew()
$successCount = 0

for ($i = 0; $i -lt 50; $i++) {
    try {
        $orderId = "b563feb7b2b84b6test$i"
        $response = Invoke-RestMethod -Uri "http://localhost:8080/api/orders/$orderId" -Method Get -TimeoutSec 5
        $successCount++
    } catch {
        # Order might not exist, that's ok
    }
}

$stopwatch.Stop()
$elapsed = $stopwatch.Elapsed.TotalSeconds
$rps = [math]::Round(50 / $elapsed, 2)

Write-Host "  Successful: $successCount/50" -ForegroundColor Green
Write-Host "  Duration: $([math]::Round($elapsed, 2)) seconds" -ForegroundColor White
Write-Host "  Requests/sec: $rps" -ForegroundColor Cyan

Write-Host ""
Write-Host "=== Stress Test Complete! ===" -ForegroundColor Green
Write-Host ""
Write-Host "For more advanced stress testing, consider:" -ForegroundColor Yellow
Write-Host "  - Apache Bench (ab)" -ForegroundColor Gray
Write-Host "  - wrk (https://github.com/wg/wrk)" -ForegroundColor Gray
Write-Host "  - Vegeta (https://github.com/tsenart/vegeta)" -ForegroundColor Gray