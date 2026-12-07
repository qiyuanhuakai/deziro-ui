# Windows WebView2 input and accessibility

The [live fixture](../scripts/fixtures/native-live/windows-webview2) builds
the published Deziro UI React `v0.6.1` archive and opens it in the installed
WebView2 runtime via MyGO `v1.0.0-beta.2`. The fixture uses a temporary
WebView2 profile and a server bound to loopback. The driver checks the
window owner before sending Windows keyboard input.

Run in an interactive Windows x64 session with Microsoft Pinyin in Chinese
mode, Go 1.27.3, Node, and the WebView2 Evergreen runtime. Leave the fixture
in the foreground until it closes. From the library checkout, run

```powershell
$fixture = Join-Path (Get-Location) 'scripts/fixtures/native-live/windows-webview2'
$evidence = Join-Path $env:TEMP ('deziro-webview2-' + [Guid]::NewGuid().ToString('N'))
Copy-Item -LiteralPath $fixture -Destination $evidence -Recurse
Push-Location -LiteralPath $evidence
try {
    npm ci --no-audit --no-fund
    if ($LASTEXITCODE -ne 0) { throw 'The published React consumer could not install' }
    npm run build
    if ($LASTEXITCODE -ne 0) { throw 'The React fixture could not be built' }
    $env:GOWORK = 'off'
    go build -mod=readonly -o fixture.exe .
    if ($LASTEXITCODE -ne 0) { throw 'The WebView2 host could not be built' }
    powershell -NoProfile -STA -File ./acceptance.ps1
    if ($LASTEXITCODE -ne 0) { throw 'The WebView2 input acceptance failed' }
} finally {
    Pop-Location
}
```

On 2026-12-07, WebView2 runtime 158 processed Microsoft Pinyin input from
Windows key events.
The input produced the preedit `ni'hao`, switched its enclosing theme from
light to dark with composition and focus intact, and committed `你好` on
Space. The unchanged sibling input and the committed value were verified
through UI Automation. The modal focused Cancel, and Escape restored the
opener's runtime ID. UI Automation exposed a slider range from 10 to 80
with a value that changed from 40 to 41 on Right Arrow, and the selected tab
reported its `Section tabs` selection container.

The driver writes `events.jsonl` and `uia.json` to the fixture directory.
This acceptance covers the standalone WebView2 library consumer and its
UI Automation tree. DezirClip Tauri window acceptance and Windows
screen-reader output have separate evidence requirements.
