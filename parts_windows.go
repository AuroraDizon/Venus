//go:build !fake

package main

// The speech engine (sherpa-onnx and ONNX Runtime) travels inside Venus.exe, so there's nothing
// beside it to lose. At the start it is put in Venus's own folder and loaded from there.

/*
typedef struct { const char *name; void **at; } venus_part;
extern venus_part venus_parts[];
static const char *part_name(int i) { return venus_parts[i].name; }
static void part_set(int i, void *p) { *venus_parts[i].at = p; }
*/
import "C"

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	_ "embed"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"unsafe"

	"golang.org/x/sys/windows"
)

//go:embed parts/parts.zip
var partsZip []byte

// loadParts must run before anything asks the speech engine for something.
func loadParts(cache string) error {
	z, err := zip.NewReader(bytes.NewReader(partsZip), int64(len(partsZip)))
	if err != nil {
		return err
	}
	sum := sha256.Sum256(partsZip)
	dir := filepath.Join(cache, "engine", hex.EncodeToString(sum[:6]))
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	var engine windows.Handle
	for _, f := range z.File { // onnxruntime.dll first: the other needs it, and Windows has an older one of its own
		r, err := f.Open()
		if err != nil {
			return err
		}
		want, err := io.ReadAll(r)
		r.Close()
		if err != nil {
			return err
		}
		at := filepath.Join(dir, f.Name)
		if have, err := os.ReadFile(at); err != nil || !bytes.Equal(have, want) {
			if err := writeWhole(at, want); err != nil {
				// another Venus, starting too, may have put it there and be using it
				if have, e := os.ReadFile(at); e != nil || !bytes.Equal(have, want) {
					return err
				}
			}
		}
		if engine, err = windows.LoadLibraryEx(at, 0, windows.LOAD_WITH_ALTERED_SEARCH_PATH); err != nil {
			return fmt.Errorf("%s: %w", f.Name, err)
		}
	}
	for i := C.int(0); C.part_name(i) != nil; i++ {
		name := C.GoString(C.part_name(i))
		p, err := windows.GetProcAddress(engine, name)
		if err != nil {
			return fmt.Errorf("%s: %w", name, err)
		}
		C.part_set(i, *(*unsafe.Pointer)(unsafe.Pointer(&p)))
	}
	if l, err := os.ReadDir(filepath.Dir(dir)); err == nil { // the engines of older versions
		for _, d := range l {
			if d.Name() != filepath.Base(dir) {
				os.RemoveAll(filepath.Join(filepath.Dir(dir), d.Name()))
			}
		}
	}
	return nil
}
