# ITER | Copyright (c) 2026 Yannie D. Forest. All rights reserved. NO LICENCE IS GRANTED. See LICENCE.txt.
# Opens the installed Iter as a person would, presses its keys through Windows' own accessibility, photographs it by Day and by Night,
# and turns a real tunnel on and off from it. For GitHub's Windows machine only (Windows PowerShell 5.1).
param([string]$Shots, [string]$Words)
. (Join-Path $PSScriptRoot 'shared.ps1')
$script:right = 0; $script:wrong = 0; $clock = [Diagnostics.Stopwatch]::StartNew()
function Ok($v, $what, $more = '') {
  if ($v) { $script:right++; $x = 'right:' } else { $script:wrong++; $x = 'WRONG:' }
  Write-Host ('{0,6:N1}  {1} {2} {3}' -f $clock.Elapsed.TotalSeconds, $x, $what, $(if ($v) { '' } else { $more }))
}
function Window { $w = [W]::FindWindow('IterWindow', $null); if ($w -ne [IntPtr]::Zero) { $w } }
$auto = [Windows.Automation.AutomationElement]; $below = [Windows.Automation.TreeScope]::Descendants

# the page inside the window: the bar of the window has a "Close" of its own, which is not meant
function Page {
  $w = Window; if (-not $w) { return $null }
  $top = $auto::FromHandle($w)
  $is = New-Object Windows.Automation.PropertyCondition($auto::ControlTypeProperty, [Windows.Automation.ControlType]::Document)
  return $top.FindFirst($below, $is)
}
function Find($name, $starts = $false) {
  try {
    $page = Page; if (-not $page) { return $null }
    if (-not $starts) { return $page.FindFirst($below, (New-Object Windows.Automation.PropertyCondition($auto::NameProperty, $name))) }
    foreach ($e in $page.FindAll($below, [Windows.Automation.Condition]::TrueCondition)) { if ($e.Current.Name.StartsWith($name)) { return $e } }
  } catch { }
  return $null
}
function Names { try { @((Page).FindAll($below, [Windows.Automation.Condition]::TrueCondition) | ForEach-Object { $_.Current.ControlType.ProgrammaticName.Replace('ControlType.', '') + ' "' + $_.Current.Name + '"' } | Select-Object -First 60) -join '; ' } catch { "no page: $($_.Exception.Message)" } }

# presses what bears a name: itself, or what it stands in
function Press($name, $starts = $false, $wait = 15) {
  $e = Until $wait { Find $name $starts }
  $up = [Windows.Automation.TreeWalker]::ControlViewWalker
  for ($i = 0; $e -and $i -lt 4; $i++) {
    try {
      $p = $null
      if ($e.TryGetCurrentPattern([Windows.Automation.TogglePattern]::Pattern, [ref]$p)) { $p.Toggle(); return $true }
      if ($e.TryGetCurrentPattern([Windows.Automation.SelectionItemPattern]::Pattern, [ref]$p)) { $p.Select(); return $true }
      if ($e.TryGetCurrentPattern([Windows.Automation.InvokePattern]::Pattern, [ref]$p)) { $p.Invoke(); return $true }
      $e = $up.GetParent($e)
    } catch { Write-Host "        (pressing ${name}: $($_.Exception.Message))"; return $false }
  }
  return $false
}
function Tunnel { (Get-Service IterTunnel).Status.ToString() }
function Kept($name) { (Get-ItemProperty 'HKCU:\Software\Iter' -ErrorAction SilentlyContinue).$name }
$w = Get-Content $Words -Raw -Encoding UTF8 | ConvertFrom-Json
function T($k) { @($w.$k)[0] }
$exe = Join-Path $env:ProgramFiles 'Iter\Iter.exe'
Write-Host ([W]::Screen(1920, 1080)); Start-Sleep 1

# ---------- the first opening, by Day ----------
Look $true
$t = $clock.Elapsed.TotalSeconds
$p = Start-Process $exe -PassThru
Ok (Until 20 { $x = Window; if ($x -and [W]::IsWindowVisible($x)) { $x } }) 'the window opens'
$door = Until 60 { Find (T 'terms.agree') }
Ok $door ('the page is there {0:N1} s after the start, with its terms' -f ($clock.Elapsed.TotalSeconds - $t)) (Names)
Start-Sleep 2; Photo '1-door-day'
Ok (Press (T 'terms.agree')) 'the box is ticked' (Names); Start-Sleep -Milliseconds 500
Ok (Press (T 'terms.go')) 'the door opens' (Names)
Start-Sleep 3; Photo '2-off-day'

# ---------- a company, a country, and a real tunnel from the window's own keys ----------
Ok (Press (T 'key.setup')) 'the main key opens Settings' (Names); Start-Sleep 1
Ok (Press (T 'co.own') $true) 'the own server is chosen' (Names); Start-Sleep 1; Photo '3-settings-day'
Ok (Press (T 'close')) 'Settings close' (Names); Start-Sleep 1
Ok (Press 'France' $true) 'France is chosen' (Names)
Ok (Until 10 { (Kept 'country') -eq 'FR' }) 'the program knows it' (Kept 'country')
Ok (Press (T 'key.connect')) 'Connect is pressed' (Names)
Ok (Until 30 { (Tunnel) -eq 'Running' }) 'the tunnel is open' (Tunnel)
Ok (Until 20 { Find (T 'st.on') }) 'the window says so' (Names)
Start-Sleep 5; Photo '4-on-day'
Ok (Press (T 'key.off')) 'Turn off is pressed' (Names)
Ok (Until 20 { (Tunnel) -eq 'Stopped' }) 'the tunnel is closed' (Tunnel)
Ok (Until 10 { Find (T 'st.off') }) 'and the window says so' (Names)

# ---------- a link from another app, and a second start ----------
Start-Process 'iter:US'
Ok (Until 15 { (Kept 'country') -eq 'US' }) 'a link names a country, and the window shows it' (Kept 'country')
Ok ((Tunnel) -eq 'Stopped') 'nothing was opened by it' (Tunnel)
$q = Start-Process $exe -PassThru; $null = $q.Handle
Ok ($q.WaitForExit(15000)) 'a second start ends by itself'
Ok (@(Get-Process Iter).Count -eq 1) 'and there is one Iter' (@(Get-Process Iter).Count)

# ---------- by Night ----------
Look $false
Ok (Until 15 { (Kept 'look') -eq 'night' }) 'the window follows Windows into the Night' (Kept 'look')
Start-Sleep 3; Photo '5-off-night'

# ---------- closed, it stays beside the clock; asked to leave, it leaves ----------
$h = Window; [void][W]::PostMessage($h, 0x10, [IntPtr]::Zero, [IntPtr]::Zero)
Ok (Until 10 { -not [W]::IsWindowVisible($h) }) 'the cross hides the window'; Start-Sleep 2; Photo '6-by-the-clock'
Ok (-not $p.HasExited) 'and Iter is still there'
Start-Process $exe; Ok (Until 10 { [W]::IsWindowVisible($h) }) 'a new start shows it again'
Start-Process $exe -ArgumentList '/leave' -Wait
Ok (Until 10 { $p.HasExited }) 'asked to leave, it leaves'
Get-ItemProperty 'HKCU:\Software\Iter' | Select-Object * -ExcludeProperty PS* | Format-List | Out-String | Write-Host

Write-Host "$($script:right) right, $($script:wrong) wrong"
if ($script:wrong) { exit 1 }
exit 0
