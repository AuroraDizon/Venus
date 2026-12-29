#define UNICODE
#define _UNICODE
#ifndef _WIN32_WINNT
#define _WIN32_WINNT 0x0A00
#endif
#define COBJMACROS
#include <windows.h>
#include <initguid.h>
#include <uiautomation.h>
#include <stdlib.h>
#include <string.h>
#include "book.h"

static IUIAutomation *ui;
static IUIAutomationElement *doc;
static IUIAutomationTextPattern *pat;
static HWND top;

static BOOL CALLBACK wake(HWND h, LPARAM l) {
	wchar_t n[64] = L"";
	DWORD_PTR r;
	GetClassNameW(h, n, 64);
	// browsers only describe their pages once something like a screen reader asks
	if (!wcscmp(n, L"Chrome_RenderWidgetHostHWND") || !wcscmp(n, L"MozillaWindowClass")) {
		SendMessageTimeoutW(h, WM_GETOBJECT, 0, 1, SMTO_ABORTIFHUNG, 500, &r);
		SendMessageTimeoutW(h, WM_GETOBJECT, 0, UiaRootObjectId, SMTO_ABORTIFHUNG, 500, &r);
	}
	return TRUE;
}

void book_close(void) {
	if (pat) IUIAutomationTextPattern_Release(pat);
	if (doc) IUIAutomationElement_Release(doc);
	pat = NULL; doc = NULL; top = NULL;
}

static IUIAutomationTextPattern *pattern(IUIAutomationElement *e) {
	IUIAutomationTextPattern *p = NULL;
	if (FAILED(IUIAutomationElement_GetCurrentPatternAs(e, UIA_TextPatternId, &IID_IUIAutomationTextPattern, (void **)&p))) return NULL;
	return p;
}

static int length(IUIAutomationTextRange *r) {
	BSTR s = NULL;
	if (FAILED(IUIAutomationTextRange_GetText(r, -1, &s)) || !s) return 0;
	int n = (int)SysStringLen(s);
	SysFreeString(s);
	return n;
}

int book_open(int x, int y) {
	book_close();
	if (!ui) {
		CoInitializeEx(NULL, COINIT_MULTITHREADED);
		if (FAILED(CoCreateInstance(&CLSID_CUIAutomation, NULL, CLSCTX_INPROC_SERVER, &IID_IUIAutomation, (void **)&ui))) { ui = NULL; return 0; }
	}
	POINT p = {x, y};
	HWND h = WindowFromPoint(p);
	if (!h) return 0;
	top = GetAncestor(h, GA_ROOT);
	wake(top, 0);
	EnumChildWindows(top, wake, 0);
	IUIAutomationTreeWalker *walk = NULL;
	IUIAutomation_get_RawViewWalker(ui, &walk);
	if (!walk) return 0;
	for (int t = 0; t < 14 && !pat; t++) {
		if (t) Sleep(200);
		IUIAutomationElement *e = NULL;
		if (FAILED(IUIAutomation_ElementFromPoint(ui, p, &e))) e = NULL;
		for (int i = 0; e && i < 60; i++) { // the outermost document wins: pages are made of several
			CONTROLTYPEID k = 0;
			IUIAutomationElement_get_CurrentControlType(e, &k);
			IUIAutomationTextPattern *q = k == UIA_DocumentControlTypeId || (!pat && k == UIA_EditControlTypeId) ? pattern(e) : NULL;
			if (q) {
				if (pat) IUIAutomationTextPattern_Release(pat);
				if (doc) IUIAutomationElement_Release(doc);
				pat = q; doc = e;
				IUIAutomationElement_AddRef(e);
			}
			IUIAutomationElement *up = NULL;
			if (FAILED(IUIAutomationTreeWalker_GetParentElement(walk, e, &up))) up = NULL;
			IUIAutomationElement_Release(e);
			e = up;
		}
		if (e) IUIAutomationElement_Release(e);
		if (pat) {
			IUIAutomationTextRange *r = NULL;
			int n = 0;
			if (SUCCEEDED(IUIAutomationTextPattern_get_DocumentRange(pat, &r)) && r) { n = length(r); IUIAutomationTextRange_Release(r); }
			if (n < 3) { // the browser is still putting it together
				IUIAutomationTextPattern_Release(pat);
				IUIAutomationElement_Release(doc);
				pat = NULL; doc = NULL;
			}
		}
	}
	IUIAutomationTreeWalker_Release(walk);
	return pat != NULL;
}

static IUIAutomationTextRange *whole(void) {
	IUIAutomationTextRange *r = NULL;
	return pat && SUCCEEDED(IUIAutomationTextPattern_get_DocumentRange(pat, &r)) ? r : NULL;
}

// before counts the letters in front of a range.
static int before(IUIAutomationTextRange *q) {
	IUIAutomationTextRange *r = whole();
	int n = -1;
	if (r) {
		if (SUCCEEDED(IUIAutomationTextRange_MoveEndpointByRange(r, TextPatternRangeEndpoint_End, q, TextPatternRangeEndpoint_Start))) n = length(r);
		IUIAutomationTextRange_Release(r);
	}
	return n;
}

