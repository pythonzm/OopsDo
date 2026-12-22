param(
    [Parameter(Mandatory = $true)]
    [string]$Version,

    [ValidateSet("x64", "arm64")]
    [string]$Arch = "x64",

    [string]$ExePath = "build\bin\PinTodo.exe",
    [string]$IdentityName = "PinTodo.DesktopWidget",
    [string]$Publisher = "CN=PinTodo",
    [string]$PublisherDisplay = "PinTodo",
    [string]$OutDir = "build\msix"
)

$ErrorActionPreference = "Stop"

# MSIX requires 4-part version (Major.Minor.Build.Revision)
$cleanVer = $Version.TrimStart("v", "V")
$parts = $cleanVer.Split(".")
while ($parts.Count -lt 4) { $parts += "0" }
$msixVersion = ($parts[0..3] -join ".")

if (-not (Test-Path $ExePath)) {
    throw "Executable not found: $ExePath"
}

$staging = Join-Path $OutDir "staging-$Arch"
$assetsDir = Join-Path $staging "Assets"
if (Test-Path $staging) { Remove-Item -Recurse -Force $staging }
New-Item -ItemType Directory -Force -Path $assetsDir | Out-Null

Copy-Item $ExePath (Join-Path $staging "PinTodo.exe")

# Generate required MSIX PNG assets from build/appicon.png using System.Drawing
Add-Type -AssemblyName System.Drawing
$srcIcon = [System.Drawing.Image]::FromFile((Resolve-Path "build\appicon.png"))

function Save-ResizedPng([System.Drawing.Image]$img, [int]$w, [int]$h, [string]$dest) {
    $bmp = New-Object System.Drawing.Bitmap($w, $h)
    $g = [System.Drawing.Graphics]::FromImage($bmp)
    $g.InterpolationMode = [System.Drawing.Drawing2D.InterpolationMode]::HighQualityBicubic
    $g.Clear([System.Drawing.Color]::Transparent)
    $size = [Math]::Min($w, $h)
    $x = [int](($w - $size) / 2)
    $y = [int](($h - $size) / 2)
    $g.DrawImage($img, $x, $y, $size, $size)
    $g.Dispose()
    $bmp.Save($dest, [System.Drawing.Imaging.ImageFormat]::Png)
    $bmp.Dispose()
}

Save-ResizedPng $srcIcon 50  50  (Join-Path $assetsDir "StoreLogo.png")
Save-ResizedPng $srcIcon 44  44  (Join-Path $assetsDir "Square44x44Logo.png")
Save-ResizedPng $srcIcon 150 150 (Join-Path $assetsDir "Square150x150Logo.png")
Save-ResizedPng $srcIcon 310 150 (Join-Path $assetsDir "Wide310x150Logo.png")
$srcIcon.Dispose()

$manifestTmpl = Get-Content -Raw "packaging\msix\AppxManifest.xml.tmpl"
$manifest = $manifestTmpl `
    -replace "__MSIX_IDENTITY_NAME__", $IdentityName `
    -replace "__MSIX_PUBLISHER__", $Publisher `
    -replace "__MSIX_PUBLISHER_DISPLAY__", $PublisherDisplay `
    -replace "__MSIX_VERSION__", $msixVersion `
    -replace "__MSIX_ARCH__", $Arch

$manifestPath = Join-Path $staging "AppxManifest.xml"
[System.IO.File]::WriteAllText($manifestPath, $manifest, [System.Text.UTF8Encoding]::new($false))

# Locate makeappx.exe from installed Windows 10/11 SDK
$sdkBins = Get-ChildItem "C:\Program Files (x86)\Windows Kits\10\bin\*\x64\makeappx.exe" -ErrorAction SilentlyContinue |
    Sort-Object FullName -Descending
if (-not $sdkBins) {
    throw "makeappx.exe not found in Windows Kits 10 SDK."
}
$makeappx = $sdkBins[0].FullName

$outMsix = Join-Path $OutDir "PinTodo-$cleanVer-$Arch.msix"
if (Test-Path $outMsix) { Remove-Item -Force $outMsix }

Write-Host "==> Packing MSIX ($Arch) with $makeappx..."
& $makeappx pack /d $staging /p $outMsix /o
if ($LASTEXITCODE -ne 0) {
    throw "makeappx pack failed with exit code $LASTEXITCODE"
}

Write-Host "MSIX package ready: $outMsix"
