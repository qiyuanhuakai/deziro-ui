param(
    [Parameter(Mandatory)]
    [ValidateSet('Before', 'After', 'Wpf')]
    [string]$Mode
)

$ErrorActionPreference = 'Stop'
if ($env:GITHUB_ACTIONS -ne 'true' -or $env:RUNNER_ENVIRONMENT -ne 'github-hosted' -or
    $env:DZC_NARRATOR_REFERENCE -ne '1' -or -not [Environment]::UserInteractive) {
    throw 'The stock Narrator reference requires the disposable hosted proof'
}

if ($Mode -eq 'Wpf') {
    Add-Type -AssemblyName PresentationFramework, PresentationCore, WindowsBase
    $window = [Windows.Window]::new()
    $window.Title = 'Deziro Windows Narrator WPF reference'
    $window.WindowStartupLocation = [Windows.WindowStartupLocation]::CenterScreen
    $window.Width = 360
    $window.Height = 160
    $button = [Windows.Controls.Button]::new()
    $button.Content = 'Windows virtual action'
    $button.Width = 270
    $button.Height = 36
    $window.Content = $button
    [void]$window.ShowDialog()
    return
}

Add-Type -AssemblyName System.Windows.Forms, System.Drawing
$form = [Windows.Forms.Form]::new()
$form.Text = 'Deziro Windows Narrator reference'
$form.StartPosition = [Windows.Forms.FormStartPosition]::CenterScreen
$form.ClientSize = [Drawing.Size]::new(360, 125)
$button = [Windows.Forms.Button]::new()
$button.Text = "Windows standard action $($Mode.ToLowerInvariant())"
$button.AccessibleName = $button.Text
$button.AccessibleRole = [Windows.Forms.AccessibleRole]::PushButton
$button.FlatStyle = [Windows.Forms.FlatStyle]::System
$button.Bounds = [Drawing.Rectangle]::new(40, 40, 270, 36)
$form.Controls.Add($button)
$form.ActiveControl = $button
try {
    [Windows.Forms.Application]::Run($form)
} finally {
    $form.Dispose()
}
