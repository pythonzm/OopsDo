$ErrorActionPreference = "Stop"
$env:CGO_ENABLED = "0"

Write-Host "==> 1/3 Building frontend..."
Push-Location frontend
npm run build
Pop-Location

Write-Host "==> 2/3 Running Go unit tests..."
go test -v ./internal/domain/... ./internal/storage/... ./internal/reminder/... ./internal/platform/... ./internal/mcp/...

Write-Host "==> 3/4 Embedding Windows icon & manifest (.syso)..."
go run github.com/tc-hib/go-winres@v0.3.3 make --in winres/winres.json --arch amd64

Write-Host "==> 4/4 Building PinTodo.exe..."
New-Item -ItemType Directory -Force -Path build\bin | Out-Null
go build -tags desktop,production -ldflags "-w -s -H windowsgui" -o build\bin\PinTodo.exe .

Write-Host "Done! Binary: build\bin\PinTodo.exe"
