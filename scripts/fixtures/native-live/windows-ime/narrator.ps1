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
using System.Linq;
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
    [DllImport("user32.dll", CharSet = CharSet.Unicode)] private static extern int GetClassName(IntPtr hwnd, StringBuilder name, int capacity);
    [DllImport("user32.dll", CharSet = CharSet.Unicode)] private static extern IntPtr FindWindowEx(IntPtr parent, IntPtr after, string className, string title);
    [DllImport("user32.dll")] private static extern bool IsChild(IntPtr parent, IntPtr child);
    [DllImport("user32.dll")] private static extern bool GetGUIThreadInfo(uint thread, ref GuiThreadInfo info);
    [DllImport("oleacc.dll")] private static extern int AccessibleObjectFromWindow(IntPtr hwnd, uint objectId, ref Guid iid, [MarshalAs(UnmanagedType.Interface)] out Accessibility.IAccessible item);
    [DllImport("ole32.dll")] private static extern int CoCreateInstance(ref Guid clsid, IntPtr outer, uint context, ref Guid iid, out IntPtr value);
    [DllImport("oleaut32.dll")] private static extern int VariantClear(IntPtr variant);
    [UnmanagedFunctionPointer(CallingConvention.StdCall)] private delegate int GetFocusedElement(IntPtr client, out IntPtr element);
    [UnmanagedFunctionPointer(CallingConvention.StdCall)] private delegate int ReadProperty(IntPtr element, int propertyId, int ignoreDefault, IntPtr variant);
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

    private static bool OwnsForeground(IntPtr hwnd, uint expectedOwner) {
        uint owner;
        return GetForegroundWindow() == hwnd && GetWindowThreadProcessId(hwnd, out owner) != 0 && owner == expectedOwner;
    }

    private static IntPtr InterfaceMethod(IntPtr instance, int slot) {
        return Marshal.ReadIntPtr(Marshal.ReadIntPtr(instance), slot * IntPtr.Size);
    }

    private static object ReadNativeProperty(ReadProperty read, IntPtr element, int propertyId) {
        // The hosted fixture runs x64 and ARM64. Their native VARIANT is 24 bytes.
        IntPtr variant = Marshal.AllocCoTaskMem(24);
        Marshal.WriteInt64(variant, 0, 0);
        Marshal.WriteInt64(variant, 8, 0);
        Marshal.WriteInt64(variant, 16, 0);
        try {
            if (read(element, propertyId, 1, variant) < 0) return null;
            switch (Marshal.ReadInt16(variant)) {
                case 3:      // VT_I4
                case 8:      // VT_BSTR
                case 11:     // VT_BOOL
                case 0x2003: // VT_ARRAY | VT_I4
                    return Marshal.GetObjectForNativeVariant(variant);
                default:
                    return null;
            }
        } finally {
            VariantClear(variant);
            Marshal.FreeCoTaskMem(variant);
        }
    }

    public static object NativeButtonProperties(IntPtr hwnd, uint expectedOwner, int[] expectedRuntimeId) {
        if (!OwnsForeground(hwnd, expectedOwner)) return new { status = "focus-changed" };

        // The managed .NET Framework UIA client does not register these property IDs.
        var automationClass = new Guid("ff48dba4-60ef-4201-aa87-54103eef594e");
        var automationInterface = new Guid("30cbe57d-d9d0-452a-ab13-7ac5ac4825ee");
        const uint InProcessServer = 1;
        IntPtr client = IntPtr.Zero;
        IntPtr element = IntPtr.Zero;
        try {
            int hr = CoCreateInstance(ref automationClass, IntPtr.Zero, InProcessServer, ref automationInterface, out client);
            if (hr < 0 || client == IntPtr.Zero) return new { status = "client-unavailable", hresult = hr };

            // IUIAutomation::GetFocusedElement and IUIAutomationElement::GetCurrentPropertyValueEx.
            const int GetFocusedElementSlot = 8;
            const int GetCurrentPropertyValueExSlot = 11;
            var focus = (GetFocusedElement)Marshal.GetDelegateForFunctionPointer(
                InterfaceMethod(client, GetFocusedElementSlot), typeof(GetFocusedElement));
            hr = focus(client, out element);
            if (hr < 0 || element == IntPtr.Zero) return new { status = "focus-unavailable", hresult = hr };
            var read = (ReadProperty)Marshal.GetDelegateForFunctionPointer(
                InterfaceMethod(element, GetCurrentPropertyValueExSlot), typeof(ReadProperty));
            const int RuntimeId = 30000;
            const int ProcessId = 30002;
            var runtimeId = ReadNativeProperty(read, element, RuntimeId) as int[];
            var owner = ReadNativeProperty(read, element, ProcessId) as int?;
            if (runtimeId == null || !owner.HasValue || owner.Value != expectedOwner ||
                !runtimeId.SequenceEqual(expectedRuntimeId) || !OwnsForeground(hwnd, expectedOwner)) {
                return new { status = "native-identity-unconfirmed" };
            }
            const int ProviderDescription = 30107;
            const int IsInvokePatternAvailable = 30031;
            const int IsLegacyPatternAvailable = 30090;
            return new {
                status = "captured",
                runtime_id = runtimeId,
                provider_description = ReadNativeProperty(read, element, ProviderDescription) as string,
                invoke_pattern_available = ReadNativeProperty(read, element, IsInvokePatternAvailable) as bool?,
                legacy_pattern_available = ReadNativeProperty(read, element, IsLegacyPatternAvailable) as bool?
            };
        } catch (COMException error) {
            return new { status = "native-uia-error", hresult = error.ErrorCode };
        } finally {
            if (element != IntPtr.Zero) Marshal.Release(element);
            if (client != IntPtr.Zero) Marshal.Release(client);
        }
    }

    public static object LegacyFocusIdentity(IntPtr hwnd, uint expectedOwner) {
        return ReadLegacyFocus(hwnd, hwnd, expectedOwner);
    }

    public static object LegacySurfaceFocusIdentity(IntPtr outer, int nativeWindowHandle, uint expectedOwner) {
        var surface = new IntPtr((long)unchecked((uint)nativeWindowHandle));
        if (outer == surface) return new { status = "unconfirmed-surface" };
        return ReadLegacyFocus(outer, surface, expectedOwner);
    }

    private static bool OwnsLegacyTarget(IntPtr outer, IntPtr target, uint expectedOwner) {
        if (!OwnsForeground(outer, expectedOwner)) return false;
        if (target == outer) return true;
        uint owner;
        if (target == IntPtr.Zero || !IsChild(outer, target) ||
            GetWindowThreadProcessId(target, out owner) == 0 || owner != expectedOwner) return false;
        var className = new StringBuilder(64);
        return GetClassName(target, className, className.Capacity) > 0 &&
            String.Equals(className.ToString(), "MyGoSurface", StringComparison.Ordinal);
    }

    private static object ReadLegacyFocus(IntPtr outer, IntPtr target, uint expectedOwner) {
        if (!OwnsLegacyTarget(outer, target, expectedOwner)) return new { status = "focus-changed" };
        const uint ObjectIdClient = unchecked((uint)-4);
        const int ChildIdSelf = 0;
        var iid = typeof(Accessibility.IAccessible).GUID;
        Accessibility.IAccessible root = null;
        object focus = null;
        try {
            int hr = AccessibleObjectFromWindow(target, ObjectIdClient, ref iid, out root);
            if (hr != 0 || root == null) return new { status = "client-unavailable", hresult = hr };
            focus = root.accFocus;
            if (!OwnsLegacyTarget(outer, target, expectedOwner)) return new { status = "focus-changed" };
            if (focus is int) {
                int child = (int)focus;
                return new { status = "child-id", child_id = child, name = root.get_accName(child), role = root.get_accRole(child) };
            }
            var focusedChild = focus as Accessibility.IAccessible;
            if (focusedChild != null) {
                return new { status = "accessible-child", name = focusedChild.get_accName(ChildIdSelf), role = focusedChild.get_accRole(ChildIdSelf) };
            }
            return new { status = focus == null ? "no-focus" : "unrecognized-focus" };
        } catch (COMException error) {
            return new { status = "msaa-error", hresult = error.ErrorCode };
        } finally {
            if (focus != null && !Object.ReferenceEquals(focus, root) && Marshal.IsComObject(focus)) Marshal.ReleaseComObject(focus);
            if (root != null) Marshal.ReleaseComObject(root);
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

function Wait-For([scriptblock]$Condition, [string]$Failure, [int]$Seconds = 12, [switch]$AllowTimeout) {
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
    if (-not $AllowTimeout) { throw $Failure }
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

    [void][NarratorKeys]::ShowWindowAsync($handle, 5)
    [void][NarratorKeys]::SetForegroundWindow($handle)
    if ([NarratorKeys]::GetForegroundWindow() -ne $handle) {
        Wait-For { [NarratorKeys]::ClickFixtureCaption($handle, [uint32]$Process.Id, $TitleSuffix) } `
            "An owned $Description caption was not available to receive a focus click" | Out-Null
    }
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

function Get-ButtonSemantics($Element, $Owned) {
    $result = [ordered]@{ status = 'focus-changed' }
    try {
        $owner = $Owned.window.Current.ProcessId
        $state = $Element.Current
        $runtimeId = @($Element.GetRuntimeId())
        $focused = [Windows.Automation.AutomationElement]::FocusedElement
        if ($state.ProcessId -ne $owner -or [NarratorKeys]::GetForegroundWindow() -ne $Owned.handle -or
            -not $focused -or ($focused.GetRuntimeId() -join ',') -ne ($runtimeId -join ',')) {
            return $result
        }

        $bounds = $state.BoundingRectangle
        $rectangle = $null
        if (-not $bounds.IsEmpty) {
            $rectangle = [ordered]@{ x = $bounds.X; y = $bounds.Y; width = $bounds.Width; height = $bounds.Height }
        }
        $patterns = @($Element.GetSupportedPatterns() | Sort-Object Id | ForEach-Object {
            [ordered]@{ id = $_.Id; name = $_.ProgrammaticName }
        })
        $result = [ordered]@{
            status = 'captured'
            process_id = $owner
            window_handle = $Owned.handle.ToInt64()
            runtime_id = $runtimeId
            focused_runtime_id = @($focused.GetRuntimeId())
            native_window_handle = $state.NativeWindowHandle
            name = $state.Name
            class_name = $state.ClassName
            framework_id = $state.FrameworkId
            automation_id = $state.AutomationId
            control_type = $state.ControlType.ProgrammaticName
            is_enabled = $state.IsEnabled
            is_keyboard_focusable = $state.IsKeyboardFocusable
            has_keyboard_focus = $state.HasKeyboardFocus
            is_control_element = $state.IsControlElement
            is_content_element = $state.IsContentElement
            is_offscreen = $state.IsOffscreen
            bounds = $rectangle
            managed_patterns = $patterns
            native_properties = [NarratorKeys]::NativeButtonProperties($Owned.handle, [uint32]$owner, [int[]]$runtimeId)
            msaa_focus = [NarratorKeys]::LegacyFocusIdentity($Owned.handle, [uint32]$owner)
            raw_ancestors = @()
        }

        $walker = [Windows.Automation.TreeWalker]::RawViewWalker
        $node = $Element
        for ($depth = 0; $depth -lt 6; $depth++) {
            $node = $walker.GetParent($node)
            if (-not $node -or $node.Current.ProcessId -ne $owner) { break }
            $ancestor = $node.Current
            $result.raw_ancestors += [ordered]@{
                runtime_id = @($node.GetRuntimeId())
                native_window_handle = $ancestor.NativeWindowHandle
                name = $ancestor.Name
                class_name = $ancestor.ClassName
                framework_id = $ancestor.FrameworkId
                control_type = $ancestor.ControlType.ProgrammaticName
                is_control_element = $ancestor.IsControlElement
                is_content_element = $ancestor.IsContentElement
                is_offscreen = $ancestor.IsOffscreen
            }
            if ($ancestor.ClassName -ceq 'MyGoSurface' -and $ancestor.NativeWindowHandle -ne 0 -and
                -not $result.Contains('surface_msaa_focus')) {
                $result.surface_msaa_focus = [ordered]@{
                    native_window_handle = $ancestor.NativeWindowHandle
                    focus = [NarratorKeys]::LegacySurfaceFocusIdentity($Owned.handle, $ancestor.NativeWindowHandle, [uint32]$owner)
                }
            }
            if ($ancestor.NativeWindowHandle -eq $Owned.handle.ToInt64()) { break }
        }
    } catch {
        $result.status = 'uia-error'
        $result.error_type = $_.Exception.GetType().FullName
    }
    return $result
}

function Speak-FocusedControl {
    # Narrator+[ synchronizes its reader cursor to the system focus.
    [NarratorKeys]::Chord([byte[]]@(0x2D, 0xDB))
    Start-Sleep -Milliseconds 200
    # Narrator+Tab asks Narrator to speak the focused control.
    [NarratorKeys]::Chord([byte[]]@(0x2D, 0x09))
    # Give the short label and its role time to finish before moving the focus again.
    Start-Sleep -Milliseconds 1800
}

function Open-StockReference([string]$Mode, [string]$TitleSuffix, [string]$Description) {
    $powershell = Join-Path $PSHOME 'powershell.exe'
    $referenceScript = Join-Path $PSScriptRoot 'narrator-reference.ps1'
    $process = Start-Process -FilePath $powershell -PassThru -WindowStyle Hidden `
        -ArgumentList '-NoProfile', '-STA', '-File', ('"' + $referenceScript + '"'), '-Mode', $Mode
    $references.Add($process)
    Open-OwnedFixture $process $TitleSuffix $Description
}

function Speak-StockWinForms([string]$Phase) {
    $reference = Open-StockReference $Phase ' Windows Narrator reference' 'stock WinForms'
    $owner = $reference.window.Current.ProcessId
    $label = "Windows standard action $($Phase.ToLowerInvariant())"
    $buttonHandle = Wait-For {
        $child = [NarratorKeys]::FindStockButton($reference.handle, [uint32]$owner, $label)
        if ($child -ne [IntPtr]::Zero) { $child }
    } 'The owned stock WinForms button window is missing'
    if (-not [NarratorKeys]::OwnsNativeFocus($reference.handle, $buttonHandle)) {
        [NarratorKeys]::Chord([byte[]]@(0x09))
    }
    Wait-For { [NarratorKeys]::OwnsNativeFocus($reference.handle, $buttonHandle) } `
        "The owned WinForms button did not receive native focus in phase '$Phase'" | Out-Null
    $stock = [Windows.Automation.AutomationElement]::FromHandle($buttonHandle)
    $stockType = $stock.Current.ControlType.ProgrammaticName
    $legacyPushButton = [NarratorKeys]::HasLegacyPushButtonRole($buttonHandle)
    if ($stock.Current.ProcessId -ne $owner -or ($stockType -ne 'ControlType.Button' -and -not $legacyPushButton)) {
        throw "The owned stock WinForms reference has no button role (UI Automation type: $stockType)"
    }
    $focused = [Windows.Automation.AutomationElement]::FocusedElement
    $focusChecks[$label] = [ordered]@{
        process_id = $owner
        control_type = $stockType
        legacy_push_button = $legacyPushButton
        native_keyboard_focus = $true
        native_window_handle = $buttonHandle.ToInt64()
        runtime_id = @($stock.GetRuntimeId())
        focused_runtime_id = @($focused.GetRuntimeId())
    }
    Speak-FocusedControl
    return $reference.handle
}

function Speak-StockWpf {
    $reference = Open-StockReference 'Wpf' ' Windows Narrator WPF reference' 'stock WPF'
    $label = 'Windows virtual action'
    $button = Wait-For { Find-Control $reference.window $label } 'The stock WPF button is missing'
    $owner = $reference.window.Current.ProcessId
    $invoke = $null
    if ($button.Current.ProcessId -ne $owner -or
        $button.Current.ControlType -ne [Windows.Automation.ControlType]::Button -or
        $button.Current.NativeWindowHandle -ne 0 -or
        -not $button.TryGetCurrentPattern([Windows.Automation.InvokePattern]::Pattern, [ref]$invoke)) {
        throw 'The WPF reference is not an owned zero-HWND Button with Invoke'
    }
    $button.SetFocus()
    Confirm-KeyboardFocus $button $reference.handle $label
    $focusChecks[$label] = [ordered]@{
        process_id = $owner
        control_type = $button.Current.ControlType.ProgrammaticName
        native_window_handle = $button.Current.NativeWindowHandle
        runtime_id = @($button.GetRuntimeId())
        focused_runtime_id = @([Windows.Automation.AutomationElement]::FocusedElement.GetRuntimeId())
        invoke_pattern = $true
    }
    Speak-FocusedControl
    $buttonSemantics[$label] = Get-ButtonSemantics $button $reference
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
$recap = $null
$references = [Collections.Generic.List[Diagnostics.Process]]::new()
$witness = $null
$labels = @('Composition target', 'Open confirmation', 'Reference action')
$focusChecks = [ordered]@{}
$buttonSemantics = [ordered]@{}
$checks = [ordered]@{
    own_window_title = $false; composition_target = $false; open_confirmation = $false
    reference_action = $false; windows_standard_before = $false; windows_standard_after = $false
    windows_virtual_action = $false; recap_text_length = 0
}
$result = 'inconclusive'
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
    [void](Speak-StockWinForms 'Before')
    Speak-StockWpf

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
            process_id = $element.Current.ProcessId
            control_type = $element.Current.ControlType.ProgrammaticName
            content = $element.Current.IsContentElement
            control = $element.Current.IsControlElement
            native_window_handle = $element.Current.NativeWindowHandle
            runtime_id = @($element.GetRuntimeId())
            focused_runtime_id = @([Windows.Automation.AutomationElement]::FocusedElement.GetRuntimeId())
        }
        Speak-FocusedControl
        if ($label -ne 'Composition target') {
            $buttonSemantics[$label] = Get-ButtonSemantics $element $owned
        }
    }

    $referenceHandle = Speak-StockWinForms 'After'
    if ([NarratorKeys]::GetForegroundWindow() -ne $referenceHandle) { throw 'The stock WinForms reference lost foreground' }
    # Opening Recap can interrupt a queued announcement. Give the final
    # positive control its own speech interval before changing foreground.
    Start-Sleep -Milliseconds 4200
    # Narrator+Alt+X opens Microsoft's spoken-text history.
    [NarratorKeys]::Chord([byte[]]@(0x2D, 0x12, 0x58))
    $recap = Wait-For {
        Owned-Windows $narrator.Id | Where-Object { $_.Current.Name -match "^(?:Narrator(?:'s)? )?Speech recap$" } |
            Select-Object -First 1
    } 'Windows Narrator did not expose its Speech Recap window'

    Wait-For {
        $speech = (Read-Recap $recap $narrator.Id) -join "`n"
        $checks.own_window_title = $speech -match '(?i)(?<!\p{L})Windows\s+IME\s+Acceptance(?!\p{L})'
        $checks.composition_target = $speech -match '(?i)(?<!\p{L})Composition\s+target(?!\p{L})'
        $checks.open_confirmation = $speech -match '(?i)(?<!\p{L})Open\s+confirmation(?!\p{L})'
        $checks.reference_action = $speech -match '(?i)(?<!\p{L})Reference\s+action(?!\p{L})'
        $checks.windows_standard_before = $speech -match '(?i)(?<!\p{L})Windows\s+standard\s+action\s+before(?!\p{L})'
        $checks.windows_standard_after = $speech -match '(?i)(?<!\p{L})Windows\s+standard\s+action\s+after(?!\p{L})'
        $checks.windows_virtual_action = $speech -match '(?i)(?<!\p{L})Windows\s+virtual\s+action(?!\p{L})'
        $checks.recap_text_length = $speech.Length
        return $checks.windows_standard_before -and $checks.windows_standard_after -and
            $checks.windows_virtual_action -and $checks.composition_target -and
            $checks.open_confirmation -and $checks.reference_action
    } -AllowTimeout | Out-Null
    if (-not ($checks.windows_standard_before -and $checks.windows_standard_after -and $checks.windows_virtual_action)) {
        throw 'Inconclusive Narrator comparison: stock speech controls were incomplete'
    }
    if (-not ($checks.composition_target -and $checks.open_confirmation -and $checks.reference_action)) {
        $result = 'missing_native_speech'
        throw 'Narrator spoke all stock controls but omitted an expected Native control label'
    }
    $result = 'passed'
    'Windows Narrator Speech Recap contains all stock and required Native control labels.'
} finally {
    $checks | ConvertTo-Json | Set-Content -Encoding UTF8 -LiteralPath (Join-Path $directory 'speech-checks.json')

    [pscustomobject]@{
        result = $result
        windows_product = (Get-CimInstance Win32_OperatingSystem).Caption
        windows_build = [Environment]::OSVersion.Version.ToString()
        runner_arch = $env:RUNNER_ARCH
        narrator_version = (Get-Item -LiteralPath $systemNarrator).VersionInfo.FileVersion
        narrator_process_id = $narrator.Id
        recap_process_id = $recap.Current.ProcessId
        fixture_process_id = $fixture.Id
    } | ConvertTo-Json | Set-Content -Encoding UTF8 -LiteralPath (Join-Path $directory 'speech-receipt.json')
    if ($witness) {
        foreach ($label in $labels) {
            if ($focusChecks.Contains($label)) { $focusChecks[$label]['focus_changed_events'] = $witness.Count($label) }
        }
        $witness.Dispose()
    }
    $focusChecks | ConvertTo-Json -Depth 4 | Set-Content -Encoding UTF8 -LiteralPath (Join-Path $directory 'focus-checks.json')
    $buttonSemantics | ConvertTo-Json -Depth 8 | Set-Content -Encoding UTF8 -LiteralPath (Join-Path $directory 'button-semantics.json')
    if ($fixture -and -not $fixture.HasExited) { Stop-Process -Id $fixture.Id -ErrorAction SilentlyContinue }
    foreach ($referenceProcess in $references) {
        if (-not $referenceProcess.HasExited) { Stop-Process -Id $referenceProcess.Id -ErrorAction SilentlyContinue }
    }
    if ($narrator -and -not $narrator.HasExited) { Stop-Process -Id $narrator.Id -ErrorAction SilentlyContinue }
}
