# ITER | Copyright (c) 2026 Yannie D. Forest. All rights reserved. NO LICENCE IS GRANTED. See LICENCE.txt.
# Photographs the installer's own pages by Day and by Night, and leaves it before it installs anything. For GitHub's Windows machine only.
param([string]$Setup, [string]$Shots)
. (Join-Path $PSScriptRoot 'shared.ps1')
Write-Host ([W]::Screen(1920, 1080)); Start-Sleep 1
foreach ($x in @(@('day', $true, 'fr'), @('night', $false, 'ht'))) {
  Look $x[1]
  $p = Start-Process $Setup -PassThru                                    # the question of the language
  Start-Sleep 4; Photo "0-setup-$($x[0])-language"; & taskkill /t /f /pid $p.Id | Out-Null; Start-Sleep 1
  $p = Start-Process $Setup -ArgumentList "/LANG=$($x[2])" -PassThru       # the page before it installs
  Start-Sleep 5; Photo "0-setup-$($x[0])-page"; & taskkill /t /f /pid $p.Id | Out-Null; Start-Sleep 1
}
exit 0
