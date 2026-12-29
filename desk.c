#define UNICODE
#define _UNICODE
#ifndef _WIN32_WINNT
#define _WIN32_WINNT 0x0A00
#endif
#include <windows.h>
#include <windowsx.h>
#include <shellapi.h>
#include <mmsystem.h>
#include <stdlib.h>
#include <string.h>
#include "desk.h"

extern void deskEvent(int kind, int a, int b); // in desk.go; it only puts the event in a queue

#define WM_TRAY (WM_APP + 1)
#define WM_HOT  (WM_APP + 2)
#define WM_HOOK (WM_APP + 3)
#define WM_NOTE (WM_APP + 4)

static HWND win, floating[3];
static HHOOK hook;
static UINT taskbar;
static NOTIFYICONDATAW tray;
static int m_active, m_paused, m_button = 1, m_login;
static HCURSOR ibeam, arrow;

// ---- highlighting

// Programs may draw a text cursor of their own, such as a large one: tall, thin in the middle, and as thin
// a little way in from its ends, which the arrows for resizing aren't.
static int looks_like_text(HCURSOR c) {
	static HCURSOR last;
	static int was;
	if (c == last) return was;
	last = c;
	was = 0;
	ICONINFO i;
	if (!c || !GetIconInfo(c, &i)) return 0;
	BITMAP m;
	HBITMAP b = i.hbmColor ? i.hbmColor : i.hbmMask;
	if (GetObjectW(b, sizeof m, &m) && m.bmWidth > 0 && m.bmWidth <= 512 && m.bmHeight > 0 && m.bmHeight <= 1024) {
		int w = m.bmWidth, h = m.bmHeight, tall = i.hbmColor ? h : h / 2;
		BITMAPINFO f = {0};
		f.bmiHeader.biSize = sizeof f.bmiHeader;
		f.bmiHeader.biWidth = w;
		f.bmiHeader.biHeight = -h;
		f.bmiHeader.biPlanes = 1;
		f.bmiHeader.biBitCount = 32;
		DWORD *p = calloc((size_t)w * h, 4);
		HDC dc = GetDC(NULL);
		if (p && GetDIBits(dc, b, 0, h, p, &f, DIB_RGB_COLORS)) {
			int alpha = 0, l = w, r = -1, t = tall, e = -1;
			for (int k = 0; k < w * h; k++) alpha |= (p[k] >> 24) != 0;
			#define SEEN(x, y) (!i.hbmColor ? (p[(y + tall) * w + x] & 0xffffff) != 0 || (p[y * w + x] & 0xffffff) == 0 : alpha ? (p[y * w + x] >> 24) > 60 : (p[y * w + x] & 0xffffff) != 0)
			for (int y = 0; y < tall; y++) for (int x = 0; x < w; x++) if (SEEN(x, y)) {
				if (x < l) l = x;
				if (x > r) r = x;
				if (y < t) t = y;
				if (y > e) e = y;
			}
			int wide = r - l + 1, high = e - t + 1, n[3] = {0};
			if (high >= 12 && high * 10 >= wide * 16) {
				int at[3] = {t + high / 5, t + high / 2, t + high * 4 / 5};
				for (int k = 0; k < 3; k++) for (int x = l; x <= r; x++) n[k] += SEEN(x, at[k]);
				int hot = (int)i.yHotspot - t;
				was = n[1] > 0 && n[1] * 5 <= high * 2 && n[0] <= n[1] + 1 + high / 20 && n[2] <= n[1] + 1 + high / 20 && hot * 4 > high && hot * 4 < high * 3;
			}
			#undef SEEN
		}
		ReleaseDC(NULL, dc);
		free(p);
	}
	if (i.hbmColor) DeleteObject(i.hbmColor);
	DeleteObject(i.hbmMask);
	return was;
}

