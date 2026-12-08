# Live Native input and accessibility

## Windows x64 with Deziro UI v0.6.1

The Windows fixture uses the published MIT Native module and resolves MyGO
`v1.0.0-beta.2`. It opens its own window with two input scopes. It requires an
interactive Windows session with Microsoft Pinyin in Chinese mode. The test
identifies the fixture by both window title and process before sending input.

From the library checkout, build it in a temporary directory and launch the
driver with Windows PowerShell. The temporary directory keeps the native
binary and UI Automation evidence together.

```powershell
$fixture = Join-Path (Get-Location) 'scripts/fixtures/native-live/windows-ime'
$evidence = Join-Path $env:TEMP ('deziro-windows-ime-' + [Guid]::NewGuid().ToString('N'))
Copy-Item -LiteralPath $fixture -Destination $evidence -Recurse
Push-Location -LiteralPath $evidence
try {
  $env:GOWORK = 'off'
  go build -mod=readonly -o probe.exe .
  if ($LASTEXITCODE -ne 0) { throw 'The input fixture could not be built' }
  powershell -NoProfile -STA -File ./acceptance.ps1 -FixtureDirectory $evidence
  if ($LASTEXITCODE -ne 0) { throw 'The input acceptance failed' }
} finally {
  Pop-Location
}
```

On 2026-12-07, Microsoft Pinyin composed `nihao` without an early commit.
A programmatic change to the input's enclosing theme took effect during
preedit and left keyboard focus in the field. Space committed `你好` to
both the application signal and the UI Automation Value pattern. The sibling
input kept its text. Tab and Enter opened the dialog, Cancel took focus, and
Escape restored the same UI Automation runtime ID that opened the dialog.

This run covers the Windows Native provider, real IME composition, and focus
round-trip. The [WebView2 acceptance record](webview2-live-acceptance.md) covers
the same composition flow with the published React package.

## Built-in Narrator on Windows Server 2025 x64

The isolated [`windows-narrator` verification](https://github.com/qiyuanhuakai/deziro-ui/actions/runs/47980633875)
built the fixture against the published Native `v0.6.2` module. Microsoft's
Narrator process owned the Speech Recap window. Its recap contained the
fixture window title and the spoken **Composition target** edit label.
The [physical Tab follow-up](https://github.com/qiyuanhuakai/deziro-ui/actions/runs/47981666807)
also confirmed both controls' exact global UI Automation focused runtime IDs.
The **Open confirmation** button label again did not appear. The Windows 11
ARM64 runs did not reach speech capture.

The [Linux Native acceptance record](native-linux-acceptance.md) covers actual
GTK preedit and AT-SPI on isolated X11 and Sway sessions.
