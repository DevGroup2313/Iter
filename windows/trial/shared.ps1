# ITER | Copyright (c) 2026 Yannie D. Forest. All rights reserved. NO LICENCE IS GRANTED. See LICENCE.txt.
# What the two trials that look at the screen share. For GitHub's Windows machine only (Windows PowerShell 5.1).
Add-Type -AssemblyName UIAutomationClient, UIAutomationTypes, System.Windows.Forms, System.Drawing
Add-Type @'
using System; using System.Runtime.InteropServices; using System.Text;
public static class W {
  [DllImport("user32.dll", CharSet = CharSet.Unicode)] static extern IntPtr FindWindow(string c, string t);
  public static IntPtr Of(string kind) { return FindWindow(kind, null); } // PowerShell itself would pass an empty title, not none
  [DllImport("user32.dll")] public static extern bool IsWindowVisible(IntPtr w);
  [DllImport("user32.dll")] public static extern bool PostMessage(IntPtr w, uint m, IntPtr a, IntPtr b);
  [DllImport("user32.dll")] public static extern bool SetProcessDPIAware();
  [DllImport("user32.dll", CharSet = CharSet.Unicode)] public static extern IntPtr SendMessageTimeout(IntPtr w, uint m, IntPtr a, string b, uint f, uint t, out IntPtr r);
  [StructLayout(LayoutKind.Sequential, CharSet = CharSet.Unicode)] public struct Mode {
    [MarshalAs(UnmanagedType.ByValTStr, SizeConst = 32)] public string Device; public ushort Spec, Driver, Size, Extra; public uint Fields; public int X, Y; public uint Turn, Fixed;
    public short Color, Duplex, YRes, TT, Collate; [MarshalAs(UnmanagedType.ByValTStr, SizeConst = 32)] public string Form; public ushort Log; public uint Bits, Wide, High, Flags, Hertz, M1, M2, M3, M4, R1, R2, PW, PH; }
  [DllImport("user32.dll", CharSet = CharSet.Unicode)] static extern bool EnumDisplaySettings(string d, int n, ref Mode m);
  [DllImport("user32.dll", CharSet = CharSet.Unicode)] static extern int ChangeDisplaySettings(ref Mode m, uint f);
  public static string Screen(uint wide, uint high) {
    var m = new Mode(); m.Size = (ushort)Marshal.SizeOf(typeof(Mode)); if (!EnumDisplaySettings(null, -1, ref m)) return "no screen is known";
    string was = m.Wide + " x " + m.High; m.Wide = wide; m.High = high; m.Fields = 0x180000; return "the screen was " + was + "; asked for " + wide + " x " + high + ": " + ChangeDisplaySettings(ref m, 0);
  }
}
'@
[void][W]::SetProcessDPIAware()

# a picture of the whole screen
function Photo($name) {
  $b = [Windows.Forms.Screen]::PrimaryScreen.Bounds; $m = New-Object Drawing.Bitmap $b.Width, $b.Height
  $g = [Drawing.Graphics]::FromImage($m); $g.CopyFromScreen($b.Location, [Drawing.Point]::Empty, $b.Size); $m.Save((Join-Path $Shots "$name.png")); $g.Dispose(); $m.Dispose()
}

# Windows' own Day or Night
function Look($day) {
  $k = 'HKCU:\Software\Microsoft\Windows\CurrentVersion\Themes\Personalize'; if (-not (Test-Path $k)) { New-Item $k -Force | Out-Null }
  foreach ($n in 'AppsUseLightTheme', 'SystemUsesLightTheme') { Set-ItemProperty $k $n ([int]$day) -Type DWord }
  $r = [IntPtr]::Zero; [void][W]::SendMessageTimeout([IntPtr]0xffff, 0x1A, [IntPtr]::Zero, 'ImmersiveColorSet', 2, 2000, [ref]$r)
}

# waits until something is there
function Until($seconds, [scriptblock]$f) {
  $c = [Diagnostics.Stopwatch]::StartNew()
  while ($c.Elapsed.TotalSeconds -lt $seconds) { $x = & $f; if ($x) { return $x }; Start-Sleep -Milliseconds 200 }
  return $null
}
New-Item -ItemType Directory -Force $Shots | Out-Null