static int over_text(POINT p) {
	CURSORINFO c = {sizeof c};
	int have = GetCursorInfo(&c);
	if (have && (c.hCursor == ibeam || looks_like_text(c.hCursor))) return 1;
	wchar_t n[64] = L"";
	HWND h = WindowFromPoint(p);
	if (h) GetClassNameW(h, n, 64);
	if (!wcscmp(n, L"_WwG")) return 1; // Word draws a text cursor of its own
	// pages and the programs made of them often keep the arrow over their text; not on the scroll bars
	if (have && c.hCursor == arrow && (!wcscmp(n, L"Chrome_RenderWidgetHostHWND") || !wcscmp(n, L"MozillaWindowClass"))) {
		RECT r;
		return GetWindowRect(h, &r) && p.x < r.right - 26 && p.y < r.bottom - 22;
	}
	return 0;
}

static LRESULT CALLBACK mouse(int code, WPARAM w, LPARAM l) {
	static POINT down, last;
	static DWORD lastTime;
	static int text, twice, ours;
	if (code == HC_ACTION) {
		MSLLHOOKSTRUCT *m = (MSLLHOOKSTRUCT *)l;
		if (w == WM_LBUTTONDOWN) {
			HWND h = WindowFromPoint(m->pt);
			ours = h && (h == floating[0] || h == floating[1]);
			if (!ours) {
				PostMessageW(win, WM_NOTE, EV_AWAY, 0);
				twice = m->time - lastTime < GetDoubleClickTime() && abs(m->pt.x - last.x) < 5 && abs(m->pt.y - last.y) < 5;
				last = down = m->pt;
				lastTime = m->time;
				text = over_text(m->pt);
			}
		} else if (w == WM_LBUTTONUP && !ours) {
			int moved = abs(m->pt.x - down.x) > 8 || abs(m->pt.y - down.y) > 8;
			if (moved) lastTime = 0;
			if ((moved || twice) && (text || (moved && over_text(m->pt)))) PostMessageW(win, WM_NOTE, EV_MARKED, MAKELPARAM(m->pt.x, m->pt.y));
		} else if (w == WM_MOUSEWHEEL || w == WM_RBUTTONDOWN) {
			PostMessageW(win, WM_NOTE, EV_AWAY, 0);
		}
	}
	return CallNextHookEx(NULL, code, w, l);
}

// ---- the floating windows

static LRESULT CALLBACK float_proc(HWND h, UINT m, WPARAM w, LPARAM l) {
	static POINT from, at;
	static int moving;
	int which = h == floating[BAR] ? BAR : BUTTON;
	switch (m) {
	case WM_MOUSEACTIVATE: return MA_NOACTIVATE; // the program with the highlighted text stays in front
	case WM_LBUTTONDOWN: {
		RECT r;
		GetCursorPos(&from);
		GetWindowRect(h, &r);
		at.x = r.left; at.y = r.top;
		moving = 0;
		SetCapture(h);
		return 0;
	}
	case WM_MOUSEMOVE:
		if (GetCapture() == h && which == BAR) {
			POINT p;
			GetCursorPos(&p);
			if (abs(p.x - from.x) > 5 || abs(p.y - from.y) > 5) moving = 1;
			if (moving) SetWindowPos(h, 0, at.x + p.x - from.x, at.y + p.y - from.y, 0, 0, SWP_NOSIZE | SWP_NOZORDER | SWP_NOACTIVATE);
		}
		return 0;
	case WM_LBUTTONUP:
		if (GetCapture() == h) {
			ReleaseCapture();
			if (moving) {
				RECT r;
				GetWindowRect(h, &r);
				deskEvent(EV_MOVED, r.left, r.top);
			} else {
				deskEvent(EV_CLICK, which, (int)(l & 0x7fff7fff)); // both places in one
			}
			moving = 0;
		}
		return 0;
	}
	return DefWindowProcW(h, m, w, l);
}

typedef struct { int x, y, w, h; const void *px; } picture;

