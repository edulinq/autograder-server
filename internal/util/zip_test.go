package util

import (
	"archive/zip"
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Build an in-memory zip archive.
// Entries whose name ends in "/" are dirs, all others are files with the content "content".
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

func TestUnzipFromBytesBase(test *testing.T) {
	baseDir := MustMkDirTemp("test-internal.util.unzip-base-")
	defer RemoveDirent(baseDir)

	outDir := filepath.Join(baseDir, "out")
	err := os.MkdirAll(outDir, 0755)
	if err != nil {
		test.Fatalf("Failed to create out dir: '%v'.", err)
	}

	data := makeTestZip(test, []string{"a.txt", "dir/", "dir/b.txt", "dir/../c.txt"})

	err = UnzipFromBytes(data, outDir)
	if err != nil {
		test.Fatalf("Failed to unzip: '%v'.", err)
	}

	for _, relpath := range []string{"a.txt", filepath.Join("dir", "b.txt"), "c.txt"} {
		path := filepath.Join(outDir, relpath)
		if !IsFile(path) {
			test.Errorf("Expected file does not exist: '%s'.", path)
		}
	}
}

// Entries with names that point outside of the output dir ("zip slip") must be rejected.
func TestUnzipFromBytesBreakContainment(test *testing.T) {
	testCases := []string{
		"../escaped.txt",
		"dir/../../escaped.txt",
		"../out-sibling/escaped.txt",
		"../",
	}

	for i, testCase := range testCases {
		baseDir := MustMkDirTemp("test-internal.util.unzip-containment-")
		defer RemoveDirent(baseDir)

		outDir := filepath.Join(baseDir, "out")
		err := os.MkdirAll(outDir, 0755)
		if err != nil {
			test.Fatalf("Case %d: Failed to create out dir: '%v'.", i, err)
		}

		// Also create the sibling dir, so the only reason a write could fail is containment.
		err = os.MkdirAll(filepath.Join(baseDir, "out-sibling"), 0755)
		if err != nil {
			test.Fatalf("Case %d: Failed to create sibling dir: '%v'.", i, err)
		}

		data := makeTestZip(test, []string{"safe.txt", testCase})

		err = UnzipFromBytes(data, outDir)
		if err == nil {
			test.Errorf("Case %d: Unzip of '%s' did not return an error.", i, testCase)
		} else if !strings.Contains(err.Error(), "breaks containment") {
			test.Errorf("Case %d: Error does not mention containment: '%v'.", i, err)
		}

		escapedPaths := []string{
			filepath.Join(baseDir, "escaped.txt"),
			filepath.Join(baseDir, "out-sibling", "escaped.txt"),
		}

		for _, path := range escapedPaths {
			if PathExists(path) {
				test.Errorf("Case %d: Unzip of '%s' wrote a file outside of the output dir: '%s'.", i, testCase, path)
			}
		}
	}
}

// Archives created by this package must still be extractable after the containment check.
func TestZipToBytesUnzipFromBytesRoundTrip(test *testing.T) {
	baseDir := MustMkDirTemp("test-internal.util.zip-roundtrip-")
	defer RemoveDirent(baseDir)

	sourceDir := filepath.Join(baseDir, "source")
	err := os.MkdirAll(filepath.Join(sourceDir, "nested", "deeper"), 0755)
	if err != nil {
		test.Fatalf("Failed to create source dirs: '%v'.", err)
	}

	relpaths := []string{"top.txt", filepath.Join("nested", "mid.txt"), filepath.Join("nested", "deeper", "low.txt")}
	for _, relpath := range relpaths {
		err = os.WriteFile(filepath.Join(sourceDir, relpath), []byte(relpath), 0644)
		if err != nil {
			test.Fatalf("Failed to write source file '%s': '%v'.", relpath, err)
		}
	}

	data, err := ZipToBytes(sourceDir, "", true)
	if err != nil {
		test.Fatalf("Failed to zip: '%v'.", err)
	}

	outDir := filepath.Join(baseDir, "out")
	err = os.MkdirAll(outDir, 0755)
	if err != nil {
		test.Fatalf("Failed to create out dir: '%v'.", err)
	}

	err = UnzipFromBytes(data, outDir)
	if err != nil {
		test.Fatalf("Failed to unzip: '%v'.", err)
	}

	for _, relpath := range relpaths {
		// The archive root is the name of the source dir.
		path := filepath.Join(outDir, "source", relpath)

		content, err := os.ReadFile(path)
		if err != nil {
			test.Errorf("Failed to read extracted file '%s': '%v'.", path, err)
			continue
		}

		if string(content) != relpath {
			test.Errorf("Extracted file '%s' has the wrong content. Expected: '%s', Actual: '%s'.", path, relpath, string(content))
		}
	}
}
