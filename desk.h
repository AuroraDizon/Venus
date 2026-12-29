// What Venus does on the Windows desktop: the shortcut, noticing that text was highlighted, the
// button and the small player that float above other programs, the tray icon, and the sound.
#ifndef VENUS_DESK_H
#define VENUS_DESK_H

enum { EV_READY = 1, EV_HERE, EV_HOTKEY, EV_MARKED, EV_AWAY, EV_CLICK, EV_MOVED, EV_OPEN, EV_MENU, EV_SCREEN };
enum { BUTTON = 0, BAR = 1, MARK = 2 };       // the floating windows
enum { M_OPEN = 1, M_CLIP, M_PAUSE, M_STOP, M_BUTTON, M_LOGIN, M_QUIT, M_MINI };

int  desk_run(void);                           // the message loop; returns when Venus should stop
void desk_quit(void);
int  desk_hotkey(int which, int mods, int vk);            // 1 when Windows gave it to us; vk 0 lets it go
void desk_watch(int on);                       // notice highlighting with the mouse
void desk_show(int which, int x, int y, int w, int h, const void *bgra);
void desk_hide(int which);
int  desk_pointer(void);
int  desk_text_cursor(void *cursor);
int  desk_dpi(int x, int y);
void desk_work(int x, int y, int *r);          // left, top, right, bottom of the screen there, without the taskbar
void desk_cursor(int *x, int *y);
void desk_menu_state(int active, int paused, int button, int login);
void desk_tip(const wchar_t *text);
void desk_balloon(const wchar_t *title, const wchar_t *text);

wchar_t *desk_grab(void);                      // the highlighted text of the program in front, or NULL; free() it
wchar_t *desk_clip(void);                      // the text that was copied last, or NULL; free() it

typedef struct venus_out venus_out;
venus_out *out_open(int hz);
int  out_write(venus_out *o, const short *a, int n);  // starts playing; one piece at a time
int  out_place(venus_out *o);                  // samples of that piece played so far; -1 when the speaker is gone
void out_pause(venus_out *o, int on);
void out_close(venus_out *o);
#endif
