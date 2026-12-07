param(
 [Parameter(Mandatory)]
 [string]$FixtureDirectory
)
$ErrorActionPreference = 'Stop'
$dir = (Resolve-Path -LiteralPath $FixtureDirectory).Path
Add-Type -AssemblyName UIAutomationClient,UIAutomationTypes
Add-Type @'
using System;
using System.Text;
using System.Runtime.InteropServices;
public static class WinImeAcceptance {
 [DllImport("user32.dll")] public static extern IntPtr GetForegroundWindow();
 [DllImport("user32.dll")] public static extern bool SetForegroundWindow(IntPtr hwnd);
 [DllImport("user32.dll")] public static extern bool ShowWindowAsync(IntPtr hwnd, int how);
 [DllImport("user32.dll")] public static extern uint GetWindowThreadProcessId(IntPtr hwnd, out uint pid);
 [DllImport("user32.dll")] public static extern IntPtr GetKeyboardLayout(uint tid);
 [DllImport("user32.dll",CharSet=CharSet.Unicode)] public static extern IntPtr LoadKeyboardLayout(string layout, uint flag);
 [DllImport("user32.dll")] public static extern bool PostMessage(IntPtr hwnd,uint msg,IntPtr wparam,IntPtr lparam);
 [DllImport("user32.dll")] public static extern void keybd_event(byte key,byte scan,uint flags,UIntPtr extra);
 delegate bool EnumProc(IntPtr handle, IntPtr data);
 [DllImport("user32.dll")] static extern bool EnumWindows(EnumProc callback, IntPtr data);
 [DllImport("user32.dll",CharSet=CharSet.Unicode)] static extern int GetWindowText(IntPtr hwnd, StringBuilder title, int capacity);
 public static IntPtr Window(uint expectedPid, string expectedTitle) {
  IntPtr result=IntPtr.Zero;
  EnumWindows((h,_)=>{uint pid; GetWindowThreadProcessId(h,out pid); if(pid!=expectedPid)return true;
   var title=new StringBuilder(256); GetWindowText(h,title,title.Capacity);
   if(title.ToString()!=expectedTitle)return true;
   result=h; return false;}, IntPtr.Zero);
  return result;
 }
}
'@
$control = Join-Path $dir 'control.txt'
 '' | Set-Content -LiteralPath $control
 $env:DZC_IME_FIXTURE_CONTROL = $control
