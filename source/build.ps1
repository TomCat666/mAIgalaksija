param([string]$Go = 'go')
$ErrorActionPreference = 'Stop'
Push-Location $PSScriptRoot
try {
    & $Go build -trimpath -ldflags '-H=windowsgui' -o ../mAIgalaksija.exe ./cmd/windows
    if ($LASTEXITCODE) {throw 'Native build failed'}
    $oldOS = $env:GOOS; $oldArch = $env:GOARCH
    try {
        $env:GOOS = 'js'; $env:GOARCH = 'wasm'
        & $Go build -trimpath -o ../browser/galaksija.wasm ./cmd/web
        if ($LASTEXITCODE) {throw 'WASM build failed'}
    } finally { $env:GOOS = $oldOS; $env:GOARCH = $oldArch }
    $goRoot = & $Go env GOROOT
    $wasmRuntime = Join-Path $goRoot 'lib/wasm/wasm_exec.js'
    if (!(Test-Path $wasmRuntime)) {$wasmRuntime = Join-Path $goRoot 'misc/wasm/wasm_exec.js'}
    Copy-Item $wasmRuntime ../browser/wasm_exec.js -Force
    Copy-Item (Join-Path $goRoot 'LICENSE') ../browser/LICENSE-Go.txt -Force
    Copy-Item browser/index.html ../browser/index.html -Force
    Copy-Item ../LICENSE ../browser/LICENSE.txt -Force
    if (Test-Path ../docs) { Copy-Item ../browser/* ../docs -Force }
    $html = Get-Content browser/index.html -Raw
    $runtime = Get-Content $wasmRuntime -Raw
    $wasm = [Convert]::ToBase64String([IO.File]::ReadAllBytes((Resolve-Path ../browser/galaksija.wasm)))
    $tapes = [ordered]@{}
    Get-ChildItem ../browser -File -Filter '*.gtp' | Sort-Object Name | ForEach-Object {$tapes[$_.Name] = [Convert]::ToBase64String([IO.File]::ReadAllBytes($_.FullName))}
    $tapeJson = $tapes | ConvertTo-Json -Compress
    $html = $html.Replace('<script src="wasm_exec.js"></script>', "<script>$runtime</script><script>const embeddedWasm='$wasm',embeddedTapes=$tapeJson;const decode64=s=>Uint8Array.from(atob(s),c=>c.charCodeAt(0));</script>")
    $html = $html.Replace('async function getTape(name){let r=await fetch(encodeURIComponent(name),{cache:''no-cache''});if(!r.ok)throw Error("Tape unavailable");return new Uint8Array(await r.arrayBuffer())}', 'async function getTape(name){if(!embeddedTapes[name])throw Error("Tape unavailable");return decode64(embeddedTapes[name])}')
    $html = $html.Replace('href="LICENSE.txt"', 'href="https://github.com/TomCat666/mAIgalaksija/blob/main/LICENSE"')
    $html = $html.Replace("let go=new Go(),r=await fetch('galaksija.wasm');if(!r.ok)throw Error('WASM unavailable');let w=await WebAssembly.instantiate(await r.arrayBuffer(),go.importObject)", "let go=new Go(),w=await WebAssembly.instantiate(decode64(embeddedWasm),go.importObject)")
    [IO.File]::WriteAllText((Join-Path (Resolve-Path ..) 'mAIgalaksija.html'), $html, [Text.UTF8Encoding]::new($false))
} finally { Pop-Location }
