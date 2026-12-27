# Live Native input and accessibility

## Current and historical evidence

The optional Windows Narrator profile in [Verify](../.github/workflows/verify.yml)
builds the [fixture](../scripts/fixtures/native-live/windows-ime) with its published
module pins. It checks the linked Native version against the release manifest
and MyGo against the core module. Run it after publication. Read the uploaded
speech history before making a claim about a new OS or toolkit. The following
reports describe the versions in their headings.

## Published v0.10.0 with MyGo v1.0.0-beta.17

The fixture linked both published modules without local replacements. Both
machines confirmed the global keyboard focus of the edit, the Deziro button
and the bare MyGo button. The speech checks looked for the exact edit and
button labels in the operating system's Speech Recap.

| Hosted desktop | First run | Follow-up with focus settling time |
| --- | --- | --- |
| Windows 11 Enterprise ARM64, build 26200 | [The stock window did not activate](https://github.com/qiyuanhuakai/deziro-ui/actions/runs/52062969547). | [All four control labels were present](https://github.com/qiyuanhuakai/deziro-ui/actions/runs/52064017999), including the bare MyGo and stock WinForms comparisons. |
| Windows Server 2025 x64 | [Only the window title was found](https://github.com/qiyuanhuakai/deziro-ui/actions/runs/52062829200). | [The title and stock button were present](https://github.com/qiyuanhuakai/deziro-ui/actions/runs/52064023676). The Native edit and both Native buttons were absent. |

The follow-up waited for the owned reference window to gain foreground.
It requested the current item before and after synchronizing the reader
cursor using [Microsoft's Narrator commands](https://support.microsoft.com/en-us/accessibility/windows/narrator/appendix-b-narrator-keyboard-commands-and-touch-gestures).
The two required labels stayed the same. The intermediate
[ARM64 check](https://github.com/qiyuanhuakai/deziro-ui/actions/runs/52063527002)
found the edit, but neither Native button. One successful session does not
establish consistent speech. Narrator button announcements remain experimental.
These records refer to the published module, independent of subsequent work
on local palette bindings.

## Windows x64 System-mode preedit in v0.10.2

The 0.10.2 candidate was built from the local Native checkout with MyGo
v1.0.0-beta.17. A Windows Chinese IME composed `ni` between `a` and `b`
in a focused search field. The fixture changed only its window palette
under `dui.System`. In each direction the original UI Automation element
retained focus, the editor still reported composition, and the value
remained `ab` until Space committed `a你b`. Both the model and UI Automation
reported this value. The sibling field retained its text. One run lost
foreground ownership and stopped before sending more keys. A fresh
dark-to-light run passed. The keyboard layout identifies Simplified Chinese.
It does not identify the active input provider.

To repeat against the pinned modules, use a Windows desktop with a Chinese
Pinyin IME in Chinese mode and 你 as the first candidate for ni. Run each
direction separately. The driver briefly takes focus and aborts on focus
loss. It never changes the desktop's color settings.

```powershell
$fixture = Join-Path (Get-Location) 'scripts/fixtures/native-live/windows-ime'
$evidence = Join-Path $env:TEMP ('deziro-system-ime-' + [Guid]::NewGuid().ToString('N'))
Copy-Item -LiteralPath $fixture -Destination $evidence -Recurse
Push-Location -LiteralPath $evidence
try {
  $env:GOWORK = 'off'
  go build -mod=readonly -o probe.exe .
  if ($LASTEXITCODE) { throw 'Build failed' }
  foreach ($direction in 'light-dark','dark-light') {
    pwsh -NoProfile -STA -File ./acceptance.ps1 -FixtureDirectory $evidence -Direction $direction
    if ($LASTEXITCODE) { throw "Input check failed for $direction" }
  }
} finally {
  Pop-Location
}
```

The default driver case retains the original plain MyGo palette, sibling
and dialog focus checks. The automated software tests separately use
`Tester.SetDark` and verify the marked range, selection and client identity.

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

The stock WinForms comparison used the same Narrator session. The reader's
Speech Recap contained **Windows standard action** and the Native fixture
title. The WinForms button's owned child window held native keyboard focus
and exposed the MSAA PushButton role. Both MyGO controls, **Open
confirmation** and a bare `ui.ButtonBase` named **Reference action**, held
global UI Automation keyboard focus after Tab. Both exposed `ControlType.Button`
and delivered one independently observed UI Automation FocusChanged event.
Neither label appeared in the recap. **Composition target** was absent in
this comparison. The earlier runs retain independent evidence of its speech.
[Hosted comparison and JSON receipts](https://github.com/qiyuanhuakai/deziro-ui/actions/runs/47984979876)

Reliable Narrator announcements for virtual MyGO buttons remain open. The
shared Windows provider raises UI Automation focus for the focused fragment,
then emits a WinEvent for the window's client object. It also answers
`WM_GETOBJECT` through the root provider. How Narrator resolves the focused
fragment across these paths remains to be verified. The helper records the
reader's actual recap and the independent focus events for that investigation.
[MyGO Windows provider](https://github.com/egoist/mygo/blob/v1.0.0-beta.2/internal/windows/surface_access.go)

An isolated follow-up built two temporary copies of MyGO `v1.0.0-beta.2`
against published Native `v0.6.2` on Windows Server 2025 x64. The copies
differed only in whether the provider sent the client WinEvent after the
fragment's UI Automation notification. The provider trace recorded that
difference. Both copies returned `S_OK` for both button notifications, and
the independent listener received one focus event per button in each run.

The speech comparison was inconclusive. Neither recap contained the Native
button labels or the stock WinForms button label, although the WinForms button
held native keyboard focus in both jobs. Only the fragment-only run recapped
the fixture title. The earlier title, edit and stock-button speech receipts
above remain independent evidence. The experimental change stayed in the
isolated fixture, with no product patch or dependency change.
[Differential workflow and receipts](https://github.com/qiyuanhuakai/deziro-ui/actions/runs/47989930410)

A Windows Server 2025 x64 comparison bracketed the Native fixture with two
distinct WinForms child-window buttons and included an owned WPF button
with no native window handle. The WPF button exposed Invoke and had the
same runtime ID as the globally focused control. Narrator spoke all three
stock labels. The independent witness saw a focus change for each Native
button, and UI Automation confirmed all three Native focus targets.
Narrator omitted the Native edit and both button labels in that session.
The fixture linked published Native `v0.6.2` and MyGO `v1.0.0-beta.2`
without replacements. The result isolates speech on the Native provider
from zero window handles and the reader's ability to speak during the
session.
[Qualified comparison](https://github.com/qiyuanhuakai/deziro-ui/actions/runs/48009374804) ·
[Focus, speech and build receipts](https://github.com/qiyuanhuakai/deziro-ui/actions/runs/48009374804/artifacts/16144437543)

The fragment-only follow-up passed all stock speech controls. It recapped
the Native title and edit label. Both Native buttons remained silent even
though the provider returned success for both focus notifications and the
globally focused runtime IDs matched. The client-event arm missed its
final WinForms speech control and was inconclusive. Fragment-only
delivery alone did not satisfy the button speech check.
[Provider comparison](https://github.com/qiyuanhuakai/deziro-ui/actions/runs/48010213885)

Another isolated build used the Windows-provided IAccessible wrapper for
the client-object request. It returned a successfully marshaled client
object and still delivered the UI Automation focus events. All three stock
labels were spoken, while the recap omitted the Native edit and both
buttons. The bridge alone did not satisfy the speech check.
[MSAA bridge run](https://github.com/qiyuanhuakai/deziro-ui/actions/runs/48011460211) ·
[Provider and speech receipts](https://github.com/qiyuanhuakai/deziro-ui/actions/runs/48011460211/artifacts/16146251538) ·
[Windows client-object contract](https://learn.microsoft.com/windows/win32/winauto/handling-the-wm-getobject-message)

The next probe compared the owned stock WPF button and the two Native
buttons while each had global UI Automation focus. All reported their
label, enabled and focusable state, visibility, and availability of
Invoke and legacy patterns. The WPF top-level window reported the named
push button as its MSAA focus. The Native top-level window reported an
unnamed window. Both Native button providers were under a separate
owned surface HWND in the UI Automation tree. The final WinForms speech
control was absent, so the run supplies property evidence and an
inconclusive speech comparison.
[Owned button semantics](https://github.com/qiyuanhuakai/deziro-ui/actions/runs/48013002957) ·
[Captured provider and focus properties](https://github.com/qiyuanhuakai/deziro-ui/actions/runs/48013002957/artifacts/16146388580)

The bridge build also queried the exact owned surface HWND as a separate
MSAA object. On that surface, MSAA returned the focused Native button's
name and push-button role for both controls. The foreground top-level
window still returned the unnamed window object. That run missed its
final stock speech control. It confirmed the focus identity across the
two window boundaries and left speech acceptance open.
[Owned surface comparison](https://github.com/qiyuanhuakai/deziro-ui/actions/runs/48014013174) ·
[Surface and top-level focus receipt](https://github.com/qiyuanhuakai/deziro-ui/actions/runs/48014013174/artifacts/16145868729)

A test-only build forwarded the top-level client-object request to the
owned surface. Both HWNDs then returned the exact named push button for
each of the two focused Native controls, and the global UI Automation
focus still matched. The final WinForms label was absent from Speech Recap.
This shows that the forwarding changed MSAA focus resolution. Speech
acceptance remains inconclusive for that run.
[Forwarding comparison](https://github.com/qiyuanhuakai/deziro-ui/actions/runs/48015931209) ·
[Forwarding and focus receipt](https://github.com/qiyuanhuakai/deziro-ui/actions/runs/48015931209/artifacts/16148390681)

With time for the final control to finish before opening Speech Recap, the
same forwarding build again exposed both names and roles through both
HWNDs. All three stock comparison labels were spoken. Narrator omitted
the edit and both Native buttons. This rules out top-level MSAA focus
resolution as a sufficient change for the observed speech failure.
[Qualified speech comparison](https://github.com/qiyuanhuakai/deziro-ui/actions/runs/48016788345) ·
[Speech and forwarding receipt](https://github.com/qiyuanhuakai/deziro-ui/actions/runs/48016788345/artifacts/16148627080)

Linux verification includes real GTK preedit and AT-SPI on X11, visible IBus
Pinyin candidates on pure Wayland Sway, and spoken Orca output from pure
GNOME Wayland. [Linux Native acceptance record](native-linux-acceptance.md)