$oldForeground = [WinImeAcceptance]::GetForegroundWindow()
$proc = Start-Process -FilePath (Join-Path $dir 'probe.exe') -PassThru -WindowStyle Hidden -RedirectStandardOutput (Join-Path $dir 'events.log') -RedirectStandardError (Join-Path $dir 'stderr.log')
try {
 $handle = [IntPtr]::Zero
 for ($i = 0; $i -lt 35 -and $handle -eq [IntPtr]::Zero; $i++) {
  Start-Sleep -Milliseconds 120
  $proc.Refresh()
  if ($proc.HasExited) { throw 'Native IME fixture exited early' }
  $handle = [WinImeAcceptance]::Window([uint32]$proc.Id,'Deziro v0.6.1 Windows IME Acceptance')
 }
 if ($handle -eq [IntPtr]::Zero) { throw 'Missing exact fixture window' }
 [void][WinImeAcceptance]::ShowWindowAsync($handle,5)
 [void][WinImeAcceptance]::SetForegroundWindow($handle)
 Start-Sleep -Milliseconds 300
 $root = [Windows.Automation.AutomationElement]::FromHandle($handle)
 $name = [Windows.Automation.AutomationElement]::NameProperty
 $input = $root.FindFirst([Windows.Automation.TreeScope]::Descendants, [Windows.Automation.PropertyCondition]::new($name, 'Composition target'))
 if (-not $input) { throw 'Missing accessible input' }
 $input.SetFocus()
 function Send-Probe-Key([byte]$key,[byte]$modifier=0) {
  if ([WinImeAcceptance]::GetForegroundWindow() -ne $handle) { throw 'IME fixture lost foreground ownership' }
  if ($modifier) { [WinImeAcceptance]::keybd_event($modifier,0,0,[UIntPtr]::Zero) }
  [WinImeAcceptance]::keybd_event($key,0,0,[UIntPtr]::Zero)
  [WinImeAcceptance]::keybd_event($key,0,2,[UIntPtr]::Zero)
  if ($modifier) { [WinImeAcceptance]::keybd_event($modifier,0,2,[UIntPtr]::Zero) }
  Start-Sleep -Milliseconds 110
 }
 $pidOut = [uint32]0
 $thread = [WinImeAcceptance]::GetWindowThreadProcessId($handle,[ref]$pidOut)
 $layout = [WinImeAcceptance]::GetKeyboardLayout($thread)
 if (($layout.ToInt64() -band 65535) -ne 0x804) {
  $chinese = [WinImeAcceptance]::LoadKeyboardLayout('00000804',0)
  if ($chinese -ne [IntPtr]::Zero) { [void][WinImeAcceptance]::PostMessage($handle,0x50,[IntPtr]::Zero,$chinese) }
  Start-Sleep -Milliseconds 300
 }
 $active = [WinImeAcceptance]::GetKeyboardLayout($thread)
 'Keyboard layout: 0x{0:X}' -f $active.ToInt64()
 if (($active.ToInt64() -band 65535) -ne 0x804) { throw 'Chinese input language not activated for dedicated window' }
 foreach ($key in 0x4E,0x49,0x48,0x41,0x4F) { Send-Probe-Key $key }
 Start-Sleep -Milliseconds 250
 'Before candidate commit:'
 Get-Content -Encoding UTF8 (Join-Path $dir 'events.log')
 'toggle' | Set-Content -LiteralPath $control
 for ($attempt = 0; $attempt -lt 15; $attempt++) {
  if (Select-String -LiteralPath (Join-Path $dir 'events.log') -Pattern 'scope-dark "true"' -Quiet) { break }
  Start-Sleep -Milliseconds 50
 }
 if (-not (Select-String -LiteralPath (Join-Path $dir 'events.log') -Pattern 'scope-dark "true"' -Quiet)) { throw 'Scoped theme update did not run' }
 if ((Select-String -LiteralPath (Join-Path $dir 'events.log') -Pattern 'committed ' | Measure-Object).Count -ne 1) { throw 'Theme switch committed a pending candidate' }
 if (-not $input.Current.HasKeyboardFocus) { throw 'Scope change removed composition focus' }
 Send-Probe-Key 0x20
 Start-Sleep -Milliseconds 350
 'After candidate commit:'
 Get-Content -Encoding UTF8 (Join-Path $dir 'events.log')
 $pattern = $input.GetCurrentPattern([Windows.Automation.ValuePattern]::Pattern)
 'Accessible committed value: ' + $pattern.Current.Value
 $pattern.Current.Value | Set-Content -Encoding UTF8 -LiteralPath (Join-Path $dir 'uia-value.txt')
 if ($pattern.Current.Value -ne '你好') { throw 'Microsoft Pinyin did not commit the expected candidate' }
 if (-not $input.Current.HasKeyboardFocus) { throw 'Composition input lost keyboard focus' }

 $peer = $root.FindFirst([Windows.Automation.TreeScope]::Descendants, [Windows.Automation.PropertyCondition]::new($name,'Sibling input'))
 $peerValue = $peer.GetCurrentPattern([Windows.Automation.ValuePattern]::Pattern).Current.Value
 if ($peerValue -ne 'Peer input is unchanged') { throw 'Sibling scope changed' }
 $opener = $root.FindFirst([Windows.Automation.TreeScope]::Descendants, [Windows.Automation.PropertyCondition]::new($name,'Open confirmation'))
 Send-Probe-Key 0x09
 if (-not $opener.Current.HasKeyboardFocus) { throw "Tab did not focus opener" }
 Send-Probe-Key 0x0D
 $cancel = $root.FindFirst([Windows.Automation.TreeScope]::Descendants, [Windows.Automation.PropertyCondition]::new($name,'Cancel'))
 if (-not $cancel -or -not $cancel.Current.HasKeyboardFocus) { throw 'Dialog did not focus cancel' }
 Send-Probe-Key 0x1B
 $same = $false
 for ($attempt = 0; $attempt -lt 15; $attempt++) {
  $focused = [Windows.Automation.AutomationElement]::FocusedElement
  $same = ($focused.GetRuntimeId() -join ',') -eq ($opener.GetRuntimeId() -join ',')
  if ($same) { break }
  Start-Sleep -Milliseconds 50
 }
 if (-not $same) { throw "Escape did not return focus to opener ID. Focused: $($focused.Current.Name)" }
 if (Select-String -LiteralPath (Join-Path $dir 'events.log') -Pattern ' confirmed ' -Quiet) { throw 'Escape unexpectedly confirmed dialog' }
 'Verified UIA composition value, sibling scope, modal dismissal and focus return.'
} finally {
 if (-not $proc.HasExited) { Stop-Process -Id $proc.Id }
 if ($oldForeground -ne [IntPtr]::Zero) { [void][WinImeAcceptance]::SetForegroundWindow($oldForeground) }
}
