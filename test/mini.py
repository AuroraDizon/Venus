"""The small player, clicked for real: python test/mini.py dist/Venus.exe SPEECH_FOLDER
On a desktop of its own, so that nothing on your screen is touched."""
import ctypes as c, http.cookiejar, json, os, shutil, subprocess, sys, tempfile, threading, time, urllib.request as r
from ctypes import wintypes as w
u, k = c.WinDLL('user32', use_last_error=True), c.WinDLL('kernel32', use_last_error=True)
u.CreateDesktopW.restype = w.HANDLE; desk = u.CreateDesktopW('VenusMini', None, None, 0, 0x10000000, None); assert desk and u.SetThreadDesktop(w.HANDLE(desk))
u.FindWindowExW.restype = w.HWND; u.FindWindowExW.argtypes = [w.HWND, w.HWND, w.LPCWSTR, w.LPCWSTR]; u.PostMessageW.argtypes = [w.HWND, c.c_uint, c.c_size_t, c.c_ssize_t]
class SI(c.Structure): _fields_ = [('cb', w.DWORD), ('r', w.LPWSTR), ('desk', w.LPWSTR), ('title', w.LPWSTR), ('n', w.DWORD * 8), ('s', w.WORD), ('r2', w.WORD), ('p', c.c_void_p), ('h', w.HANDLE * 3)]
class PI(c.Structure): _fields_ = [('p', w.HANDLE), ('t', w.HANDLE), ('id', w.DWORD), ('tid', w.DWORD)]
d = tempfile.mkdtemp(); si, pi = SI(), PI(); si.cb = c.sizeof(SI); si.desk = 'VenusMini'; bad = 0
def ok(n, v):
    global bad; print('ok  ' if v else 'BAD ', n); bad += not v
def until(f, s=6):
    e = time.time() + s
    while time.time() < e:
        v = f()
        if v: return v
        time.sleep(.05)
    return f()
def bar():
    h = u.FindWindowExW(None, None, 'VenusFloating', 'Venus player'); q = w.RECT()
    if not h or not u.IsWindowVisible(h): return None
    u.GetWindowRect(h, c.byref(q)); return h, q.right - q.left, q.bottom - q.top
def page(): return u.FindWindowExW(None, None, 'Chrome_WidgetWin_1', 'Venus')
def click(x, y):
    h, wide, _ = bar(); z = wide / size; at = int(x * z) | int(y * z) << 16; u.PostMessageW(h, 0x201, 1, at); u.PostMessageW(h, 0x202, 0, at); time.sleep(.35)
assert k.CreateProcessW(sys.argv[1], c.create_unicode_buffer(subprocess.list2cmdline([sys.argv[1], '-data', d, '-documents', d, '-speech', sys.argv[2], '-no-window', '-silent'])), None, None, False, 0, None, None, c.byref(si), c.byref(pi)); size = 420
try:
    until(lambda: os.path.exists(d + '/address.txt')); time.sleep(.6); url = open(d + '/address.txt').read(); base = url.split('/enter')[0]; o = r.build_opener(r.HTTPCookieProcessor(http.cookiejar.CookieJar())); o.open(url).read(); now = {'active': False}
    def ask(p, v=None): return o.open(r.Request(base + p, data=json.dumps(v or {}).encode(), headers={'Origin': base})).read()
    def live():
        global now
        try:
            for l in o.open(r.Request(base + '/_live', headers={'Origin': base})):
                if l.startswith(b'data:'):
                    v = json.loads(l[5:])
                    if v['k'] == 'now': now = v
        except Exception: pass
    threading.Thread(target=live, daemon=True).start(); time.sleep(.3)
    ok('no small player at first', not bar()); text = 'Mara set the telescope down on the flat stone and waited. ' * 6
    ask('/_mini', {'Text': text}); b = until(bar); ok('Mini player shows it, with nothing being read', b); shape = b and round(b[1] / b[2], 1)
    click(146, 64); ok('its play button reads the text of the window', until(lambda: now['active'] and not now['waking'], 9)); w0 = now['word']; time.sleep(1); ok('words go on', now['word'] != w0)
    click(146, 64); ok('and pauses', until(lambda: now['paused'])); click(146, 64); click(276, 64); ok('the bookmark saves', until(lambda: os.path.isdir(d + '/saved') and len(os.listdir(d + '/saved')) == 1)); click(232, 64); ok('speed', json.load(open(d + '/settings.json'))['speed'] == 1.2)
    click(350, 64); b2 = until(lambda: bar() and bar()[1] == bar()[2] and bar()); ok('the minus leaves only the planet', b2); ok('and she reads on', now['active'])
    size = 72; click(36, 36); size = 420; ok('a click on the planet brings the player back', until(lambda: bar() and round(bar()[1] / bar()[2], 1) == shape))
    click(314, 64); ok('the arrows open the window', until(page, 9)); time.sleep(2.5); ok('and the small player goes', not bar())
    ask('/_mini', {'Text': ''}); ok('small again: the window is minimized, not closed', until(lambda: page() and u.IsIconic(page()) and bar())); time.sleep(.5); click(386, 64); ok('the cross stops and hides it', until(lambda: not bar() and not now['active']))
finally:
    h = page(); h and u.PostMessageW(h, 16, 0, 0); time.sleep(.6); k.TerminateProcess(w.HANDLE(pi.p), 0); time.sleep(.6); shutil.rmtree(d, ignore_errors=True)
sys.exit(bad)
