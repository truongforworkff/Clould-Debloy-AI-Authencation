#!/usr/bin/env pwsh
#
# Ban PowerShell cua scripts/test_api.sh — smoke test end-to-end cho auth API,
# chay voi server DANG CHAY. Danh cho Windows, noi khong co bash/make.
#
#   .\scripts\test_api.ps1
#   .\scripts\test_api.ps1 -BaseUrl http://localhost:8080
#
# Script tao email/username ngau nhien nen chay lai bao nhieu lan cung duoc.
# Exit code 0 = tat ca pass, 1 = co case fail.
#
# Yeu cau PowerShell 7 (pwsh). Kiem tra bang: $PSVersionTable.PSVersion

[CmdletBinding()]
param(
    [string]$BaseUrl = $(if ($env:BASE_URL) { $env:BASE_URL } else { 'http://localhost:8081' })
)

$ErrorActionPreference = 'Stop'

if ($PSVersionTable.PSVersion.Major -lt 7) {
    Write-Host "Script nay can PowerShell 7 tro len (dang chay $($PSVersionTable.PSVersion))." -ForegroundColor Red
    Write-Host "Cai bang: winget install Microsoft.PowerShell" -ForegroundColor Yellow
    exit 1
}

$script:Pass = 0
$script:Fail = 0

function Invoke-Api {
    param(
        [string]$Method,
        [string]$Path,
        [string]$Body,
        [string]$Auth
    )

    $params = @{
        Method               = $Method
        Uri                  = "$BaseUrl$Path"
        SkipHttpErrorCheck   = $true
        MaximumRedirection   = 0
        ErrorAction          = 'Stop'
    }

    if ($Body) {
        $params.Body = $Body
        $params.ContentType = 'application/json'
    }

    if ($Auth) {
        $params.Headers = @{ Authorization = $Auth }
    }

    $response = Invoke-WebRequest @params

    $json = $null
    if ($response.Content) {
        try { $json = $response.Content | ConvertFrom-Json } catch { $json = $null }
    }

    [pscustomobject]@{
        Code = [int]$response.StatusCode
        Body = $response.Content
        Json = $json
    }
}

function Test-Status {
    param(
        [object]$Response,
        [int]$Want,
        [string]$Name
    )

    if ($Response.Code -eq $Want) {
        Write-Host "  " -NoNewline
        Write-Host "OK" -ForegroundColor Green -NoNewline
        Write-Host " [$($Response.Code)] $Name"
        $script:Pass++
    }
    else {
        Write-Host "  " -NoNewline
        Write-Host "FAIL" -ForegroundColor Red -NoNewline
        Write-Host " [$($Response.Code)] $Name - mong doi $Want"
        Write-Host "       body: $($Response.Body)" -ForegroundColor DarkGray
        $script:Fail++
    }
}

function Write-Ok {
    param([string]$Message)

    Write-Host "  " -NoNewline
    Write-Host "OK" -ForegroundColor Green -NoNewline
    Write-Host " $Message"
    $script:Pass++
}

function Write-Bad {
    param([string]$Message)

    Write-Host "  " -NoNewline
    Write-Host "FAIL" -ForegroundColor Red -NoNewline
    Write-Host " $Message"
    $script:Fail++
}

# Username phai la alphanum (binding "alphanum") nen khong dung dau gach ngang.
$suffix = "{0}{1}" -f [DateTimeOffset]::UtcNow.ToUnixTimeSeconds(), (Get-Random -Maximum 9999)
$email = "smoke$suffix@example.com"
$username = "smoke$suffix"
$password = 'Secret123!'

Write-Host ""
Write-Host "Auth API smoke test" -ForegroundColor Green -NoNewline
Write-Host "  ->  $BaseUrl"
Write-Host "test user: $email" -ForegroundColor DarkGray
Write-Host ""

try {
    Invoke-WebRequest -Uri "$BaseUrl/healthz" -TimeoutSec 5 -SkipHttpErrorCheck -ErrorAction Stop | Out-Null
}
catch {
    Write-Host "FAIL Khong ket noi duoc $BaseUrl" -ForegroundColor Red
    Write-Host "  Hay chay server truoc:  docker compose up -d --build"
    Write-Host "  (hoac: go run ./cmd/server)"
    Write-Host ""
    exit 1
}

Write-Host "Health probes"

Test-Status (Invoke-Api GET '/healthz') 200 'liveness /healthz -> 200'
Test-Status (Invoke-Api GET '/readyz') 200 'readiness /readyz -> 200 (database song)'

Write-Host ""
Write-Host "POST /auth/register"

$registerBody = @{ email = $email; username = $username; password = $password } | ConvertTo-Json -Compress

$res = Invoke-Api POST '/auth/register' $registerBody
Test-Status $res 201 'dang ky user moi -> 201'
$userId = $res.Json.id

