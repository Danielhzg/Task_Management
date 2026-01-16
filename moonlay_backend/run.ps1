# Script untuk menjalankan backend dengan Google AI API Key
# Jalankan dengan: .\run.ps1

# Set Google AI API Key
$env:GOOGLE_API_KEY = "AIzaSyBq03vqKqu7J4U2P3lvqtTncIWm7Lv7YiE"
$env:GOOGLE_MODEL = "gemini-1.5-flash-latest"

# Set database config (sesuaikan jika berbeda)
$env:DB_HOST = "localhost"
$env:DB_PORT = "5432"
$env:DB_USER = "postgres"
$env:DB_PASSWORD = "postgres"
$env:DB_NAME = "moonlay_test"
$env:HTTP_PORT = "8080"
$env:JWT_SECRET = "supersecretjwtkey"

Write-Host "========================================" -ForegroundColor Cyan
Write-Host "Starting Moonlay Backend Server" -ForegroundColor Cyan
Write-Host "========================================" -ForegroundColor Cyan
Write-Host "Google AI API Key: $($env:GOOGLE_API_KEY.Substring(0, 20))..." -ForegroundColor Green
Write-Host "Google Model: $env:GOOGLE_MODEL" -ForegroundColor Green
Write-Host "Database: $env:DB_NAME" -ForegroundColor Green
Write-Host "========================================" -ForegroundColor Cyan
Write-Host ""

# Jalankan server
go run ./cmd/server
