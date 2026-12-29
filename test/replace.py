"""A newer Venus takes over from an older one: python test/replace.py OLD.exe NEW.exe
On a desktop of its own, so that a Venus you are using isn't touched."""
import ctypes as c, json, os, subprocess, sys, tempfile, time, urllib.request, shutil
from ctypes import wintypes as w
u, k = c.WinDLL('user32', use_last_error=True), c.WinDLL('kernel32', use_last_error=True)
u.CreateDesktopW.restype = w.HANDLE; assert u.CreateDesktopW('VenusTest', None, None, 0, 0x10000000, None)
class SI(c.Structure): _fields_ = [('cb', w.DWORD), ('r', w.LPWSTR), ('desk', w.LPWSTR), ('title', w.LPWSTR), ('n', w.DWORD * 8), ('s', w.WORD), ('r2', w.WORD), ('p', c.c_void_p), ('h', w.HANDLE * 3)]
class PI(c.Structure): _fields_ = [('p', w.HANDLE), ('t', w.HANDLE), ('id', w.DWORD), ('tid', w.DWORD)]
d = tempfile.mkdtemp()
def start(exe):
    si, pi = SI(), PI(); si.cb = c.sizeof(SI); si.desk = 'VenusTest'
    assert k.CreateProcessW(exe, c.create_unicode_buffer(subprocess.list2cmdline([exe, '-data', d, '-speech', d, '-no-window', '-silent'])), None, None, False, 0, None, None, c.byref(si), c.byref(pi)); return pi
gone = lambda p, ms=0: k.WaitForSingleObject(w.HANDLE(p.p), ms) == 0
bad = 0
def ok(n, v):
    global bad; print('ok  ' if v else 'BAD ', n); bad += not v
a = start(sys.argv[1]); time.sleep(3); ok('the old one runs', not gone(a)); port = json.load(open(d + '/session.json'))['port']
b = start(sys.argv[2]); ok('the old one makes room', gone(a, 9000)); time.sleep(3); ok('the new one runs', not gone(b))
s = json.load(open(d + '/session.json')); ok('and answers with themes', b'id="looks"' in urllib.request.urlopen(f"http://127.0.0.1:{s['port']}/").read())
for p in (a, b):
    if not gone(p): k.TerminateProcess(w.HANDLE(p.p), 0)
time.sleep(.5); shutil.rmtree(d, ignore_errors=True); sys.exit(bad)
