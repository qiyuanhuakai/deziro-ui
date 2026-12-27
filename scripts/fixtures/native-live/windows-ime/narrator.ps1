param(
    [Parameter(Mandatory)]
    [string]$FixtureDirectory
)

$ErrorActionPreference = 'Stop'
if ($env:GITHUB_ACTIONS -ne 'true' -or $env:RUNNER_ENVIRONMENT -ne 'github-hosted' -or
    $env:RUNNER_OS -ne 'Windows' -or $env:RUNNER_ARCH -notin @('ARM64', 'X64') -or
    -not [Environment]::UserInteractive -or
    (Get-Process -Id $PID).SessionId -eq 0) {
    throw 'Speech acceptance requires a disposable interactive GitHub-hosted Windows runner'
}

$directory = (Resolve-Path -LiteralPath $FixtureDirectory).Path
$systemNarrator = Join-Path $env:WINDIR 'System32\Narrator.exe'
if (-not (Test-Path -LiteralPath $systemNarrator -PathType Leaf)) { throw 'Windows Narrator is unavailable' }
if (Get-Process -Name Narrator -ErrorAction SilentlyContinue) { throw 'Narrator is already running' }

Add-Type -AssemblyName UIAutomationClient, UIAutomationTypes, WindowsBase, Accessibility
$referenceAssemblies = @(
    [System.Windows.Automation.AutomationElement].Assembly.Location
    [System.Windows.Automation.AutomationEventArgs].Assembly.Location
    [System.Windows.Rect].Assembly.Location
    [Diagnostics.Process].Assembly.Location
    [Linq.Enumerable].Assembly.Location
    [Accessibility.IAccessible].Assembly.Location
)
Add-Type -ReferencedAssemblies $referenceAssemblies -TypeDefinition @'
using System;
using System.Collections.Concurrent;
using System.Text;
using System.Runtime.InteropServices;
using System.Windows.Automation;

public sealed class NarratorFocusWitness : IDisposable {
    private readonly int processId;
    private readonly ConcurrentDictionary<string, int> events = new ConcurrentDictionary<string, int>(StringComparer.Ordinal);
    private readonly AutomationFocusChangedEventHandler handler;

    public NarratorFocusWitness(int processId, string[] labels) {
        this.processId = processId;
        foreach (string label in labels) events.TryAdd(label, 0);
        handler = OnFocus;
        Automation.AddAutomationFocusChangedEventHandler(handler);
    }

    private void OnFocus(object sender, AutomationFocusChangedEventArgs args) {
        var item = sender as AutomationElement;
        if (item == null) return;
        try {
            var state = item.Current;
            if (state.ProcessId != processId || String.IsNullOrEmpty(state.Name) || !events.ContainsKey(state.Name)) return;
            events.AddOrUpdate(state.Name, 1, (label, count) => count + 1);
        } catch (ElementNotAvailableException) {
            // A window can retire its prior accessible element before the observer runs.
        }
    }

    public int Count(string label) { return events[label]; }
    public void Dispose() { Automation.RemoveAutomationFocusChangedEventHandler(handler); }
}

public static class NarratorKeys {
    [DllImport("user32.dll")] public static extern IntPtr GetForegroundWindow();
    [DllImport("user32.dll")] public static extern bool SetForegroundWindow(IntPtr hwnd);
    [DllImport("user32.dll")] public static extern bool ShowWindowAsync(IntPtr hwnd, int command);
    [DllImport("user32.dll")] private static extern uint GetWindowThreadProcessId(IntPtr hwnd, out uint pid);
    [DllImport("user32.dll", CharSet = CharSet.Unicode)] private static extern int GetWindowText(IntPtr hwnd, StringBuilder title, int capacity);
    [DllImport("user32.dll", CharSet = CharSet.Unicode)] private static extern IntPtr FindWindowEx(IntPtr parent, IntPtr after, string className, string title);
    [DllImport("user32.dll")] private static extern bool GetGUIThreadInfo(uint thread, ref GuiThreadInfo info);
    [DllImport("oleacc.dll")] private static extern int AccessibleObjectFromWindow(IntPtr hwnd, uint objectId, ref Guid iid, [MarshalAs(UnmanagedType.Interface)] out Accessibility.IAccessible item);
    [StructLayout(LayoutKind.Sequential)] private struct Rect { public int Left, Top, Right, Bottom; }
    [StructLayout(LayoutKind.Sequential)] private struct Point { public int X, Y; }
    [StructLayout(LayoutKind.Sequential)] private struct GuiThreadInfo {
        public int Size;
        public uint Flags;
        public IntPtr Active, Focus, Capture, MenuOwner, MoveSize, Caret;
        public Rect CaretRect;
    }
    [DllImport("user32.dll")] private static extern bool GetWindowRect(IntPtr hwnd, out Rect rect);
    [DllImport("user32.dll")] private static extern bool SetWindowPos(IntPtr hwnd, IntPtr after, int x, int y, int w, int h, uint flags);
    [DllImport("user32.dll")] private static extern IntPtr WindowFromPoint(Point point);
    [DllImport("user32.dll")] private static extern IntPtr GetAncestor(IntPtr hwnd, uint flags);
    [DllImport("user32.dll")] private static extern bool SetCursorPos(int x, int y);
    [DllImport("user32.dll")] private static extern bool GetCursorPos(out Point point);
    [DllImport("user32.dll")] private static extern void mouse_event(uint flags, uint x, uint y, uint data, UIntPtr extra);
    private delegate bool EnumProc(IntPtr hwnd, IntPtr data);
    [DllImport("user32.dll")] private static extern bool EnumWindows(EnumProc callback, IntPtr data);
    [DllImport("user32.dll")] private static extern void keybd_event(byte key, byte scan, uint flags, UIntPtr extra);