void desk_show(int which, int x, int y, int w, int h, const void *bgra) {
	HWND f = floating[which];
	if (!f) return;
	BITMAPINFO bi = {0};
	bi.bmiHeader.biSize = sizeof bi.bmiHeader;
	bi.bmiHeader.biWidth = w;
	bi.bmiHeader.biHeight = -h;
	bi.bmiHeader.biPlanes = 1;
	bi.bmiHeader.biBitCount = 32;
	void *bits;
	HDC screen = GetDC(NULL), dc = CreateCompatibleDC(screen);
	HBITMAP b = CreateDIBSection(dc, &bi, DIB_RGB_COLORS, &bits, NULL, 0);
	if (b) {
		memcpy(bits, bgra, (size_t)w * h * 4);
		HGDIOBJ old = SelectObject(dc, b);
		POINT to = {x, y}, zero = {0, 0};
		SIZE s = {w, h};
		BLENDFUNCTION bf = {AC_SRC_OVER, 0, 255, AC_SRC_ALPHA};
		// while it's being dragged, it stays where the mouse has it
		UpdateLayeredWindow(f, screen, x == INT_MIN ? NULL : &to, &s, dc, &zero, 0, &bf, ULW_ALPHA);
		SelectObject(dc, old);
		DeleteObject(b);
	}
	DeleteDC(dc);
	ReleaseDC(NULL, screen);
	if (!IsWindowVisible(f)) SetWindowPos(f, HWND_TOPMOST, 0, 0, 0, 0, SWP_NOMOVE | SWP_NOSIZE | SWP_NOACTIVATE | SWP_SHOWWINDOW);
}

void desk_hide(int which) {
	if (floating[which] && IsWindowVisible(floating[which])) ShowWindowAsync(floating[which], SW_HIDE);
}

int desk_pointer(void) { // how large the pointer is set; 32 is usual
	DWORD v = 32, n = sizeof v;
	if (RegGetValueW(HKEY_CURRENT_USER, L"Control Panel\\Cursors", L"CursorBaseSize", RRF_RT_REG_DWORD, NULL, &v, &n) != ERROR_SUCCESS || v < 32 || v > 256) v = 32;
	return (int)v;
}

int desk_text_cursor(void *c) { return looks_like_text((HCURSOR)c); }

int desk_dpi(int x, int y) {
	typedef HRESULT(WINAPI * F)(HMONITOR, int, UINT *, UINT *);
	static F f;
	if (!f) f = (F)(void *)GetProcAddress(LoadLibraryW(L"shcore.dll"), "GetDpiForMonitor");
	POINT p = {x, y};
	UINT a = 96, b = 96;
	if (f) f(MonitorFromPoint(p, MONITOR_DEFAULTTONEAREST), 0, &a, &b);
	return (int)a;
}

void desk_work(int x, int y, int *r) {
	POINT p = {x, y};
	MONITORINFO m = {sizeof m};
	GetMonitorInfoW(MonitorFromPoint(p, MONITOR_DEFAULTTONEAREST), &m);
	r[0] = m.rcWork.left; r[1] = m.rcWork.top; r[2] = m.rcWork.right; r[3] = m.rcWork.bottom;
}

void desk_cursor(int *x, int *y) {
	POINT p = {0, 0};
	GetCursorPos(&p);
	*x = p.x; *y = p.y;
}

// ---- the tray icon

static void tray_add(void) {
	tray.cbSize = sizeof tray;
	tray.hWnd = win;
	tray.uID = 1;
	tray.uFlags = NIF_MESSAGE | NIF_ICON | NIF_TIP | NIF_SHOWTIP;
	tray.uCallbackMessage = WM_TRAY;
	if (!tray.hIcon) tray.hIcon = (HICON)LoadImageW(GetModuleHandleW(NULL), MAKEINTRESOURCEW(1), IMAGE_ICON, GetSystemMetrics(SM_CXSMICON), GetSystemMetrics(SM_CYSMICON), 0);
	if (!tray.hIcon) tray.hIcon = LoadIconW(NULL, (LPCWSTR)IDI_APPLICATION);
	if (!tray.szTip[0]) wcscpy(tray.szTip, L"Venus");
	Shell_NotifyIconW(NIM_ADD, &tray);
}

