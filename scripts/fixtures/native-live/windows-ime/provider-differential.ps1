param(
    [Parameter(Mandatory)]
    [string]$Module,

    [Parameter(Mandatory)]
    [string]$Evidence,

    [Parameter(Mandatory)]
    [ValidateSet('client-event', 'fragment-only', 'msaa-bridge', 'msaa-forward')]
    [string]$Mode
)

$ErrorActionPreference = 'Stop'
$mygo = 'github.com/egoist/mygo'
$version = 'v1.0.0-beta.2'
$downloadOutput = go mod download -json "$mygo@$version"
if ($LASTEXITCODE) { throw 'The published MyGO module failed to download' }
$download = $downloadOutput | ConvertFrom-Json
if ($download.Path -ne $mygo -or $download.Version -ne $version -or
    -not $download.Sum -or -not $download.Dir) {
    throw 'Go did not return the published MyGO module identity'
}

$copy = Join-Path $Evidence 'mygo-provider-probe'
Copy-Item -LiteralPath $download.Dir -Destination $copy -Recurse
$provider = Join-Path $copy 'internal/windows/surface_access.go'
$beforeHash = (Get-FileHash -LiteralPath $provider -Algorithm SHA256).Hash
$expectedHash = '15D2CDCFF749BAC7FAE3718A1C93A1EADC46FBE1439A36BC5D73BB346DC2DC48'
if ($beforeHash -ne $expectedHash) { throw 'The fixture resolved a different Windows provider source' }
[IO.File]::SetAttributes($provider, [IO.FileAttributes]::Normal)

$before = @'
			procUiaRaiseAutomationEvent.Call(e.ptr(ifaceSimple), uiaFocusChangedEvent)
			// Clients that follow the focus through WinEvents, as those of
			// System.Windows.Automation, then ask the window for it.
			procNotifyWinEvent.Call(eventObjectFocus, t.s.hwnd, uintptr(objidClient&0xffffffff), 0)
'@
$after = @'
			uiaResult, _, _ := procUiaRaiseAutomationEvent.Call(e.ptr(ifaceSimple), uiaFocusChangedEvent)
			const probeClientWinEvent = PROBE_CLIENT_WIN_EVENT
			if probeClientWinEvent {
				procNotifyWinEvent.Call(eventObjectFocus, t.s.hwnd, uintptr(objidClient&0xffffffff), 0)
			}
			fmt.Fprintf(os.Stderr, "narrator-provider-focus label=%q uia_hresult=0x%08x client_win_event_called=%t\n",
				e.n.Label, uint32(uiaResult), probeClientWinEvent)
'@
$source = [IO.File]::ReadAllText($provider)
$before = $before.Replace([string][char]13, '')
$after = $after.Replace([string][char]13, '')
if ([regex]::Matches($source, [regex]::Escape($before)).Count -ne 1) {
    throw 'The exact MyGO focus-notification code was not found once'
}
$line = [char]10
$tab = [char]9
$clientEvent = ($Mode -ne 'fragment-only').ToString().ToLowerInvariant()
$source = $source.Replace("import ($line", ('import (' + $line + $tab + '"fmt"' + $line + $tab + '"os"' + $line))
$source = $source.Replace($before, $after.Replace('PROBE_CLIENT_WIN_EVENT', $clientEvent))
if ($Mode -in @('msaa-bridge', 'msaa-forward')) {
    $root = $tab + 'root := s.accessRoot()' + $line
    $answer = $root + $tab + 'r, _, _ := procUiaReturnRawElementProvider.Call(s.hwnd, wp, lp, root.ptr(ifaceSimple))'
    if ([regex]::Matches($source, [regex]::Escape($answer)).Count -ne 1) {
        throw 'The exact MyGO WM_GETOBJECT provider dispatch was not found once'
    }
    $dispatch = $root + $tab + 'if int32(uint32(lp)) == objidClient {' + $line +
        $tab + $tab + 'return probeMSAAClient(root, wp)' + $line + $tab + '}' + $line
    $source = $source.Replace($answer, $dispatch + $answer.Substring($root.Length))
    $bridge = Join-Path (Split-Path -Parent $provider) 'narrator_msaa_probe.go'
    Copy-Item -LiteralPath (Join-Path $PSScriptRoot 'provider-msaa-bridge.go.txt') -Destination $bridge
    gofmt -w $bridge
    if ($LASTEXITCODE) { throw 'The MSAA bridge probe did not parse' }
}
if ($Mode -eq 'msaa-forward') {
    $window = Join-Path (Split-Path -Parent $provider) 'window.go'
    $windowHash = (Get-FileHash -LiteralPath $window -Algorithm SHA256).Hash
    if ($windowHash -ne '179097C8F0D1E8E5B7F7596B954D54BE39CB01BBD1710B362013FF721A88E871') {
        throw 'The fixture resolved a different MyGO window dispatcher'
    }
    $windowSource = [IO.File]::ReadAllText($window)
    $entry = 'func (w *window) message(m uint32, wp, lp uintptr) (uintptr, bool) {' + $line
    if ([regex]::Matches($windowSource, [regex]::Escape($entry)).Count -ne 1) {
        throw 'The exact MyGO window dispatcher entry was not found once'
    }
    $dispatch = $entry + $tab + 'if m == wmGetObject && int32(uint32(lp)) == objidClient {' + $line +
        $tab + $tab + 'if r, ok := probeOuterMSAAClient(w, wp); ok {' + $line +
        $tab + $tab + $tab + 'return r, true' + $line +
        $tab + $tab + '}' + $line + $tab + '}' + $line
    [IO.File]::SetAttributes($window, [IO.FileAttributes]::Normal)
    [IO.File]::WriteAllText($window, $windowSource.Replace($entry, $dispatch))
    $forward = Join-Path (Split-Path -Parent $provider) 'narrator_msaa_forward_probe.go'
    Copy-Item -LiteralPath (Join-Path $PSScriptRoot 'provider-msaa-forward.go.txt') -Destination $forward
    gofmt -w $window $forward
    if ($LASTEXITCODE) { throw 'The MSAA forwarding probe did not parse' }
}
[IO.File]::WriteAllText($provider, $source)
gofmt -w $provider
if ($LASTEXITCODE) { throw 'The instrumented Windows provider did not parse' }

go mod edit -modfile $Module "-replace=$mygo=$copy"
if ($LASTEXITCODE) { throw 'The experimental module file could not use the local SDK copy' }

[ordered]@{
    mode = $Mode
    upstream_module = $download.Path
    upstream_version = $download.Version
    upstream_sum = $download.Sum
    upstream_provider_sha256 = $beforeHash
    instrumented_provider_sha256 = (Get-FileHash -LiteralPath $provider -Algorithm SHA256).Hash
    msaa_bridge_sha256 = if ($bridge) { (Get-FileHash -LiteralPath $bridge -Algorithm SHA256).Hash }
    upstream_window_sha256 = $windowHash
    instrumented_window_sha256 = if ($window) { (Get-FileHash -LiteralPath $window -Algorithm SHA256).Hash }
    msaa_forward_sha256 = if ($forward) { (Get-FileHash -LiteralPath $forward -Algorithm SHA256).Hash }
} | ConvertTo-Json | Set-Content -LiteralPath (Join-Path $Evidence 'provider-conditions.json')
