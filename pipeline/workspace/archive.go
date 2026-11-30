// Copyright 2026 Woodpecker Authors
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

// Package workspace archives a segment directory and restores it for the next one.
// The archive is untrusted: unpacking rejects paths that leave the destination,
// links, and archives that exceed the limits the server sent with the task.
package workspace

import (
	"archive/zip"
	"bytes"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"
)

// ErrorPrefix marks a transfer failure. The server stores that as a segment
// system error, not as a step failure, including after the text crosses gRPC.
const ErrorPrefix = "workspace: "

// Errorf returns an error the server recognizes as a failed workspace transfer.
func Errorf(format string, args ...any) error {
	return fmt.Errorf(ErrorPrefix+format, args...)
}

// IsErrorText reports whether a workflow error string is a workspace transfer failure.
func IsErrorText(msg string) bool {
	return strings.HasPrefix(msg, ErrorPrefix)
}

// Limits bound one archive. Both values come from the server, not from the agent.
type Limits struct {
	MaxFiles int
	MaxBytes int64
}

// Pack writes the directory as a zip. Symlinks are rejected.
// The caller supplies the size and file limits from the task.
func Pack(root string, w io.Writer, limits Limits) error {
	if err := checkLimits(limits); err != nil {
		return err
	}
	root = filepath.Clean(root)
	zw := zip.NewWriter(w)
	var entries int
	var unpacked int64
	err := filepath.WalkDir(root, func(current string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if current == root {
			return nil
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		if info.Mode()&os.ModeSymlink != 0 {
			return Errorf("symlink %s is not archived", current)
		}
		rel, err := filepath.Rel(root, current)
		if err != nil {
			return err
		}
		name := filepath.ToSlash(rel)
		entries++
		if entries > limits.MaxFiles {
			return Errorf("exceeds %d files", limits.MaxFiles)
		}
		if d.IsDir() {
			_, err = zw.Create(name + "/")
			return err
		}
		if unpacked+info.Size() > limits.MaxBytes {
			return Errorf("exceeds %d uncompressed bytes", limits.MaxBytes)
		}
		hdr, err := zip.FileInfoHeader(info)
		if err != nil {
			return err
		}
		hdr.Name = name
		hdr.Method = zip.Deflate
		out, err := zw.CreateHeader(hdr)
		if err != nil {
			return err
		}
		f, err := os.Open(current)
		if err != nil {
			return err
		}
		n, copyErr := io.Copy(out, f)
		closeErr := f.Close()
		unpacked += n
		if copyErr != nil {
			return copyErr
		}
		return closeErr
	})
	if err != nil {
		_ = zw.Close()
		return err
	}
	if err := zw.Close(); err != nil {
		return err
	}
	return nil
}

// Unpack extracts a zip into dest.
// On any rejected entry or limit, the destination is removed.
func Unpack(r io.Reader, dest string, limits Limits) error {
	if err := checkLimits(limits); err != nil {
		return err
	}
	compressed, err := io.ReadAll(io.LimitReader(r, limits.MaxBytes+1))
	if err != nil {
		return err
	}
	if int64(len(compressed)) > limits.MaxBytes {
		return Errorf("archive exceeds %d bytes", limits.MaxBytes)
	}
	reader, err := zip.NewReader(bytes.NewReader(compressed), int64(len(compressed)))
	if err != nil {
		return Errorf("archive is not a zip: %v", err)
	}
	if err := os.MkdirAll(dest, 0o700); err != nil {
		return err
	}
	root, err := os.OpenRoot(dest)
	if err != nil {
		return err
	}
	defer root.Close()

	var entries int
	var unpacked int64
	for _, file := range reader.File {
		if err := unpackEntry(root, file, limits, &entries, &unpacked); err != nil {
			_ = os.RemoveAll(dest)
			return err
		}
	}
	return nil
}

func unpackEntry(root *os.Root, file *zip.File, limits Limits, entries *int, unpacked *int64) error {
	if file.FileInfo().Mode()&os.ModeType != 0 && !file.FileInfo().IsDir() {
		return Errorf("entry %q is not a regular file", file.Name)
	}
	name, skip, err := entryName(file.Name)
	if err != nil {
		return err
	}
	if skip {
		return nil
	}
	*entries++
	if *entries > limits.MaxFiles {
		return Errorf("exceeds %d files", limits.MaxFiles)
	}
	if file.FileInfo().IsDir() {
		return mkdirAll(root, name)
	}
	if *unpacked+int64(file.UncompressedSize64) > limits.MaxBytes {
		return Errorf("exceeds %d uncompressed bytes", limits.MaxBytes)
	}
	parent := path.Dir(name)
	if parent != "." {
		if err := mkdirAll(root, parent); err != nil {
			return err
		}
	}
	rc, err := file.Open()
	if err != nil {
		return err
	}
	defer rc.Close()
	out, err := root.Create(name)
	if err != nil {
		return err
	}
	remaining := limits.MaxBytes - *unpacked
	n, copyErr := io.Copy(out, io.LimitReader(rc, remaining+1))
	closeErr := out.Close()
	if copyErr != nil {
		return copyErr
	}
	if closeErr != nil {
		return closeErr
	}
	if n > remaining {
		return Errorf("exceeds %d uncompressed bytes", limits.MaxBytes)
	}
	*unpacked += n
	return nil
}

func entryName(name string) (string, bool, error) {
	if name == "" || strings.ContainsRune(name, 0) || strings.ContainsAny(name, `\:`) {
		return "", false, Errorf("entry %q is not allowed", name)
	}
	if strings.HasPrefix(name, "/") || path.IsAbs(name) {
		return "", false, Errorf("entry %q escapes the workspace", name)
	}
	cleaned := path.Clean(name)
	if cleaned == "." {
		return "", true, nil
	}
	if cleaned == ".." || strings.HasPrefix(cleaned, "../") {
		return "", false, Errorf("entry %q escapes the workspace", name)
	}
	return cleaned, false, nil
}

func mkdirAll(root *os.Root, rel string) error {
	acc := ""
	for _, part := range strings.Split(rel, "/") {
		if part == "" || part == "." {
			continue
		}
		if acc == "" {
			acc = part
		} else {
			acc += "/" + part
		}
		err := root.Mkdir(acc, 0o700)
		if err != nil && !errors.Is(err, os.ErrExist) {
			return err
		}
	}
	return nil
}

func checkLimits(limits Limits) error {
	if limits.MaxFiles <= 0 || limits.MaxBytes <= 0 {
		return Errorf("limits are missing")
	}
	return nil
}
