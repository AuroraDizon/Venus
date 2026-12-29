// Reading a page from a place on it, as screen readers do: through Windows' UI Automation. All of these are
// called from one thread of their own (book.go).
#ifndef VENUS_BOOK_H
#define VENUS_BOOK_H
int  book_open(int x, int y);                 // the text under this point; 0 when Windows shows none there
int  book_text(wchar_t **out, int *cut);      // all of its text (free() it); cut: where the page's own buttons begin, or -1
int  book_place(int x, int y);                // how many letters are before the word at this point, or -1
int  book_rect(int from, int n, int *r);      // where these letters are on the screen; 0 when they aren't to be seen
int  book_can_turn(void);
int  book_turn(void);                         // presses "next page"
void book_close(void);
#endif
