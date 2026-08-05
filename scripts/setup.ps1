#!/usr/bin/env pwsh
#
# Bản PowerShell của `make setup` — dành cho Windows, nơi không có make.
#
#   .\scripts\setup.ps1
#
# Tạo .env từ .env.example và sinh sẵn JWT_SECRET ngẫu nhiên (không cần
# openssl). Nếu .env đã tồn tại thì để nguyên, không ghi đè.

[CmdletBinding()]
param(
    # Ghi đè .env đang có bằng một file mới kèm secret mới.
    [switch]$Force
)

$ErrorActionPreference = 'Stop'

$repoRoot = Split-Path -Parent $PSScriptRoot
$envFile = Join-Path $repoRoot '.env'
$templateFile = Join-Path $repoRoot '.env.example'

if (-not (Test-Path -LiteralPath $templateFile)) {
    Write-Host "Khong tim thay .env.example tai $templateFile" -ForegroundColor Red
    exit 1
}

if ((Test-Path -LiteralPath $envFile) -and -not $Force) {
    Write-Host ".env da ton tai, giu nguyen. Dung -Force neu muon tao lai." -ForegroundColor Yellow
    exit 0
}

# 48 byte ngau nhien -> base64 = 64 ky tu, thoa yeu cau toi thieu 32 cua config.
$bytes = [byte[]]::new(48)
[System.Security.Cryptography.RandomNumberGenerator]::Fill($bytes)
$secret = [Convert]::ToBase64String($bytes)

$lines = Get-Content -LiteralPath $templateFile

$patched = $lines | ForEach-Object {
    if ($_ -match '^\s*JWT_SECRET\s*=') { "JWT_SECRET=$secret" } else { $_ }
}

# UTF-8 khong BOM: godotenv khong hieu BOM o dau file.
$utf8NoBom = [System.Text.UTF8Encoding]::new($false)
[System.IO.File]::WriteAllLines($envFile, $patched, $utf8NoBom)

Write-Host ".env da duoc tao kem JWT_SECRET moi." -ForegroundColor Green
Write-Host ""
Write-Host "Buoc tiep theo:" -ForegroundColor Cyan
Write-Host "  docker compose up -d --build      # chay ca stack"
Write-Host "  .\scripts\test_api.ps1            # smoke test"
Write-Host ""
Write-Host "Neu chay 'go run ./cmd/server' truc tiep tren may (khong qua docker)," -ForegroundColor DarkGray
Write-Host "sua DB_HOST trong .env tu 'postgres' thanh 'localhost'." -ForegroundColor DarkGray
