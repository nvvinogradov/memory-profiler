$maxAttempts = 30
$attempt = 0

while ($attempt -lt $maxAttempts) {
    try {
        $response = Invoke-WebRequest -Uri "http://localhost:8888/api/health" -UseBasicParsing -TimeoutSec 2
        if ($response.StatusCode -eq 200) {
            Write-Host "Server is ready."
            exit 0
        }
    } catch {
        Start-Sleep -Seconds 1
    }
    $attempt++
}

Write-Error "Server was not started in time."
exit 1
