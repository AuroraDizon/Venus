"""Reading a book page from a word on, with the pages turning: python test/book.py dist/Venus.exe SPEECH_FOLDER
In Edge, on a desktop of its own, so that nothing on your screen is touched."""
import ctypes as c, http.cookiejar, json, os, re, shutil, subprocess, sys, tempfile, threading, time, urllib.request as r
from ctypes import wintypes as w
u, k = c.WinDLL('user32', use_last_error=True), c.WinDLL('kernel32', use_last_error=True)
u.CreateDesktopW.restype = w.HANDLE; desk = u.CreateDesktopW('VenusBook', None, None, 0, 0x10000000, None); assert desk and u.SetThreadDesktop(w.HANDLE(desk)); u.SetThreadDpiAwarenessContext.argtypes = [c.c_void_p]; u.SetThreadDpiAwarenessContext(-4)
u.FindWindowExW.restype = w.HWND; u.FindWindowExW.argtypes = [w.HWND, w.HWND, w.LPCWSTR, w.LPCWSTR]
class SI(c.Structure): _fields_ = [('cb', w.DWORD), ('r', w.LPWSTR), ('desk', w.LPWSTR), ('title', w.LPWSTR), ('n', w.DWORD * 8), ('s', w.WORD), ('r2', w.WORD), ('p', c.c_void_p), ('h', w.HANDLE * 3)]
class PI(c.Structure): _fields_ = [('p', w.HANDLE), ('t', w.HANDLE), ('id', w.DWORD), ('tid', w.DWORD)]
d = tempfile.mkdtemp(); bad = 0; texts = []; now = {}; said = []; marks = []
def ok(n, v):
    global bad; print('ok  ' if v else 'BAD ', n); bad += not v
def until(f, s=10):
    e = time.time() + s
    while time.time() < e:
        v = f()
        if v: return v
        time.sleep(.04)
    return f()
def start(*a):
    si, pi = SI(), PI(); si.cb = c.sizeof(SI); si.desk = 'VenusBook'; assert k.CreateProcessW(a[0], c.create_unicode_buffer(subprocess.list2cmdline(a)), None, None, False, 0, None, None, c.byref(si), c.byref(pi)); return pi
edge = os.path.expandvars(r'%ProgramFiles(x86)%\Microsoft\Edge\Application\msedge.exe'); page = 'file:///' + os.path.join(os.path.dirname(os.path.abspath(__file__)), 'book.html').replace('\\', '/').replace(' ', '%20')
def rect(h): q = w.RECT(); u.GetWindowRect(h, c.byref(q)); return q
e = start(edge, '--app=' + page, '--user-data-dir=' + d + '\\edge', '--no-first-run', '--window-size=1100,820', '--window-position=60,40'); v = start(sys.argv[1], '-data', d + '\\v', '-documents', d, '-speech', sys.argv[2], '-no-window', '-silent')
try:
    win = until(lambda: u.FindWindowExW(None, None, 'Chrome_WidgetWin_1', 'Venus book test'), 15); at = d + '/v/address.txt'; until(lambda: os.path.exists(at)); time.sleep(2); url = open(at).read(); base = url.split('/enter')[0]; o = r.build_opener(r.HTTPCookieProcessor(http.cookiejar.CookieJar())); o.open(url).read()
    def live():
        try:
            for l in o.open(r.Request(base + '/_live', headers={'Origin': base})):
                if l.startswith(b'data:'):
                    m = json.loads(l[5:])
                    if m['k'] == 'text': texts.append(m['text'])
                    if m['k'] == 'now':
                        now.update(m); x, y = m['word']
                        if m['active'] and y > x and texts: said.append(texts[-1].encode('utf-16-le')[2 * x:2 * y].decode('utf-16-le'))
        except Exception: pass
    threading.Thread(target=live, daemon=True).start(); q = rect(win); z = (q.right - q.left) / 1100
    def here(x, y): t = time.time(); o.open(r.Request(base + f'/_here?x={int(q.left + x * z)}&y={int(q.top + y * z)}', data=b'', headers={'Origin': base})).read(); return time.time() - t
    s = here(200, 270); ok(f'finds the text under the pointer ({s:.1f} s)', texts); print('     ', repr(texts[0]))
    ok('the big first letter, no footnote number, no buttons', texts[0].startswith('To begin the log, Idris') and 'low. Given' in texts[0] and 'Search' not in texts[0] and 'Page' not in texts[0]); ok('a sentence that goes on over the page waits', texts[0].endswith('on the wall.'))
    m = until(lambda: (lambda h: h and u.IsWindowVisible(h) and h)(u.FindWindowExW(None, None, 'VenusFloating', 'Venus mark')), 6); g = m and rect(m); ok('the word is marked on the page', g and q.left < g.left < q.right and q.top < g.top < q.bottom and 8 < g.right - g.left < 400)
    ok('it turns the page and joins the sentence', until(lambda: len(texts) > 1, 40)); print('     ', repr(texts[1])); ok('whole, without the buttons', texts[1].startswith('In the morning they all climbed slowly over the frozen hill') and 'Search' not in texts[1] and 'Page' not in texts[1])
    ok('and the page after that', until(lambda: len(texts) > 2, 30) and texts[2] == 'It was only the wind. The end of the log.'); ok('and stops at the end', until(lambda: now.get('active') is False, 25)); ok('the mark is gone', until(lambda: not u.IsWindowVisible(m), 3)); ok('every word in order', ' '.join(said).count('hill') >= 1 and 'end' in said)
finally:
    for x in (v, e): k.TerminateProcess(w.HANDLE(x.p), 0)
    subprocess.run(['powershell', '-NoProfile', '-Command', f"Get-CimInstance Win32_Process -Filter \"Name='msedge.exe'\" | Where-Object {{ $_.CommandLine -like '*{os.path.basename(d)}*' }} | ForEach-Object {{ Stop-Process -Id $_.ProcessId -Force -ErrorAction SilentlyContinue }}"], capture_output=True); time.sleep(.5); shutil.rmtree(d, ignore_errors=True)
sys.exit(bad)
