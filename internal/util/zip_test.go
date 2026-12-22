package util

import (
	"archive/zip"
	"bytes"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// Test unzipping with a set of zip entries.
// Each case runs in a fresh temp dir that holds:
// the output dir ("out"),
// a sibling dir of the output dir ("out-sibling"),
// and a link inside of the output dir that points to the sibling dir ("out/link").
// The sibling dir exists so that a successful escape will not fail on a missing dir.
// After each case, all dirents in the temp dir are checked against the expected dirents,
// so anything that was written outside of the output dir (or unexpectedly inside of it) will be caught.
func TestUnzipFromBytes(test *testing.T) {
	testCases := []struct {
		names           []string
		expectedDirents []string
		errorSubstring  string
	}{
		// Base
		{
			[]string{"a.txt", "dir/", "dir/b.txt", "dir/../c.txt"},
			[]string{
				"out",
				"out-sibling",
				filepath.Join("out", "a.txt"),
				filepath.Join("out", "c.txt"),
				filepath.Join("out", "dir"),
				filepath.Join("out", "dir", "b.txt"),
				filepath.Join("out", "link"),
			},
			"",
		},

		// Containment
		{
			[]string{"safe.txt", "../escaped.txt"},
			[]string{"out", "out-sibling", filepath.Join("out", "link"), filepath.Join("out", "safe.txt")},
			"breaks containment",
		},
		{
			[]string{"safe.txt", "dir/../../escaped.txt"},
			[]string{"out", "out-sibling", filepath.Join("out", "link"), filepath.Join("out", "safe.txt")},
			"breaks containment",
		},
		{
			[]string{"safe.txt", "../out-sibling/escaped.txt"},
			[]string{"out", "out-sibling", filepath.Join("out", "link"), filepath.Join("out", "safe.txt")},
			"breaks containment",
		},

		// Containment via a link.
		{
			[]string{"safe.txt", "link/escaped.txt"},
			[]string{"out", "out-sibling", filepath.Join("out", "link"), filepath.Join("out", "safe.txt")},
			"breaks containment",
		},
	}

	for i, testCase := range testCases {
		baseDir := MustMkDirTemp("test-internal.util.unzip-")
		defer RemoveDirent(baseDir)

		outDir := filepath.Join(baseDir, "out")
		siblingDir := filepath.Join(baseDir, "out-sibling")

		MustMkDir(outDir)
		MustMkDir(siblingDir)

		err := os.Symlink(siblingDir, filepath.Join(outDir, "link"))
		if err != nil {
			test.Fatalf("Case %d: Failed to create link: '%v'.", i, err)
		}

		err = UnzipFromBytes(makeTestZip(test, testCase.names), outDir)
		if err != nil {
			if testCase.errorSubstring == "" {
				test.Errorf("Case %d: Unexpected error: '%v'.", i, err)
			} else if !strings.Contains(err.Error(), testCase.errorSubstring) {
				test.Errorf("Case %d: Error does not contain '%s': '%v'.", i, testCase.errorSubstring, err)
			}
		} else if testCase.errorSubstring != "" {
			test.Errorf("Case %d: Did not get expected error containing '%s'.", i, testCase.errorSubstring)
		}

		actualDirents, err := GetAllDirents(baseDir, true, false)
		if err != nil {
			test.Fatalf("Case %d: Failed to get dirents: '%v'.", i, err)
		}

		if !reflect.DeepEqual(testCase.expectedDirents, actualDirents) {
			test.Errorf("Case %d: Dirents not as expected. Expected: '%v', Actual: '%v'.", i, testCase.expectedDirents, actualDirents)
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