    public static IntPtr FindFixtureWindow(uint processId, string titleSuffix) {
        IntPtr found = IntPtr.Zero;
        EnumWindows((hwnd, data) => {
            uint owner;
            GetWindowThreadProcessId(hwnd, out owner);
            if (owner != processId) return true;
            var title = new StringBuilder(256);
            GetWindowText(hwnd, title, title.Capacity);
            string name = title.ToString();
            if (!name.StartsWith("Deziro ", StringComparison.Ordinal) ||
                !name.EndsWith(titleSuffix, StringComparison.Ordinal)) return true;
            found = hwnd;
            return false;
        }, IntPtr.Zero);
        return found;
    }

    public static IntPtr FindStockButton(IntPtr parent, uint processId, string label) {
        var child = FindWindowEx(parent, IntPtr.Zero, null, label);
        uint owner;
        if (child == IntPtr.Zero || GetWindowThreadProcessId(child, out owner) == 0 || owner != processId) return IntPtr.Zero;
        return child;
    }

    public static bool OwnsNativeFocus(IntPtr parent, IntPtr child) {
        var info = new GuiThreadInfo { Size = Marshal.SizeOf(typeof(GuiThreadInfo)) };
        return GetForegroundWindow() == parent && GetGUIThreadInfo(0, ref info) && info.Focus == child;
    }

    public static bool HasLegacyPushButtonRole(IntPtr hwnd) {
        const uint ObjectIdClient = unchecked((uint)-4);
        const int RoleSystemPushButton = 0x2B;
        var iid = typeof(Accessibility.IAccessible).GUID;
        Accessibility.IAccessible item;
        if (AccessibleObjectFromWindow(hwnd, ObjectIdClient, ref iid, out item) != 0 || item == null) return false;
        try {
            var role = item.get_accRole(0);
            return role is int && (int)role == RoleSystemPushButton;
        } finally {
            Marshal.ReleaseComObject(item);
        }
    }

    public static bool ClickFixtureCaption(IntPtr hwnd, uint processId, string titleSuffix) {
        uint owner;
        GetWindowThreadProcessId(hwnd, out owner);
        if (owner != processId || hwnd != FindFixtureWindow(processId, titleSuffix)) return false;
        const uint KeepBoundsAndActivation = 0x53; // NOACTIVATE, SHOWWINDOW, NOMOVE, NOSIZE
        if (!SetWindowPos(hwnd, new IntPtr(-1), 0, 0, 0, 0, KeepBoundsAndActivation)) return false;
        try {
            Rect window;
            if (!GetWindowRect(hwnd, out window) || window.Right - window.Left < 180 || window.Bottom - window.Top < 50) return false;
            var caption = new Point { X = window.Left + 88, Y = window.Top + 18 };
            if (!SetCursorPos(caption.X, caption.Y)) return false;
            Point cursor;
            if (!GetCursorPos(out cursor) || cursor.X != caption.X || cursor.Y != caption.Y ||
                GetAncestor(WindowFromPoint(cursor), 2) != hwnd) return false;
            mouse_event(0x02, 0, 0, 0, UIntPtr.Zero);
            mouse_event(0x04, 0, 0, 0, UIntPtr.Zero);
            return true;
        } finally {
            SetWindowPos(hwnd, new IntPtr(-2), 0, 0, 0, 0, KeepBoundsAndActivation);
        }
    }

