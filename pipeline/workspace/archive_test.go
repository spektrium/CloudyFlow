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

package workspace

import (
	"archive/zip"
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestUnpackRejectsPathsThatLeaveTheWorkspace(t *testing.T) {
	limits := Limits{MaxFiles: 10, MaxBytes: 1 << 20}
	cases := []string{"../outside.txt", "/tmp/outside.txt", `..\outside.txt`}
	for _, name := range cases {
		t.Run(name, func(t *testing.T) {
			dest := t.TempDir()
			err := Unpack(bytes.NewReader(zipWith(t, name, "x")), dest, limits)
			require.Error(t, err)
			assert.True(t, IsErrorText(err.Error()))
			_, statErr := os.Stat(filepath.Join(dest, "outside.txt"))
			assert.True(t, os.IsNotExist(statErr))
		})
	}
}

func TestUnpackDropsAPartialTreeWhenALaterEntryEscapes(t *testing.T) {
	buf := new(bytes.Buffer)
	zw := zip.NewWriter(buf)
	ok, err := zw.Create("kept.txt")
	require.NoError(t, err)
	_, err = ok.Write([]byte("keep"))
	require.NoError(t, err)
	bad, err := zw.Create("../escape.txt")
	require.NoError(t, err)
	_, err = bad.Write([]byte("no"))
	require.NoError(t, err)
	require.NoError(t, zw.Close())

	dest := t.TempDir()
	err = Unpack(bytes.NewReader(buf.Bytes()), dest, Limits{MaxFiles: 10, MaxBytes: 1 << 20})
	require.Error(t, err)
	_, statErr := os.Stat(filepath.Join(dest, "kept.txt"))
	assert.True(t, os.IsNotExist(statErr))
}

func TestUnpackRejectsSymlinksAndLimits(t *testing.T) {
	buf := new(bytes.Buffer)
	zw := zip.NewWriter(buf)
	hdr := &zip.FileHeader{Name: "link"}
	hdr.SetMode(os.ModeSymlink | 0o777)
	w, err := zw.CreateHeader(hdr)
	require.NoError(t, err)
	_, err = w.Write([]byte("/tmp/other"))
	require.NoError(t, err)
	require.NoError(t, zw.Close())

	dest := t.TempDir()
	err = Unpack(bytes.NewReader(buf.Bytes()), dest, Limits{MaxFiles: 10, MaxBytes: 1 << 20})
	require.Error(t, err)

	err = Unpack(bytes.NewReader(zipWith(t, "a.txt", "hello")), dest, Limits{MaxFiles: 1, MaxBytes: 4})
	require.Error(t, err)
	_, statErr := os.Stat(filepath.Join(dest, "a.txt"))
	assert.True(t, os.IsNotExist(statErr))
}

func TestPackAndUnpackRoundTrip(t *testing.T) {
	src := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(src, "plan.txt"), []byte("tofu-plan"), 0o600))

	buf := new(bytes.Buffer)
	require.NoError(t, Pack(src, buf, Limits{MaxFiles: 10, MaxBytes: 1 << 20}))

	dest := t.TempDir()
	require.NoError(t, Unpack(bytes.NewReader(buf.Bytes()), dest, Limits{MaxFiles: 10, MaxBytes: 1 << 20}))
	body, err := os.ReadFile(filepath.Join(dest, "plan.txt"))
	require.NoError(t, err)
	assert.Equal(t, "tofu-plan", string(body))
}

func zipWith(t *testing.T, name, body string) []byte {
	t.Helper()
	buf := new(bytes.Buffer)
	zw := zip.NewWriter(buf)
	w, err := zw.Create(name)
	require.NoError(t, err)
	_, err = w.Write([]byte(body))
	require.NoError(t, err)
	require.NoError(t, zw.Close())
	return buf.Bytes()
}
