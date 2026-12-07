$ErrorActionPreference = 'Stop'
$dir = $PSScriptRoot
Add-Type -AssemblyName UIAutomationClient, UIAutomationTypes
Add-Type @'
using System;
using System.Text;
using System.Runtime.InteropServices;
public static class WebviewIme {
 [DllImport("user32.dll")] public static extern IntPtr GetForegroundWindow();
 [DllImport("user32.dll")] public static extern bool SetForegroundWindow(IntPtr wnd);
 [DllImport("user32.dll")] public static extern bool ShowWindowAsync(IntPtr wnd,int how);
 [DllImport("user32.dll")] public static extern uint GetWindowThreadProcessId(IntPtr wnd,out uint pid);
 [DllImport("user32.dll")] public static extern IntPtr GetKeyboardLayout(uint tid);
 [DllImport("user32.dll",CharSet=CharSet.Unicode)] public static extern IntPtr LoadKeyboardLayout(string name,uint flags);
 [DllImport("user32.dll")] public static extern bool PostMessage(IntPtr wnd,uint msg,IntPtr p1,IntPtr p2);
 [DllImport("user32.dll")] public static extern void keybd_event(byte key,byte scan,uint flags,UIntPtr extra);
 [StructLayout(LayoutKind.Sequential)] public struct Point { public int X; public int Y; }
 [DllImport("user32.dll")] public static extern bool GetCursorPos(out Point p);
 [DllImport("user32.dll")] public static extern bool SetCursorPos(int x,int y);
 [DllImport("user32.dll")] public static extern IntPtr WindowFromPoint(Point p);
 [DllImport("user32.dll")] public static extern IntPtr GetAncestor(IntPtr wnd,uint flags);
 [DllImport("user32.dll")] public static extern void mouse_event(uint flags,uint dx,uint dy,uint data,UIntPtr extra);
 public static bool ActivatePoint(IntPtr root,int x,int y) {
   var p=new Point{X=x,Y=y};
   return GetForegroundWindow()==root && GetAncestor(WindowFromPoint(p),2)==root;
 }
 delegate bool EnumCallback(IntPtr wnd,IntPtr data);
 [DllImport("user32.dll")] static extern bool EnumWindows(EnumCallback cb,IntPtr data);
 [DllImport("user32.dll",CharSet=CharSet.Unicode)] static extern int GetWindowText(IntPtr wnd,StringBuilder title,int capacity);
 public static IntPtr Find(uint processId,string exactTitle) {
   IntPtr result=IntPtr.Zero;
   EnumWindows((wnd,_)=>{
     uint pid; GetWindowThreadProcessId(wnd,out pid);
     if(pid!=processId) return true;
     var title=new StringBuilder(256); GetWindowText(wnd,title,title.Capacity);
     if(title.ToString()!=exactTitle) return true;
     result=wnd; return false;
   },IntPtr.Zero);
   return result;
 }
}
'@
$expectedTitle = 'Deziro v0.6.1 WebView2 IME Acceptance'
$prior = [WebviewIme]::GetForegroundWindow()
$process = Start-Process (Join-Path $dir 'fixture.exe') -PassThru -WindowStyle Hidden -RedirectStandardOutput (Join-Path $dir 'events.jsonl') -RedirectStandardError (Join-Path $dir 'stderr.log')
$handle = [IntPtr]::Zero
$cursor = New-Object 'WebviewIme+Point'
$clicked = $false
[void][WebviewIme]::GetCursorPos([ref]$cursor)
function Read-Events {
 @(Get-Content -Encoding UTF8 (Join-Path $dir 'events.jsonl') | Where-Object { $_ -like '{*' } | ForEach-Object { ConvertFrom-Json $_ })
}
try {
 for ($try = 0; $try -lt 50 -and $handle -eq [IntPtr]::Zero; $try++) {
   if ($process.HasExited) { throw 'WebView2 fixture exited early' }
   $handle = [WebviewIme]::Find([uint32]$process.Id,$expectedTitle)
   if ($handle -eq [IntPtr]::Zero) { Start-Sleep -Milliseconds 120 }
 }
 if ($handle -eq [IntPtr]::Zero) { throw 'Missing exact WebView2 window' }
 [void][WebviewIme]::ShowWindowAsync($handle,5)
 [void][WebviewIme]::SetForegroundWindow($handle)
 $root = [Windows.Automation.AutomationElement]::FromHandle($handle)
 function Find-Element([string]$label,[Windows.Automation.ControlType]$kind=$null){
  $name=[Windows.Automation.AutomationElement]::NameProperty
  [Windows.Automation.Condition]$condition=[Windows.Automation.PropertyCondition]::new($name,$label)
  if ($kind) {
   $type=[Windows.Automation.PropertyCondition]::new([Windows.Automation.AutomationElement]::ControlTypeProperty,$kind)
   $condition=[Windows.Automation.AndCondition]::new($condition,$type)
  }
  $root.FindFirst([Windows.Automation.TreeScope]::Descendants,$condition)
 }
 $inputElement = $null
 for ($try = 0; $try -lt 40 -and -not $inputElement; $try++) {
   $inputElement = Find-Element 'Composition target' ([Windows.Automation.ControlType]::Edit)
   if (-not $inputElement) { Start-Sleep -Milliseconds 120 }
 }
 if (-not $inputElement) { throw 'Missing accessible browser input' }
 [void][WebviewIme]::SetForegroundWindow($handle)
 $rect = $inputElement.Current.BoundingRectangle
 $x=[int]($rect.Left+$rect.Width/2)
 $y=[int]($rect.Top+$rect.Height/2)
 if (-not [WebviewIme]::ActivatePoint($handle,$x,$y)) { throw 'Composition point is outside the active fixture' }
 [void][WebviewIme]::SetCursorPos($x,$y)
 if (-not [WebviewIme]::ActivatePoint($handle,$x,$y)) { throw 'Fixture lost click ownership' }
 [WebviewIme]::mouse_event(2,0,0,0,[UIntPtr]::Zero)
 [WebviewIme]::mouse_event(4,0,0,0,[UIntPtr]::Zero)
 $clicked=$true
 Start-Sleep -Milliseconds 120
 function Send-Key([byte]$key) {
  if ([WebviewIme]::GetForegroundWindow() -ne $handle) { throw 'Fixture lost foreground ownership' }
  [WebviewIme]::keybd_event($key,0,0,[UIntPtr]::Zero)
  [WebviewIme]::keybd_event($key,0,2,[UIntPtr]::Zero)
  Start-Sleep -Milliseconds 95
 }
 $pidOut = [uint32]0
 $thread = [WebviewIme]::GetWindowThreadProcessId($handle,[ref]$pidOut)
 if (([WebviewIme]::GetKeyboardLayout($thread).ToInt64() -band 65535) -ne 0x804) {
   $chinese = [WebviewIme]::LoadKeyboardLayout('00000804',0)
   if ($chinese -ne [IntPtr]::Zero) { [void][WebviewIme]::PostMessage($handle,0x50,[IntPtr]::Zero,$chinese) }
   Start-Sleep -Milliseconds 300
 }
 $layout = [WebviewIme]::GetKeyboardLayout($thread).ToInt64()
 'Keyboard layout: 0x{0:X}' -f $layout
 if (($layout -band 65535) -ne 0x804) { throw 'Chinese keyboard is not active' }
 foreach($key in 0x4E,0x49,0x48,0x41,0x4F){ Send-Key $key }
 $preedit = Read-Events | Where-Object event -eq compositionupdate | Select-Object -Last 1
 if (-not $preedit -or $preedit.focus -ne 'composition' -or $preedit.text -notmatch 'ni.*hao') { throw 'Missing real Pinyin preedit in WebView2' }
 $url = (Get-Content (Join-Path $dir 'url.txt')).Trim()
 if ($url -notmatch '^http://127\.0\.0\.1:\d+$') { throw 'Invalid private fixture URL' }
 Invoke-RestMethod -Method Post -Uri "$url/mode" -TimeoutSec 2 | Out-Null
 $dark = $null
 for ($try = 0; $try -lt 15 -and -not $dark; $try++) {
   $dark= Read-Events | Where-Object {$_.event -eq 'mode' -and $_.mode -eq 'dark'} | Select-Object -Last 1
   if (-not $dark) { Start-Sleep -Milliseconds 80 }
 }
 if (-not $dark -or -not $dark.composing -or $dark.focus -ne 'composition') { throw 'Theme switch interrupted composition' }
 Send-Key 0x20
 Start-Sleep -Milliseconds 250
 $end= Read-Events | Where-Object event -eq compositionend | Select-Object -Last 1
 $inputElement=Find-Element 'Composition target' ([Windows.Automation.ControlType]::Edit)
 $value=$inputElement.GetCurrentPattern([Windows.Automation.ValuePattern]::Pattern).Current.Value
 $expected = [string][char]0x4F60 + [string][char]0x597D
 if ($end.text -ne $expected -or $value -ne $expected) { throw "Committed value mismatch: $value" }
 $sibling=Find-Element 'Sibling input' ([Windows.Automation.ControlType]::Edit)
 if ($sibling.GetCurrentPattern([Windows.Automation.ValuePattern]::Pattern).Current.Value -ne 'Peer input is unchanged') { throw 'Sibling field changed' }
 'Real WebView2 Pinyin preedit, theme switch, focus and UI Automation value passed.'
 $opener=Find-Element 'Open confirmation'
 $opener.SetFocus()
 Send-Key 0x0D
 Start-Sleep -Milliseconds 200
 if ([Windows.Automation.AutomationElement]::FocusedElement.Current.Name -ne 'Cancel confirmation') { throw 'Dialog initial focus did not move to Cancel' }
 Send-Key 0x1B
 Start-Sleep -Milliseconds 220
 $focused=[Windows.Automation.AutomationElement]::FocusedElement
 if (($focused.GetRuntimeId() -join ',') -ne ($opener.GetRuntimeId() -join ',')) { throw 'Dialog focus did not return to its opener' }
 'WebView2 UI Automation modal focus and Escape restoration passed.'
 $metric=[ordered]@{min=$null;max=$null;initial=$null;afterRight=$null;tabSelected=$null;selectionContainer=$null}
 $slider=Find-Element 'Reading density' ([Windows.Automation.ControlType]::Slider)
 $range=$null
 if ($slider -and $slider.TryGetCurrentPattern([Windows.Automation.RangeValuePattern]::Pattern,[ref]$range)) {
  $metric.min=$range.Current.Minimum
  $metric.max=$range.Current.Maximum
  $metric.initial=$range.Current.Value
  $slider.SetFocus()
  Send-Key 0x27
  $metric.afterRight=(Find-Element 'Reading density' ([Windows.Automation.ControlType]::Slider)).GetCurrentPattern([Windows.Automation.RangeValuePattern]::Pattern).Current.Value
 }
 $tab=Find-Element 'Current view' ([Windows.Automation.ControlType]::TabItem); $selection=$null
 if ($tab -and $tab.TryGetCurrentPattern([Windows.Automation.SelectionItemPattern]::Pattern,[ref]$selection)) {
  $metric.tabSelected=$selection.Current.IsSelected
  if ($selection.Current.SelectionContainer) { $metric.selectionContainer=$selection.Current.SelectionContainer.Current.Name }
 }
 $metric | ConvertTo-Json -Compress
 $metric | ConvertTo-Json | Set-Content -Encoding utf8 (Join-Path $dir 'uia.json')
 if ($metric.min -ne 10 -or $metric.max -ne 80 -or $metric.initial -ne 40 -or $metric.afterRight -ne 41) {
  throw 'UI Automation did not expose the expected slider range and keyboard value'
 }
 if ($metric.tabSelected -ne $true -or $metric.selectionContainer -ne 'Section tabs') {
  throw 'UI Automation did not expose the selected tab and its container'
 }
} finally {
 if ($clicked) {
  $current=New-Object 'WebviewIme+Point'
  [void][WebviewIme]::GetCursorPos([ref]$current)
  if ($current.X -eq $x -and $current.Y -eq $y) { [void][WebviewIme]::SetCursorPos($cursor.X,$cursor.Y) }
 }
 if (-not $process.HasExited) {
  if ($handle -ne [IntPtr]::Zero) { [void][WebviewIme]::PostMessage($handle,0x10,[IntPtr]::Zero,[IntPtr]::Zero) }
  if (-not $process.WaitForExit(1500)) { Stop-Process -Id $process.Id }
 }
 if ($prior -ne [IntPtr]::Zero) { [void][WebviewIme]::SetForegroundWindow($prior) }
}