    public static void Chord(params byte[] keys) {
        for (int i = 0; i < keys.Length; ++i) Press(keys[i], false);
        for (int i = keys.Length - 1; i >= 0; --i) Press(keys[i], true);
    }

    private static void Press(byte key, bool release) {
        uint flags = release ? 2u : 0u;
        if (key == 0x2D || key == 0x5B) flags |= 1u;
        keybd_event(key, 0, flags, UIntPtr.Zero);
    }
}
'@

function Wait-For([scriptblock]$Condition, [string]$Failure, [int]$Seconds = 12) {
    $clock = [Diagnostics.Stopwatch]::StartNew()
    while ($clock.Elapsed.TotalSeconds -lt $Seconds) {
        try {
            $result = & $Condition
            if ($result) { return $result }
        } catch [Windows.Automation.ElementNotAvailableException] {
            # The owned native window may still be constructing its control tree.
        }
        Start-Sleep -Milliseconds 100
    }
    throw $Failure
}

function Owned-Windows([int]$ProcessId) {
    $filter = [Windows.Automation.PropertyCondition]::new(
        [Windows.Automation.AutomationElement]::ProcessIdProperty, $ProcessId)
    [Windows.Automation.AutomationElement]::RootElement.FindAll([Windows.Automation.TreeScope]::Children, $filter)
}

function Find-Control($Window, [string]$Label) {
    $filter = [Windows.Automation.PropertyCondition]::new(
        [Windows.Automation.AutomationElement]::NameProperty, $Label)
    $Window.FindFirst([Windows.Automation.TreeScope]::Descendants, $filter)
}

function Open-OwnedFixture($Process, [string]$TitleSuffix, [string]$Description) {
    $handle = Wait-For {
        $Process.Refresh()
        if ($Process.HasExited) { throw "The $Description fixture exited while opening its window" }
        $owned = [NarratorKeys]::FindFixtureWindow([uint32]$Process.Id, $TitleSuffix)
        if ($owned -ne [IntPtr]::Zero) { $owned }
    } "The owned $Description fixture window was not found"

    # ShowWindowAsync can return before the window has even been laid out.
    # Check for asynchronous activation on every retry. A caption click is
    # only a fallback for an owned window that still lacks foreground.
    [void][NarratorKeys]::ShowWindowAsync($handle, 5)
    Wait-For {
        if ($Process.HasExited -or [NarratorKeys]::FindFixtureWindow([uint32]$Process.Id, $TitleSuffix) -ne $handle) {
            throw "The $Description fixture changed while activating its window"
        }
        if ([NarratorKeys]::GetForegroundWindow() -eq $handle) { return $true }
        [void][NarratorKeys]::SetForegroundWindow($handle)
        if ([NarratorKeys]::GetForegroundWindow() -eq $handle) { return $true }
        [NarratorKeys]::ClickFixtureCaption($handle, [uint32]$Process.Id, $TitleSuffix)
    } "The owned $Description fixture did not become available for activation" | Out-Null
    Wait-For { [NarratorKeys]::GetForegroundWindow() -eq $handle } "The $Description fixture did not gain foreground" | Out-Null
    $window = [Windows.Automation.AutomationElement]::FromHandle($handle)
    if ($window.Current.ProcessId -ne $Process.Id) { throw "UI Automation returned a different $Description fixture owner" }
    return @{ handle = $handle; window = $window }
}

function Confirm-KeyboardFocus($Element, [IntPtr]$Handle, [string]$Label) {
    Wait-For {
        $focused = [Windows.Automation.AutomationElement]::FocusedElement
        $focused -and [NarratorKeys]::GetForegroundWindow() -eq $Handle -and $Element.Current.HasKeyboardFocus -and
            ($focused.GetRuntimeId() -join ',') -eq ($Element.GetRuntimeId() -join ',')
    } "Control '$Label' was not the global UI Automation keyboard focus" | Out-Null
    "Keyboard focus verified for '$Label'."
}

function Speak-FocusedControl {
    # Ask for the item while the cursor is still following keyboard
    # focus. A forced cursor sync can move away from a virtual child.
    # Give the focus event and the reader enough time for separate turns.
    Start-Sleep -Milliseconds 900
    [NarratorKeys]::Chord([byte[]]@(0x2D, 0x09))
    Start-Sleep -Milliseconds 2900
    # Also sample after syncing the reader to the system cursor.
    [NarratorKeys]::Chord([byte[]]@(0x2D, 0xDB))
    Start-Sleep -Milliseconds 200
    # Narrator+Tab reads the current item.
    [NarratorKeys]::Chord([byte[]]@(0x2D, 0x09))
    # Give the short label and its role time to finish before moving the focus again.
    Start-Sleep -Milliseconds 2900
}