void desk_tip(const wchar_t *text) {
	wcsncpy(tray.szTip, text, 127);
	if (tray.hWnd) Shell_NotifyIconW(NIM_MODIFY, &tray);
}

void desk_balloon(const wchar_t *title, const wchar_t *text) {
	NOTIFYICONDATAW n = tray;
	n.uFlags = NIF_INFO;
	wcsncpy(n.szInfoTitle, title, 63);
	n.szInfoTitle[63] = 0;
	wcsncpy(n.szInfo, text, 255);
	n.szInfo[255] = 0;
	n.dwInfoFlags = NIIF_NONE | NIIF_NOSOUND | NIIF_RESPECT_QUIET_TIME;
	Shell_NotifyIconW(NIM_MODIFY, &n);
}

void desk_menu_state(int active, int paused, int button, int login) {
	m_active = active; m_paused = paused; m_button = button; m_login = login;
}

static void tray_menu(void) {
	HMENU m = CreatePopupMenu();
	AppendMenuW(m, MF_STRING, M_OPEN, L"Open Venus");
	AppendMenuW(m, MF_STRING, M_MINI, L"Mini player");
	AppendMenuW(m, MF_STRING, M_CLIP, L"Read what I copied");
	if (m_active) {
		AppendMenuW(m, MF_STRING, M_PAUSE, m_paused ? L"Go on reading" : L"Pause");
		AppendMenuW(m, MF_STRING, M_STOP, L"Stop reading");
	}
	AppendMenuW(m, MF_SEPARATOR, 0, NULL);
	AppendMenuW(m, MF_STRING | (m_button ? MF_CHECKED : 0), M_BUTTON, L"Show a button when I highlight text");
	AppendMenuW(m, MF_STRING | (m_login ? MF_CHECKED : 0), M_LOGIN, L"Start with Windows");
	AppendMenuW(m, MF_SEPARATOR, 0, NULL);
	AppendMenuW(m, MF_STRING, M_QUIT, L"Quit Venus");
	SetMenuDefaultItem(m, M_OPEN, FALSE);
	POINT p;
	GetCursorPos(&p);
	SetForegroundWindow(win);
	int c = TrackPopupMenu(m, TPM_RETURNCMD | TPM_NONOTIFY | TPM_RIGHTBUTTON, p.x, p.y, 0, win, NULL);
	PostMessageW(win, WM_NULL, 0, 0);
	DestroyMenu(m);
	if (c) deskEvent(EV_MENU, c, 0);
}

// ---- the hidden window everything comes to