Test-Status (Invoke-Api POST '/auth/register' $registerBody) 409 'email trung -> 409'

$body = @{ email = "other$suffix@example.com"; username = $username; password = $password } | ConvertTo-Json -Compress
Test-Status (Invoke-Api POST '/auth/register' $body) 409 'username trung -> 409'

$body = @{ email = $email.ToUpper(); username = "upper$suffix"; password = $password } | ConvertTo-Json -Compress
Test-Status (Invoke-Api POST '/auth/register' $body) 409 'email viet hoa van la trung -> 409'

$body = @{ email = 'khong-phai-email'; username = "bad$suffix"; password = $password } | ConvertTo-Json -Compress
Test-Status (Invoke-Api POST '/auth/register' $body) 400 'email sai dinh dang -> 400'

$body = @{ email = "short$suffix@example.com"; username = "short$suffix"; password = '1234' } | ConvertTo-Json -Compress
Test-Status (Invoke-Api POST '/auth/register' $body) 400 'password duoi 8 ky tu -> 400'

$body = @{ email = "dash$suffix@example.com"; username = 'co-dau-gach'; password = $password } | ConvertTo-Json -Compress
Test-Status (Invoke-Api POST '/auth/register' $body) 400 'username khong alphanum -> 400'

Test-Status (Invoke-Api POST '/auth/register' '{"email":') 400 'JSON hong -> 400'

Write-Host ""
Write-Host "POST /auth/login"

$body = @{ email = $email; password = 'sai-mat-khau' } | ConvertTo-Json -Compress
Test-Status (Invoke-Api POST '/auth/login' $body) 401 'sai mat khau -> 401'

$body = @{ email = "khongtontai$suffix@example.com"; password = $password } | ConvertTo-Json -Compress
Test-Status (Invoke-Api POST '/auth/login' $body) 401 'email khong ton tai -> 401'

$body = @{ email = 'khong-phai-email'; password = $password } | ConvertTo-Json -Compress
Test-Status (Invoke-Api POST '/auth/login' $body) 400 'email sai dinh dang -> 400'

$body = @{ email = $email } | ConvertTo-Json -Compress
Test-Status (Invoke-Api POST '/auth/login' $body) 400 'thieu password -> 400'

$body = @{ email = $email; password = $password } | ConvertTo-Json -Compress
$res = Invoke-Api POST '/auth/login' $body
Test-Status $res 200 'dang nhap dung -> 200'

$token = $res.Json.access_token
$tokenType = $res.Json.token_type
$expiresIn = $res.Json.expires_in

if ($token) {
    Write-Ok "login tra access_token $($token.Substring(0, [Math]::Min(24, $token.Length)))..."
}
else {
    Write-Bad 'login khong tra ve access_token'
}

if ($tokenType -eq 'Bearer') {
    Write-Ok 'token_type = Bearer'
}
else {
    Write-Bad "token_type = $tokenType, mong doi Bearer"
}

if ($expiresIn -and $expiresIn -gt 0) {
    Write-Ok "expires_in = ${expiresIn}s ($([int]($expiresIn / 60)) phut, theo JWT_ACCESS_EXPIRE)"
}
else {
    Write-Bad "expires_in khong hop le: $expiresIn"
}

Write-Host ""
Write-Host "GET /auth/me"

Test-Status (Invoke-Api GET '/auth/me') 401 'khong co Authorization -> 401'
Test-Status (Invoke-Api GET '/auth/me' $null $token) 401 'thieu prefix Bearer -> 401'
Test-Status (Invoke-Api GET '/auth/me' $null "Basic $token") 401 'sai scheme -> 401'
Test-Status (Invoke-Api GET '/auth/me' $null 'Bearer khong.phai.jwt') 401 'token rac -> 401'
Test-Status (Invoke-Api GET '/auth/me' $null "Bearer ${token}x") 401 'token bi sua -> 401'

$res = Invoke-Api GET '/auth/me' $null "Bearer $token"
Test-Status $res 200 'token hop le -> 200'

if ($userId -and $res.Json.user_id -eq $userId) {
    Write-Ok "user_id khop voi luc register ($($res.Json.user_id))"
}
else {
    Write-Bad "user_id khong khop: /auth/me tra $($res.Json.user_id), register tra $userId"
}

Write-Host ""
Write-Host "-------------------------------------" -ForegroundColor DarkGray
Write-Host "passed: " -NoNewline
Write-Host $script:Pass -ForegroundColor Green -NoNewline
Write-Host "   failed: " -NoNewline

if ($script:Fail -gt 0) {
    Write-Host $script:Fail -ForegroundColor Red
}
else {
    Write-Host $script:Fail
}

Write-Host ""

exit $(if ($script:Fail -gt 0) { 1 } else { 0 })
