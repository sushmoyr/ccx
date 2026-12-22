# Installs the latest ccx release for Windows.
# Set CCX_INSTALL_DIR to change the target folder (default: ~\.local\bin).
& {
    $ErrorActionPreference = 'Stop'
    $ProgressPreference = 'SilentlyContinue'

    $dir = if ($env:CCX_INSTALL_DIR) { $env:CCX_INSTALL_DIR } else { Join-Path $HOME '.local\bin' }
    $arch = if ($env:PROCESSOR_ARCHITECTURE -eq 'ARM64') { 'arm64' } else { 'amd64' }
    $asset = "ccx_windows_$arch.exe"
    $base = 'https://github.com/sushmoyr/ccx/releases/latest/download'

    $tmp = Join-Path ([IO.Path]::GetTempPath()) ([guid]::NewGuid())
    New-Item -ItemType Directory $tmp | Out-Null
    try {
        Invoke-WebRequest -UseBasicParsing "$base/$asset" -OutFile "$tmp\$asset"
        Invoke-WebRequest -UseBasicParsing "$base/checksums.txt" -OutFile "$tmp\checksums.txt"
        $hash = (Get-FileHash "$tmp\$asset" -Algorithm SHA256).Hash.ToLower()
        if ((Get-Content "$tmp\checksums.txt") -notcontains "$hash  $asset") { throw 'checksum mismatch' }
        New-Item -ItemType Directory -Force $dir | Out-Null
        Copy-Item "$tmp\$asset" (Join-Path $dir 'ccx.exe') -Force
    } finally {
        Remove-Item $tmp -Recurse -Force
    }

    Write-Host "Installed $(Join-Path $dir 'ccx.exe')"
    if (($env:PATH -split ';').TrimEnd('\') -notcontains $dir.TrimEnd('\')) {
        Write-Host "$dir is not in your PATH. Add it under Settings > System > About > Advanced system settings > Environment Variables."
    }
}
