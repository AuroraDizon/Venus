// gui marks a program as one with windows of its own, so that Windows doesn't open a terminal with
// it. Some C compilers (zig) leave -H windowsgui out: go run ./tools/gui dist/Venus.exe
package main

import (
	"encoding/binary"
	"log"
	"os"
)

func main() {
	b, err := os.ReadFile(os.Args[1])
	if err != nil {
		log.Fatal(err)
	}
	pe := int(binary.LittleEndian.Uint32(b[0x3c:]))
	if string(b[pe:pe+4]) != "PE\x00\x00" {
		log.Fatal("not a Windows program")
	}
	const windows = 2
	binary.LittleEndian.PutUint16(b[pe+24+68:], windows)
	if err := os.WriteFile(os.Args[1], b, 0o755); err != nil {
		log.Fatal(err)
	}
}
