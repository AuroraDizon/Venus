# Building Venus

- `main.go` starting; `web.go` ties it together, and serves the window (a web server only this PC can reach)
- `desk.c`, `desk.go` the shortcut, noticing highlighted text, copying it, the tray, the floating windows, the sound
- `book.c`, `book.go`, `page.go` reading a page from the pointer on and turning it, through UI Automation; the mark on the page
- `float.go` draws the button and the small player; `player.go` the reading; `split.go` sentences and words
- `shelf.go` the texts kept in Venus, in `%AppData%\Venus\saved` (phone: `Shelf.java`)
- `export.go` Word, PDF and text; `sound.go` MP3, through Windows' own encoder
- `say.go`, `reader.go` the voices (Kokoro, through sherpa-onnx); `models.go` fetches them, or takes Pallas's copy
- `web/` the window; `android/` the phone app. They share `web/gas.js` (Venus, a WebGL shader) and `web/theme.js` (the themes)
- `android/src/.../Float.java` the floating planet and its small player; `Screen.java` reading from a tap, an accessibility service; `Paste.java` looks at what was copied
- After changing the clouds: `node tools/still.js VIOLET.png NATURAL.png`, `python tools/planet.py VIOLET.png NATURAL.png`, `python tools/emblem.py venus` (the sign on the icons), for the icons and the picture shown without a graphics card
- `parts_windows.go` unpacks the speech engine, as in Pallas; `tools/stubs.py` makes `parts_windows_amd64.S` again after a new sherpa-onnx

Windows (Go, Python 3, and a C compiler: mingw-w64, or zig.exe through a `zcc.cmd` with `@"...\zig.exe" cc -target x86_64-windows-gnu %*`):

    python tools/winres.py venus.ico 0.8.3      # after changing the icon or version
    CC=path/to/zcc.cmd bash tools/pack.sh       # gives dist/Venus.exe

Android: `python android/build.py --tools ... --platform ... --jdk ... --keys FOLDER` (see the top of the file).

The version is in `main.go`, the winres command and `android/AndroidManifest.xml` (with `versionCode`).

Tests: `go test .`; `node test/window.js SPEECH OUT` (Playwright); `powershell -STA -File test/desk.ps1 -Speech SPEECH -Out OUT`, which uses the real mouse for some seconds; `Venus.exe -say "..." -voice george -out x.wav`.