static LRESULT CALLBACK proc(HWND h, UINT m, WPARAM w, LPARAM l) {
	switch (m) {
	case WM_HOTKEY: {
		POINT p = {0, 0};
		GetCursorPos(&p);
		deskEvent(w == 2 ? EV_HERE : EV_HOTKEY, p.x, p.y);
		return 0;
	}
	case WM_NOTE:
		if (w == EV_MARKED) deskEvent(EV_MARKED, (short)LOWORD(l), (short)HIWORD(l));
		else deskEvent((int)w, 0, 0);
		return 0;
	case WM_HOT:
		UnregisterHotKey(h, 1 + (int)(w >> 8));
		return l == 0 || RegisterHotKey(h, 1 + (int)(w >> 8), (UINT)(w & 255) | MOD_NOREPEAT, (UINT)l);
	case WM_HOOK:
		if (hook) { UnhookWindowsHookEx(hook); hook = NULL; }
		if (w) hook = SetWindowsHookExW(WH_MOUSE_LL, mouse, GetModuleHandleW(NULL), 0);
		// Windows drops a hook without a word when the PC was too busy for it once: take it up again now and then
		if (w) SetTimer(h, 1, 20000, NULL); else KillTimer(h, 1);
		return 0;
	case WM_TIMER:
		if (hook && !(GetAsyncKeyState(VK_LBUTTON) & 0x8000)) {
			UnhookWindowsHookEx(hook);
			hook = SetWindowsHookExW(WH_MOUSE_LL, mouse, GetModuleHandleW(NULL), 0);
		}
		return 0;
	case WM_TRAY:
		if (LOWORD(l) == WM_LBUTTONUP) deskEvent(EV_OPEN, 0, 0);
		if (LOWORD(l) == WM_RBUTTONUP) tray_menu();
		return 0;
	case WM_DISPLAYCHANGE: deskEvent(EV_SCREEN, 0, 0); return 0;
	case WM_CLOSE: DestroyWindow(h); return 0;
	case WM_DESTROY:
		Shell_NotifyIconW(NIM_DELETE, &tray);
		KillTimer(h, 1);
		if (hook) UnhookWindowsHookEx(hook);
		PostQuitMessage(0);
		return 0;
	}
	if (taskbar && m == taskbar) { tray_add(); return 0; } // Explorer started again
	return DefWindowProcW(h, m, w, l);
}

int desk_run(void) {
	HINSTANCE me = GetModuleHandleW(NULL);
	ibeam = LoadCursorW(NULL, (LPCWSTR)IDC_IBEAM);
	arrow = LoadCursorW(NULL, (LPCWSTR)IDC_ARROW);
	WNDCLASSW c = {0};
	c.lpfnWndProc = proc;
	c.hInstance = me;
	c.lpszClassName = L"VenusDesk";
	RegisterClassW(&c);
	WNDCLASSW f = {0};
	f.lpfnWndProc = float_proc;
	f.hInstance = me;
	f.lpszClassName = L"VenusFloating";
	f.hCursor = LoadCursorW(NULL, (LPCWSTR)IDC_HAND);
	RegisterClassW(&f);
	win = CreateWindowExW(WS_EX_TOOLWINDOW, L"VenusDesk", L"Venus in the tray", WS_POPUP, 0, 0, 0, 0, NULL, NULL, me, NULL);
	if (!win) return 1;
	for (int i = 0; i < 3; i++) // the mark on the page lets every click through
		floating[i] = CreateWindowExW(WS_EX_LAYERED | WS_EX_TOPMOST | WS_EX_TOOLWINDOW | WS_EX_NOACTIVATE | (i == MARK ? WS_EX_TRANSPARENT : 0), L"VenusFloating", i == BUTTON ? L"Read with Venus" : i == BAR ? L"Venus player" : L"Venus mark", WS_POPUP, 0, 0, 1, 1, NULL, NULL, me, NULL);
	taskbar = RegisterWindowMessageW(L"TaskbarCreated");
	tray_add();
	deskEvent(EV_READY, 0, 0);
	MSG m;
	while (GetMessageW(&m, NULL, 0, 0) > 0) {
		TranslateMessage(&m);
		DispatchMessageW(&m);
	}
	return 0;
}

void desk_quit(void) { PostMessageW(win, WM_CLOSE, 0, 0); }
int  desk_hotkey(int which, int mods, int vk) { return (int)SendMessageW(win, WM_HOT, which << 8 | mods, vk); }
void desk_watch(int on) { SendMessageW(win, WM_HOOK, on, 0); }

// ---- the clipboard

static int clip_open(void) {
	for (int i = 0; i < 25; i++) {
		if (OpenClipboard(win)) return 1;
		Sleep(12);
	}
	return 0;
}

