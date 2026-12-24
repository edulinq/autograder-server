package util

import (
	"archive/zip"
	"bytes"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"
)

// Test unzipping with a set of zip entries.
// Each case runs in a fresh temp dir that holds:
// the output dir ("out"),
// a sibling dir of the output dir ("out-sibling"),
// and a link inside of the output dir that points to the sibling dir ("out/link").
// The sibling dir exists so that a successful escape will not fail on a missing dir.
// Cases that should succeed check all dirents in the temp dir against the expected dirents,
// so anything written outside of the output dir (or unexpectedly inside of it) will be caught.
// Cases that should fail only check the error.
func TestUnzipFromBytes(test *testing.T) {
	// The dirents that exist before unzipping.
	existingDirents := []string{"out", "out-sibling", filepath.Join("out", "link")}

	// |newDirents| are the dirents expected in addition to the existing ones.
	// Cases that expect an error do not check dirents (nil).
	testCases := []struct {
		names          []string
		newDirents     []string
		errorSubstring string
	}{
		// Base
		{
			[]string{"a.txt", "dir/", "dir/b.txt", "dir/../c.txt"},
			[]string{
				filepath.Join("out", "a.txt"),
				filepath.Join("out", "c.txt"),
				filepath.Join("out", "dir"),
				filepath.Join("out", "dir", "b.txt"),
			},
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

		// Containment via a link.
		{
			[]string{"safe.txt", "link/escaped.txt"},
			nil,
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

			continue
		}

		if testCase.errorSubstring != "" {
			test.Errorf("Case %d: Did not get expected error containing '%s'.", i, testCase.errorSubstring)
			continue
		}

		actualDirents, err := GetAllDirents(baseDir, true, false)
		if err != nil {
			test.Fatalf("Case %d: Failed to get dirents: '%v'.", i, err)
		}

		expectedDirents := append(append([]string{}, existingDirents...), testCase.newDirents...)
		sort.Strings(expectedDirents)

		if !reflect.DeepEqual(expectedDirents, actualDirents) {
			test.Errorf("Case %d: Dirents not as expected. Expected: '%v', Actual: '%v'.", i, expectedDirents, actualDirents)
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
