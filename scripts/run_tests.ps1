# Comprehensive test runner script for Windows

param(
    [switch]$Verbose = $false,
    [switch]$Coverage = $false,
    [switch]$Bench = $false
)

Write-Host "=== Running Tests for L0 Order Service ===" -ForegroundColor Green
Write-Host ""

$ErrorCount = 0

# Colors for output
function Write-Success { param($Message) Write-Host "✓ $Message" -ForegroundColor Green }
function Write-Failure { param($Message) Write-Host "✗ $Message" -ForegroundColor Red }
function Write-Info { param($Message) Write-Host "ℹ $Message" -ForegroundColor Cyan }

# Unit tests
Write-Info "Running Unit Tests..."
if ($Verbose) {
    go test -v -race ./tests/...
} else {
    go test -race ./tests/...
}

if ($LASTEXITCODE -eq 0) {
    Write-Success "Unit tests passed"
} else {
    Write-Failure "Unit tests failed"
    $ErrorCount++
}

# Benchmarks
if ($Bench) {
    Write-Host ""
    Write-Info "Running Benchmarks..."
    go test -bench=. -benchmem ./tests/... | Tee-Object -FilePath "benchmark_results.txt"
    Write-Success "Benchmark results saved to benchmark_results.txt"
}

# Coverage
if ($Coverage) {
    Write-Host ""
    Write-Info "Generating Coverage Report..."
    go test -coverprofile=coverage.out ./tests/...
    
    if ($LASTEXITCODE -eq 0) {
        go tool cover -html=coverage.out -o coverage.html
        Write-Success "Coverage report saved to coverage.html"
        
        # Calculate coverage percentage
        $coverageData = go tool cover -func=coverage.out
        $totalLine = $coverageData | Select-String "total:"
        if ($totalLine) {
            $percentage = ($totalLine -split '\s+')[-1]
            Write-Host "  Total coverage: $percentage" -ForegroundColor Cyan
        }
    } else {
        Write-Failure "Coverage generation failed"
        $ErrorCount++
    }
}

# Race detection
Write-Host ""
Write-Info "Running Race Detection..."
go test -race ./tests/... 2>&1 | Out-Null

if ($LASTEXITCODE -eq 0) {
    Write-Success "No race conditions detected"
} else {
    Write-Failure "Race conditions detected"
    $ErrorCount++
}

# Go vet
Write-Host ""
Write-Info "Running go vet..."
go vet ./...

if ($LASTEXITCODE -eq 0) {
    Write-Success "go vet passed"
} else {
    Write-Failure "go vet failed"
    $ErrorCount++
}

# Go fmt
Write-Host ""
Write-Info "Checking code formatting..."
$unformatted = go fmt ./...

if ($unformatted) {
    Write-Host "  Formatted files:" -ForegroundColor Yellow
    $unformatted | ForEach-Object { Write-Host "    $_" -ForegroundColor Gray }
    Write-Success "Code formatted"
} else {
    Write-Success "Code already formatted"
}

# Summary
Write-Host ""
Write-Host "=== Test Summary ===" -ForegroundColor Green

if ($ErrorCount -eq 0) {
    Write-Success "All tests passed!"
    exit 0
} else {
    Write-Failure "Some tests failed! ($ErrorCount failures)"
    exit 1
}