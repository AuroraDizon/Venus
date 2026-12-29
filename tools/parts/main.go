// parts packs the speech engine's files into parts/parts.zip, which goes inside Venus.exe:
//
//	go run ./tools/parts onnxruntime.dll sherpa-onnx-c-api.dll
package main

import (
	"archive/zip"
	"compress/flate"
	"io"
	"log"
	"os"
	"path/filepath"
)

func main() {
	os.MkdirAll("parts", 0o755)
	f, err := os.Create("parts/parts.zip")
	check(err)
	z := zip.NewWriter(f)
	z.RegisterCompressor(zip.Deflate, func(w io.Writer) (io.WriteCloser, error) { return flate.NewWriter(w, 9) })
	for _, p := range os.Args[1:] {
		b, err := os.ReadFile(p)
		check(err)
		w, err := z.Create(filepath.Base(p))
		check(err)
		_, err = w.Write(b)
		check(err)
	}
	check(z.Close())
	check(f.Close())
}

func check(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
