# Really highlights text in a small window and has Venus read it. Uses the mouse for some seconds.
#   powershell -File test/desk.ps1 -Speech FOLDER -Out FOLDER
param($Speech, $Out)
Add-Type -AssemblyName System.Windows.Forms, System.Drawing
Add-Type @'
using System; using System.Runtime.InteropServices; using System.Text;
public static class U {
 [StructLayout(LayoutKind.Sequential)] public struct R { public int l,t,r,b; }
 [StructLayout(LayoutKind.Sequential)] public struct L { public uint s,t; }
 [DllImport("user32.dll")] public static extern bool SetProcessDPIAware();
 [DllImport("user32.dll")] public static extern IntPtr GetForegroundWindow();
 [DllImport("user32.dll")] public static extern void mouse_event(uint f,int x,int y,int d,IntPtr e);
 [DllImport("user32.dll")] public static extern void keybd_event(byte k,byte s,uint f,IntPtr e);
 [DllImport("user32.dll",CharSet=CharSet.Unicode)] public static extern IntPtr FindWindowEx(IntPtr p,IntPtr a,string c,string t);
 [DllImport("user32.dll")] public static extern bool IsWindowVisible(IntPtr h);
 [DllImport("user32.dll")] public static extern bool GetWindowRect(IntPtr h,out R r);
 [DllImport("user32.dll")] public static extern bool GetLastInputInfo(ref L l);
 public static uint Idle() { L l=new L(); l.s=8; GetLastInputInfo(ref l); return (uint)Environment.TickCount-l.t; }
}
'@
[void][U]::SetProcessDPIAware()
$script:bad = 0
function Test-That($n, $v) { if ($v) { "ok   $n" } else { "BAD  $n"; $script:bad++ } }
function Wait-A($ms) { $e = [Environment]::TickCount + $ms; while ([Environment]::TickCount -lt $e) { [Windows.Forms.Application]::DoEvents(); Start-Sleep -Milliseconds 10 } }
function Get-Float($t) { $h = [U]::FindWindowEx([IntPtr]::Zero, [IntPtr]::Zero, 'VenusFloating', $t); if ($h -ne [IntPtr]::Zero -and [U]::IsWindowVisible($h)) { $r = New-Object U+R; [void][U]::GetWindowRect($h, [ref]$r); $r } }
function Save-Shot($r, $n) { $b = New-Object Drawing.Bitmap ($r.r - $r.l), ($r.b - $r.t); $g = [Drawing.Graphics]::FromImage($b); $g.CopyFromScreen($r.l, $r.t, 0, 0, $b.Size); $b.Save("$Out\$n.png"); $g.Dispose() }
function Send-Shortcut { foreach ($k in 0x11, 0x12, 0x52) { [U]::keybd_event($k, 0, 0, 0) }; Wait-A 40; foreach ($k in 0x52, 0x12, 0x11) { [U]::keybd_event($k, 0, 2, 0) } }
function Get-Clip { try { [Windows.Forms.Clipboard]::GetText().GetHashCode() } catch { 0 } }
function Get-Now { Get-Content "$dir\live.txt" -Encoding UTF8 | Where-Object { $_ -match '"k":"now"' } | Select-Object -Last 1 | ForEach-Object { $_.Substring(6) | ConvertFrom-Json } }
for ($i = 0; $i -lt 60 -and [U]::Idle() -lt 4000; $i++) { Start-Sleep -Milliseconds 700 }
if ([U]::Idle() -lt 4000) { 'somebody is using the PC right now'; exit 2 }
$dir = Join-Path $env:TEMP ('venus-desk-' + [guid]::NewGuid().ToString('N').Substring(0, 8)); [void](New-Item -ItemType Directory $dir)
$p = Start-Process -PassThru "$PSScriptRoot\..\dist\Venus.exe" -ArgumentList '-data', "`"$dir`"", '-speech', "`"$Speech`"", '-no-window', '-silent'
$f = $null; $c = $null; $was = [Windows.Forms.Cursor]::Position
try {
  for ($i = 0; $i -lt 100 -and -not (Test-Path "$dir\address.txt"); $i++) { Start-Sleep -Milliseconds 100 }
  $url = Get-Content "$dir\address.txt"; $base = $url -replace '/enter.*', ''
  curl.exe -s -o NUL -c "$dir\jar" $url
  $c = Start-Process -PassThru -WindowStyle Hidden curl.exe -ArgumentList '-sN', '-b', "`"$dir\jar`"", '-H', 'Sec-Fetch-Site:same-origin', '-o', "`"$dir\live.txt`"", '--no-buffer', "$base/_live"
  $f = New-Object Windows.Forms.Form; $f.Text = 'Venus test'; $f.TopMost = $true; $f.Width = 900; $f.Height = 260; $f.StartPosition = 'CenterScreen'
  $t = New-Object Windows.Forms.TextBox; $t.Multiline = $true; $t.Dock = 'Fill'; $t.Font = New-Object Drawing.Font 'Georgia', 16
  $t.Text = 'Idris saw the comet first. It hung low over the water for an hour, and then the morning took it.'; $f.Controls.Add($t); $f.Show(); Wait-A 1500
  $o = $t.PointToScreen((New-Object Drawing.Point 6, 14)); $clip = Get-Clip
  # the shortcut
  [void][Windows.Forms.Cursor]::Position; [Windows.Forms.Cursor]::Position = $o; [U]::mouse_event(2, 0, 0, 0, 0); [U]::mouse_event(4, 0, 0, 0, 0); Wait-A 300
  if ([U]::GetForegroundWindow() -ne $f.Handle) { 'BAD  the test window is not in front'; exit 1 }
  $t.SelectAll(); Send-Shortcut; Wait-A 3000
  $live = Get-Content "$dir\live.txt" -Raw -Encoding UTF8; Test-That 'the shortcut reads the highlighted text' ($live -match 'Idris saw the comet first')
  Test-That 'what was copied before is back' ((Get-Clip) -eq $clip); $b = Get-Float 'Venus player'; Test-That 'the small player shows' $b; if ($b) { Save-Shot $b 'bar' }
  $n = Get-Now; Test-That 'it is being read' ($n.active -and -not $n.paused -and -not $n.waking); Test-That 'the other program keeps its place' ([U]::GetForegroundWindow() -eq $f.Handle)
  Send-Shortcut; Wait-A 1100; Test-That 'the shortcut again pauses' ((Get-Now).paused)
  $k = ($b.r - $b.l) / 316; [Windows.Forms.Cursor]::Position = New-Object Drawing.Point ([int]($b.l + 276 * $k)), ([int]($b.t + 34 * $k)); Wait-A 80; [U]::mouse_event(2, 0, 0, 0, 0); [U]::mouse_event(4, 0, 0, 0, 0); Wait-A 500
  Test-That 'its cross stops and hides it' (-not (Get-Float 'Venus player') -and -not (Get-Now).active)
  # the mouse
  [Windows.Forms.Cursor]::Position = $o; Wait-A 150; [U]::mouse_event(2, 0, 0, 0, 0); for ($i = 1; $i -le 10; $i++) { [Windows.Forms.Cursor]::Position = New-Object Drawing.Point ($o.X + 26 * $i), $o.Y; Wait-A 15 }; [U]::mouse_event(4, 0, 0, 0, 0); Wait-A 500
  $marked = $t.SelectedText; $b = Get-Float 'Read with Venus'; Test-That 'highlighting with the mouse shows the button' $b
  if ($b) { Save-Shot $b 'button'; [Windows.Forms.Cursor]::Position = New-Object Drawing.Point ([int](($b.l + $b.r) / 2)), ([int](($b.t + $b.b) / 2)); Wait-A 80; [U]::mouse_event(2, 0, 0, 0, 0); [U]::mouse_event(4, 0, 0, 0, 0); Wait-A 1800
    $x = (Get-Content "$dir\live.txt" -Encoding UTF8 | Where-Object { $_ -match '"k":"text"' } | Select-Object -Last 1).Substring(6) | ConvertFrom-Json
    Test-That "the button reads what was marked: $($x.text)" ($marked.Trim().Length -gt 3 -and $x.text.Trim() -eq $marked.Trim()); Test-That 'the button is gone' (-not (Get-Float 'Read with Venus')) }
  Test-That 'what was copied before is still there' ((Get-Clip) -eq $clip)
} finally {
  if ($f) { $f.Close() }; if ($c) { Stop-Process -Id $c.Id -Force -ErrorAction SilentlyContinue }; Stop-Process -Id $p.Id -Force -ErrorAction SilentlyContinue
  [Windows.Forms.Cursor]::Position = $was; Start-Sleep -Milliseconds 400; Remove-Item -Recurse -Force $dir -ErrorAction SilentlyContinue
}
exit $script:bad