static wchar_t *clip_text(void) { // the clipboard is open
	HANDLE h = GetClipboardData(CF_UNICODETEXT);
	const wchar_t *p = h ? GlobalLock(h) : NULL;
	if (!p) return NULL;
	size_t most = GlobalSize(h) / sizeof(wchar_t), n = 0;
	while (n < most && p[n]) n++;
	wchar_t *s = n ? malloc((n + 1) * sizeof(wchar_t)) : NULL;
	if (s) { memcpy(s, p, n * sizeof(wchar_t)); s[n] = 0; }
	GlobalUnlock(h);
	return s;
}

wchar_t *desk_clip(void) {
	if (!clip_open()) return NULL;
	wchar_t *s = clip_text();
	CloseClipboard();
	return s;
}

typedef struct { UINT kind; HGLOBAL h; } kept;

static int clip_keep(kept *k, int max) { // the clipboard is open
	int n = 0;
	size_t all = 0;
	for (UINT f = 0; n < max && (f = EnumClipboardFormats(f));) {
		if (f == CF_BITMAP || f == CF_PALETTE || f == CF_METAFILEPICT || f == CF_ENHMETAFILE || f == CF_OWNERDISPLAY || (f >= CF_DSPTEXT && f <= CF_DSPENHMETAFILE) || (f >= CF_PRIVATEFIRST && f <= CF_GDIOBJLAST)) continue;
		HANDLE h = GetClipboardData(f);
		size_t size = h ? GlobalSize(h) : 0;
		void *p = size ? GlobalLock(h) : NULL;
		if (!p) continue;
		if ((all += size) < 256u << 20) {
			HGLOBAL c = GlobalAlloc(GMEM_MOVEABLE, size);
			void *q = c ? GlobalLock(c) : NULL;
			if (q) {
				memcpy(q, p, size);
				GlobalUnlock(c);
				k[n].kind = f;
				k[n++].h = c;
			}
		}
		GlobalUnlock(h);
	}
	return n;
}

static void clip_restore(kept *k, int n) {
	int open = clip_open();
	if (open) EmptyClipboard();
	for (int i = 0; i < n; i++)
		if (!open || !SetClipboardData(k[i].kind, k[i].h)) GlobalFree(k[i].h);
	if (open) {
		// what was there is in Windows' clipboard history already
		HGLOBAL z = GlobalAlloc(GMEM_MOVEABLE | GMEM_ZEROINIT, 4);
		if (z && !SetClipboardData(RegisterClipboardFormatW(L"CanIncludeInClipboardHistory"), z)) GlobalFree(z);
		CloseClipboard();
	}
}

static int held(int vk) { return GetAsyncKeyState(vk) & 0x8000; }

static void press(WORD vk, int up) {
	INPUT i = {0};
	i.type = INPUT_KEYBOARD;
	i.ki.wVk = vk;
	i.ki.wScan = (WORD)MapVirtualKeyW(vk, MAPVK_VK_TO_VSC);
	i.ki.dwFlags = (up ? KEYEVENTF_KEYUP : 0) | (vk == VK_INSERT || vk == VK_RCONTROL || vk == VK_RMENU || vk == VK_LWIN || vk == VK_RWIN ? KEYEVENTF_EXTENDEDKEY : 0);
	SendInput(1, &i, sizeof i);
}

static int changed(DWORD was, int ms) {
	for (int t = 0; t < ms; t += 10) {
		if (GetClipboardSequenceNumber() != was) return 1;
		Sleep(10);
	}
	return 0;
}

