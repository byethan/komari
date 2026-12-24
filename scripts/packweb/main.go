// Package the default dashboard as a deterministic tar.zst without extra tools.
package main

import (
	"archive/tar"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/klauspost/compress/zstd"
)

func pack(src, dest string) error {
	out, err := os.CreateTemp(filepath.Dir(dest), "dashboard-*")
	if err != nil {
		return err
	}
	defer os.Remove(out.Name())
	defer out.Close()
	zw, err := zstd.NewWriter(out, zstd.WithEncoderConcurrency(1), zstd.WithEncoderLevel(zstd.SpeedBetterCompression))
	if err != nil {
		return err
	}
	tw := tar.NewWriter(zw)
	err = filepath.WalkDir(src, func(path string, d fs.DirEntry, e error) error {
		if e != nil {
			return e
		}
		if d.IsDir() {
			return nil
		}
		info, e := d.Info()
		if e != nil {
			return e
		}
		if !info.Mode().IsRegular() {
			return fmt.Errorf("unexpected dashboard file: %s", d.Name())
		}
		name, e := filepath.Rel(src, path)
		if e != nil {
			return e
		}
		f, e := os.Open(path)
		if e != nil {
			return e
		}
		defer f.Close()
		if e = tw.WriteHeader(&tar.Header{Name: filepath.ToSlash(name), Size: info.Size(), Mode: 0644, Typeflag: tar.TypeReg}); e != nil {
			return e
		}
		_, e = io.Copy(tw, f)
		return e
	})
	if err != nil {
		return err
	}
	if err = tw.Close(); err != nil {
		return err
	}
	if err = zw.Close(); err != nil {
		return err
	}
	if err = out.Close(); err != nil {
		return err
	}
	return os.Rename(out.Name(), dest)
}
func main() {
	if len(os.Args) != 3 {
		panic("usage: packweb dist destination")
	}
	if err := pack(os.Args[1], os.Args[2]); err != nil {
		panic(err)
	}
}
