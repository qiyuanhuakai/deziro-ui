param(
    [Parameter(Mandatory)]
    [string]$Module,

    [Parameter(Mandatory)]
    [string]$Evidence,

    [Parameter(Mandatory)]
    [ValidateSet('client-event', 'fragment-only')]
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
$clientEvent = ($Mode -eq 'client-event').ToString().ToLowerInvariant()
$source = $source.Replace("import ($line", ('import (' + $line + $tab + '"fmt"' + $line + $tab + '"os"' + $line))
$source = $source.Replace($before, $after.Replace('PROBE_CLIENT_WIN_EVENT', $clientEvent))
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
} | ConvertTo-Json | Set-Content -LiteralPath (Join-Path $Evidence 'provider-conditions.json')
