# ITER | Copyright (c) 2026 Yannie D. Forest. All rights reserved. NO LICENCE IS GRANTED. See LICENCE.txt.
# Photographs the installer's own pages by Day and by Night. With -Through it goes on as a person would, and installs Iter over the one that
# is there; without it, it leaves before anything is installed. For GitHub's Windows machine only.
param([string]$Setup, [string]$Shots, [switch]$Through)
. (Join-Path $PSScriptRoot 'shared.ps1')
Write-Host ([W]::Screen(1920, 1080)); Start-Sleep 1
$auto = [Windows.Automation.AutomationElement]; $below = [Windows.Automation.TreeScope]::Descendants
function Find($name) {
  $w = [W]::Of('TWizardForm'); if ($w -eq [IntPtr]::Zero) { return $null }
  try { return $auto::FromHandle($w).FindFirst($below, (New-Object Windows.Automation.PropertyCondition($auto::NameProperty, $name))) } catch { return $null }
}
function Press($name, $wait) {
  $e = Until $wait { $x = Find $name; if ($x -and $x.Current.IsEnabled) { $x } }; if (-not $e) { Write-Host "WRONG: there is no $name"; exit 1 }
  $p = $null; $at = $e.Current.NativeWindowHandle                         # the installer's keys are its own kind: Windows' accessibility only names them
  if ($e.TryGetCurrentPattern([Windows.Automation.InvokePattern]::Pattern, [ref]$p)) { $p.Invoke() }
  elseif ($at) { [void][W]::PostMessage([IntPtr]$at, 0xF5, [IntPtr]::Zero, [IntPtr]::Zero) }
  else { Write-Host "WRONG: $name cannot be pressed"; exit 1 }
  Write-Host "pressed: $name"
}
if ($Through) {
  Look $true
  $p = Start-Process $Setup -ArgumentList '/LANG=en' -PassThru
  Press 'Install' 20
  $done = Until 60 { Find 'Finish' }; Start-Sleep 1; Photo '7-setup-done-day'
  if (-not $done) { Write-Host 'WRONG: it did not finish'; & taskkill /t /f /pid $p.Id | Out-Null; exit 1 }
  Look $false; Start-Sleep 2; Photo '7-setup-done-night'
  $box = Until 5 { Find 'Open Iter now' }; Write-Host "it offers to open Iter: $([bool]$box)"
  Press 'Finish' 10
  $there = Until 20 { $x = [W]::Of('IterWindow'); if ($x -ne [IntPtr]::Zero -and [W]::IsWindowVisible($x)) { $x } }
  Write-Host "Iter opened by itself afterwards: $([bool]$there)"; Start-Sleep 3
  Start-Process (Join-Path $env:ProgramFiles 'Iter\Iter.exe') -ArgumentList '/leave' -Wait
  if (-not $there) { exit 1 }
  exit 0
}
foreach ($x in @(@('day', $true, 'fr'), @('night', $false, 'ht'))) {
  Look $x[1]
  $p = Start-Process $Setup -PassThru                                    # the question of the language
  Start-Sleep 4; Photo "0-setup-$($x[0])-language"; & taskkill /t /f /pid $p.Id | Out-Null; Start-Sleep 1
  $p = Start-Process $Setup -ArgumentList "/LANG=$($x[2])" -PassThru       # the page before it installs
  Start-Sleep 5; Photo "0-setup-$($x[0])-page"; & taskkill /t /f /pid $p.Id | Out-Null; Start-Sleep 1
}
exit 0