static IUIAutomationElement *button(const wchar_t **names) {
	IUIAutomationElement *e = NULL;
	for (int i = 0; doc && names[i] && !e; i++) {
		VARIANT a, b;
		VariantInit(&a); VariantInit(&b);
		a.vt = VT_BSTR; a.bstrVal = SysAllocString(names[i]);
		b.vt = VT_I4; b.lVal = UIA_ButtonControlTypeId;
		IUIAutomationCondition *n = NULL, *k = NULL, *both = NULL;
		IUIAutomation_CreatePropertyConditionEx(ui, UIA_NamePropertyId, a, PropertyConditionFlags_IgnoreCase, &n);
		IUIAutomation_CreatePropertyCondition(ui, UIA_ControlTypePropertyId, b, &k);
		if (n && k) IUIAutomation_CreateAndCondition(ui, n, k, &both);
		if (both) IUIAutomationElement_FindFirst(doc, TreeScope_Descendants, both, &e);
		if (both) IUIAutomationCondition_Release(both);
		if (n) IUIAutomationCondition_Release(n);
		if (k) IUIAutomationCondition_Release(k);
		VariantClear(&a);
	}
	return e;
}

static const wchar_t *onward[] = {L"Next page", L"Go to next page", L"Page forward", L"Turn page forward", L"N\u00e4chste Seite", L"Page suivante", L"P\u00e1gina siguiente", NULL};
static const wchar_t *backward[] = {L"Previous page", L"Go to previous page", L"Page back", L"Turn page back", L"Vorherige Seite", L"Page pr\u00e9c\u00e9dente", L"P\u00e1gina anterior", NULL};

int book_text(wchar_t **out, int *cut) {
	*out = NULL; *cut = -1;
	IUIAutomationTextRange *r = whole();
	if (!r) return 0;
	BSTR s = NULL;
	IUIAutomationTextRange_GetText(r, -1, &s);
	IUIAutomationTextRange_Release(r);
	if (!s) return 0;
	UINT n = SysStringLen(s);
	if (n > 4000000) n = 4000000;
	wchar_t *w = malloc(((size_t)n + 1) * sizeof *w);
	if (w) { // a 0 in it would end the text early
		for (UINT i = 0; i < n; i++) w[i] = s[i] ? s[i] : L' ';
		w[n] = 0;
	}
	SysFreeString(s);
	*out = w;
	const wchar_t **l[] = {backward, onward};
	for (int i = 0; i < 2; i++) {
		IUIAutomationElement *e = button(l[i]);
		IUIAutomationTextRange *q = NULL;
		if (e && SUCCEEDED(IUIAutomationTextPattern_RangeFromChild(pat, e, &q)) && q) {
			int at = before(q);
			if (at >= 0 && (*cut < 0 || at < *cut)) *cut = at;
			IUIAutomationTextRange_Release(q);
		}
		if (e) IUIAutomationElement_Release(e);
	}
	return w != NULL;
}

int book_place(int x, int y) {
	POINT p = {x, y};
	IUIAutomationTextRange *q = NULL;
	if (!pat || FAILED(IUIAutomationTextPattern_RangeFromPoint(pat, p, &q)) || !q) return -1;
	IUIAutomationTextRange_ExpandToEnclosingUnit(q, TextUnit_Word);
	int n = before(q);
	IUIAutomationTextRange_Release(q);
	return n;
}

int book_rect(int from, int n, int *out) {
	IUIAutomationTextRange *r = whole();
	int moved, ok = 0;
	if (!r || IsIconic(top)) { if (r) IUIAutomationTextRange_Release(r); return 0; }
	SAFEARRAY *a = NULL;
	double *d;
	if (SUCCEEDED(IUIAutomationTextRange_MoveEndpointByUnit(r, TextPatternRangeEndpoint_Start, TextUnit_Character, from, &moved)) && moved == from &&
	    SUCCEEDED(IUIAutomationTextRange_MoveEndpointByRange(r, TextPatternRangeEndpoint_End, r, TextPatternRangeEndpoint_Start)) &&
	    SUCCEEDED(IUIAutomationTextRange_MoveEndpointByUnit(r, TextPatternRangeEndpoint_End, TextUnit_Character, n, &moved)) &&
	    SUCCEEDED(IUIAutomationTextRange_GetBoundingRectangles(r, &a)) && a) {
		LONG hi = -1;
		SafeArrayGetUBound(a, 1, &hi);
		if (hi >= 3 && SUCCEEDED(SafeArrayAccessData(a, (void **)&d))) {
			out[0] = (int)d[0]; out[1] = (int)d[1]; out[2] = (int)d[2]; out[3] = (int)d[3];
			SafeArrayUnaccessData(a);
			POINT m = {out[0] + out[2] / 2, out[1] + out[3] / 2};
			HWND h = WindowFromPoint(m);
			ok = out[2] > 1 && out[3] > 1 && h && GetAncestor(h, GA_ROOT) == top; // not when another window lies over it
		}
		SafeArrayDestroy(a);
	}
	IUIAutomationTextRange_Release(r);
	return ok;
}

int book_can_turn(void) {
	IUIAutomationElement *e = button(onward);
	BOOL on = FALSE;
	if (e) { IUIAutomationElement_get_CurrentIsEnabled(e, &on); IUIAutomationElement_Release(e); }
	return on;
}

int book_turn(void) {
	IUIAutomationElement *e = button(onward);
	IUIAutomationInvokePattern *p = NULL;
	int ok = 0;
	if (e) {
		if (SUCCEEDED(IUIAutomationElement_GetCurrentPatternAs(e, UIA_InvokePatternId, &IID_IUIAutomationInvokePattern, (void **)&p)) && p) {
			ok = SUCCEEDED(IUIAutomationInvokePattern_Invoke(p));
			IUIAutomationInvokePattern_Release(p);
		}
		IUIAutomationElement_Release(e);
	}
	return ok;
}