function Read-Recap($Window, [int]$NarratorProcessId) {
    if ($Window.Current.ProcessId -ne $NarratorProcessId) { throw 'Speech Recap belongs to a different process' }
    $descendants = $Window.FindAll([Windows.Automation.TreeScope]::Descendants, [Windows.Automation.Condition]::TrueCondition)
    foreach ($element in $descendants) {
        if ($element.Current.ProcessId -ne $NarratorProcessId) { continue }
        $element.Current.Name
        $pattern = $null
        if ($element.TryGetCurrentPattern([Windows.Automation.TextPattern]::Pattern, [ref]$pattern)) {
            $pattern.DocumentRange.GetText(16000)
        }
        if ($element.TryGetCurrentPattern([Windows.Automation.ValuePattern]::Pattern, [ref]$pattern)) {
            $pattern.Current.Value
        }
    }
}

$narrator = $null
$fixture = $null
$standard = $null
$witness = $null
$labels = @('Composition target', 'Open confirmation', 'Reference action')
$focusChecks = [ordered]@{}
try {
    # Use the system shortcut so Windows launches its built-in UIAccess reader.
    [NarratorKeys]::Chord([byte[]]@(0x5B, 0x11, 0x0D))
    $narrator = Wait-For {
        Get-Process -Name Narrator -ErrorAction SilentlyContinue |
            Where-Object Path -eq $systemNarrator | Select-Object -First 1
    } 'The Windows Narrator process did not start'

    $env:DZC_IME_FIXTURE_CONTROL = Join-Path $directory 'control.txt'
    $env:DZC_NARRATOR_REFERENCE = '1'
    Set-Content -LiteralPath $env:DZC_IME_FIXTURE_CONTROL -Value ''
    $fixture = Start-Process -FilePath (Join-Path $directory 'probe.exe') -PassThru -WindowStyle Hidden `
        -RedirectStandardOutput (Join-Path $directory 'fixture.stdout') `
        -RedirectStandardError (Join-Path $directory 'fixture.stderr')
    $witness = [NarratorFocusWitness]::new($fixture.Id, [string[]]$labels)
    $owned = Open-OwnedFixture $fixture ' Windows IME Acceptance' 'Native'
    $handle = $owned.handle
    $window = $owned.window

    # A title announcement checks the real Narrator/recap path independently of the virtual controls.
    [NarratorKeys]::Chord([byte[]]@(0x2D, 0x54))
    Start-Sleep -Milliseconds 750

    foreach ($label in $labels) {
        $element = Wait-For { Find-Control $window $label } "Native control '$label' is missing"
        if ($label -eq 'Composition target') {
            $element.SetFocus()
        } else {
            if ([NarratorKeys]::GetForegroundWindow() -ne $handle) { throw 'The Native fixture lost foreground before Tab' }
            [NarratorKeys]::Chord([byte[]]@(0x09))
        }
        Confirm-KeyboardFocus $element $handle $label
        $focusChecks[$label] = [ordered]@{
            control_type = $element.Current.ControlType.ProgrammaticName
            content = $element.Current.IsContentElement
            control = $element.Current.IsControlElement
        }
        Speak-FocusedControl
    }

    $powershell = Join-Path $PSHOME 'powershell.exe'
    $referenceScript = Join-Path $PSScriptRoot 'narrator-reference.ps1'
    $standard = Start-Process -FilePath $powershell -PassThru -WindowStyle Hidden `
        -ArgumentList '-NoProfile', '-STA', '-File', ('"' + $referenceScript + '"')
    $reference = Open-OwnedFixture $standard ' Windows Narrator reference' 'stock WinForms'
    $stockLabel = 'Windows standard action'
    $buttonHandle = Wait-For {
        $child = [NarratorKeys]::FindStockButton($reference.handle, [uint32]$standard.Id, $stockLabel)
        if ($child -ne [IntPtr]::Zero) { $child }
    } 'The owned stock WinForms button window is missing'
    if (-not [NarratorKeys]::OwnsNativeFocus($reference.handle, $buttonHandle)) {
        [NarratorKeys]::Chord([byte[]]@(0x09))
    }
    Wait-For { [NarratorKeys]::OwnsNativeFocus($reference.handle, $buttonHandle) } `
        'The owned stock WinForms button did not receive native keyboard focus' | Out-Null
    $stock = [Windows.Automation.AutomationElement]::FromHandle($buttonHandle)
    $stockType = $stock.Current.ControlType.ProgrammaticName
    $legacyPushButton = [NarratorKeys]::HasLegacyPushButtonRole($buttonHandle)
    if ($stock.Current.ProcessId -ne $standard.Id -or ($stockType -ne 'ControlType.Button' -and -not $legacyPushButton)) {
        throw "The owned stock WinForms reference has no button role (UI Automation type: $stockType)"
    }
    $focusChecks[$stockLabel] = [ordered]@{
        control_type = $stockType
        legacy_push_button = $legacyPushButton
        native_keyboard_focus = $true
    }
    "Keyboard focus verified for '$stockLabel' (UI Automation type: $stockType, MSAA push button: $legacyPushButton)."
    Speak-FocusedControl

    if ([NarratorKeys]::GetForegroundWindow() -ne $reference.handle) { throw 'The stock WinForms reference lost foreground' }
    # Narrator+Alt+X opens Microsoft's spoken-text history.
    [NarratorKeys]::Chord([byte[]]@(0x2D, 0x12, 0x58))
    $recap = Wait-For {
        Owned-Windows $narrator.Id | Where-Object { $_.Current.Name -match "^(?:Narrator(?:'s)? )?Speech recap$" } |
            Select-Object -First 1
    } 'Windows Narrator did not expose its Speech Recap window'

    $checks = [ordered]@{
        own_window_title = $false; composition_target = $false; open_confirmation = $false
        reference_action = $false; windows_standard_action = $false; recap_text_length = 0
    }
    try {
        Wait-For {
            $speech = (Read-Recap $recap $narrator.Id) -join "`n"
            # UIA may expose a wrapped phrase as separate text runs.
            $speech = $speech -replace '\s+', ' '
            $checks.own_window_title = $speech -match '(?i)(?<!\p{L})Windows\s+IME\s+Acceptance(?!\p{L})'
            $checks.composition_target = $speech -match '(?i)(?<!\p{L})Composition\s+target(?!\p{L})'
            $checks.open_confirmation = $speech -match '(?i)(?<!\p{L})Open\s+confirmation(?!\p{L})'
            $checks.reference_action = $speech -match '(?i)(?<!\p{L})Reference\s+action(?!\p{L})'
            $checks.windows_standard_action = $speech -match '(?i)(?<!\p{L})Windows\s+standard\s+action(?!\p{L})'
            $checks.recap_text_length = $speech.Length
            return $checks.composition_target -and $checks.open_confirmation
        } 'Narrator Speech Recap did not contain both exact Native control labels' | Out-Null
    } finally {
        $checks | ConvertTo-Json | Set-Content -Encoding UTF8 -LiteralPath (Join-Path $directory 'speech-checks.json')
    }

    [pscustomobject]@{
        result = 'passed'
        windows_product = (Get-CimInstance Win32_OperatingSystem).Caption
        windows_build = [Environment]::OSVersion.Version.ToString()
        runner_arch = $env:RUNNER_ARCH
        narrator_version = (Get-Item -LiteralPath $systemNarrator).VersionInfo.FileVersion
        narrator_process_id = $narrator.Id
        recap_process_id = $recap.Current.ProcessId
        fixture_process_id = $fixture.Id
        spoken_labels = @('Composition target', 'Open confirmation')
    } | ConvertTo-Json | Set-Content -Encoding UTF8 -LiteralPath (Join-Path $directory 'speech-receipt.json')
    'Windows Narrator Speech Recap contains both exact Native control labels.'
} finally {
    if ($witness) {
        foreach ($label in $labels) {
            if ($focusChecks.Contains($label)) { $focusChecks[$label]['focus_changed_events'] = $witness.Count($label) }
        }
        $witness.Dispose()
        $focusChecks | ConvertTo-Json | Set-Content -Encoding UTF8 -LiteralPath (Join-Path $directory 'focus-checks.json')
    }
    if ($fixture -and -not $fixture.HasExited) { Stop-Process -Id $fixture.Id -ErrorAction SilentlyContinue }
    if ($standard -and -not $standard.HasExited) { Stop-Process -Id $standard.Id -ErrorAction SilentlyContinue }
    if ($narrator -and -not $narrator.HasExited) { Stop-Process -Id $narrator.Id -ErrorAction SilentlyContinue }
}
