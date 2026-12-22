package util

import (
	"archive/zip"
	"bytes"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestUnzipFromBytes(test *testing.T) {
	testCases := []struct {
		names          []string
		expectedPaths  []string
		errorSubstring string
	}{
		// Base
		{
			[]string{"a.txt", "dir/", "dir/b.txt", "dir/../c.txt"},
			[]string{"a.txt", filepath.Join("dir", "b.txt"), "c.txt"},
			"",
		},

		// Containment
		{
			[]string{"safe.txt", "../escaped.txt"},
			nil,
			"breaks containment",
		},
		{
			[]string{"safe.txt", "dir/../../escaped.txt"},
			nil,
			"breaks containment",
		},
		{
			[]string{"safe.txt", "../out-sibling/escaped.txt"},
			nil,
			"breaks containment",
		},
	}

	for i, testCase := range testCases {
		baseDir := MustMkDirTemp("test-internal.util.unzip-")
		defer RemoveDirent(baseDir)

		outDir := filepath.Join(baseDir, "out")

		// The sibling dir exists, so a successful escape would not fail on a missing dir.
		for _, dir := range []string{outDir, filepath.Join(baseDir, "out-sibling")} {
			err := os.MkdirAll(dir, 0755)
			if err != nil {
				test.Fatalf("Case %d: Failed to create dir '%s': '%v'.", i, dir, err)
			}
		}

		err := UnzipFromBytes(makeTestZip(test, testCase.names), outDir)
		if err != nil {
			if testCase.errorSubstring == "" {
				test.Errorf("Case %d: Unexpected error: '%v'.", i, err)
			} else if !strings.Contains(err.Error(), testCase.errorSubstring) {
				test.Errorf("Case %d: Error does not contain '%s': '%v'.", i, testCase.errorSubstring, err)
			}
		} else if testCase.errorSubstring != "" {
			test.Errorf("Case %d: Did not get expected error containing '%s'.", i, testCase.errorSubstring)
		}

		for _, relpath := range testCase.expectedPaths {
			path := filepath.Join(outDir, relpath)
			if !IsFile(path) {
				test.Errorf("Case %d: Expected file does not exist: '%s'.", i, path)
			}
		}

		// Nothing may be written outside of the output dir.
		err = filepath.WalkDir(baseDir, func(path string, dirent fs.DirEntry, err error) error {
			if err != nil {
				return err
			}

			if !dirent.IsDir() && !strings.HasPrefix(path, outDir+string(filepath.Separator)) {
				test.Errorf("Case %d: File written outside of the output dir: '%s'.", i, path)
			}

			return nil
		})
		if err != nil {
			test.Fatalf("Case %d: Failed to walk base dir: '%v'.", i, err)
		}
	}
}

// Build an in-memory zip archive.
// Names that end in "/" are dirs, all other names are files.
func makeTestZip(test *testing.T, names []string) []byte {
	buffer := new(bytes.Buffer)
	writer := zip.NewWriter(buffer)

	for _, name := range names {
		entry, err := writer.Create(name)
		if err != nil {
			test.Fatalf("Failed to create zip entry '%s': '%v'.", name, err)
		}

		if !strings.HasSuffix(name, "/") {
			_, err = entry.Write([]byte("content"))
			if err != nil {
				test.Fatalf("Failed to write zip entry '%s': '%v'.", name, err)
			}
		}
	}

	err := writer.Close()
	if err != nil {
		test.Fatalf("Failed to close zip writer: '%v'.", err)
	}

	return buffer.Bytes()
}