// The program in front is asked to copy, with Ctrl Insert: Ctrl C would stop whatever runs in a
// terminal when nothing is highlighted there. Then the clipboard gets back what it had.
wchar_t *desk_grab(void) {
	static const WORD mods[] = {VK_LCONTROL, VK_RCONTROL, VK_LMENU, VK_RMENU, VK_LSHIFT, VK_RSHIFT, VK_LWIN, VK_RWIN};
	for (int t = 0; t < 1500; t += 10) {
		int any = 0;
		for (int i = 0; i < 8; i++) any |= held(mods[i]);
		if (!any) break;
		Sleep(10);
	}
	for (int i = 0; i < 8; i++) if (held(mods[i])) press(mods[i], 1);
	kept k[64];
	if (!clip_open()) return NULL;
	int n = clip_keep(k, 64);
	CloseClipboard();
	DWORD was = GetClipboardSequenceNumber();
	press(VK_LCONTROL, 0);
	press(VK_INSERT, 0);
	press(VK_INSERT, 1);
	press(VK_LCONTROL, 1);
	int got = changed(was, 600);
	if (!got) { // older programs know this one
		GUITHREADINFO g = {sizeof g};
		DWORD_PTR r;
		HWND f = GetForegroundWindow();
		if (f && GetGUIThreadInfo(GetWindowThreadProcessId(f, NULL), &g) && g.hwndFocus) {
			SendMessageTimeoutW(g.hwndFocus, WM_COPY, 0, 0, SMTO_ABORTIFHUNG, 300, &r);
			got = changed(was, 150);
		}
	}
	if (!got) {
		for (int i = 0; i < n; i++) GlobalFree(k[i].h);
		return NULL;
	}
	wchar_t *s = NULL;
	for (int i = 0; i < 20 && !s; i++) { // some programs empty it first and fill it a moment later
		if (clip_open()) {
			s = clip_text();
			int none = CountClipboardFormats() > 0;
			CloseClipboard();
			if (!s && none && i > 4) break;
		}
		if (!s) Sleep(15);
	}
	Sleep(30);
	clip_restore(k, n);
	return s;
}

// ---- the sound

struct venus_out { HWAVEOUT w; WAVEHDR h; DWORD base; int n, has; };

venus_out *out_open(int hz) {
	venus_out *o = calloc(1, sizeof *o);
	WAVEFORMATEX f = {WAVE_FORMAT_PCM, 1, (DWORD)hz, (DWORD)hz * 2, 2, 16, 0};
	if (waveOutOpen(&o->w, WAVE_MAPPER, &f, 0, 0, CALLBACK_NULL) != MMSYSERR_NOERROR) { free(o); return NULL; }
	return o;
}

static void out_drop(venus_out *o) {
	if (!o->has) return;
	waveOutReset(o->w);
	waveOutUnprepareHeader(o->w, &o->h, sizeof o->h);
	free(o->h.lpData);
	memset(&o->h, 0, sizeof o->h);
	o->has = 0;
}

int out_write(venus_out *o, const short *a, int n) {
	out_drop(o); // resetting also sets the place back to 0
	o->h.lpData = malloc((size_t)n * 2);
	memcpy(o->h.lpData, a, (size_t)n * 2);
	o->h.dwBufferLength = (DWORD)n * 2;
	o->n = n;
	o->has = 1;
	if (waveOutPrepareHeader(o->w, &o->h, sizeof o->h) != MMSYSERR_NOERROR) return 0;
	MMTIME t = {TIME_SAMPLES};
	o->base = waveOutGetPosition(o->w, &t, sizeof t) == MMSYSERR_NOERROR && t.wType == TIME_SAMPLES ? t.u.sample : 0;
	return waveOutWrite(o->w, &o->h, sizeof o->h) == MMSYSERR_NOERROR;
}

int out_place(venus_out *o) {
	if (o->h.dwFlags & WHDR_DONE) return o->n;
	MMTIME t = {TIME_SAMPLES};
	if (waveOutGetPosition(o->w, &t, sizeof t) != MMSYSERR_NOERROR) return -1;
	DWORD s = t.wType == TIME_SAMPLES ? t.u.sample : t.wType == TIME_BYTES ? t.u.cb / 2 : 0;
	s -= o->base;
	return s > (DWORD)o->n ? o->n - 1 : (int)s;
}

void out_pause(venus_out *o, int on) { if (on) waveOutPause(o->w); else waveOutRestart(o->w); }

void out_close(venus_out *o) {
	waveOutRestart(o->w);
	out_drop(o);
	waveOutClose(o->w);
	free(o);
}
