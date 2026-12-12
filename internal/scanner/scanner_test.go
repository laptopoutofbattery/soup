package scanner

import(
	"testing"
	"os"
	"path/filepath"
	// "strings"
	// "slices"
	"github.com/laptopoutofbattery/soup/internal/audio"
)


// touch creates a file of the given size, making parent dirs as needed
func touch(t *testing.T, path string, size int64) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, make([]byte, size), 0o666); err != nil {
		t.Fatal(err)
	}
}


// test basic functionality
/* func TestScan(t *testing.T) {
	// test cases
	dir := t.TempDir()
	var testFiles = []audio.File{
		{Path: filepath.Join(dir, "a.mp3"), Size: 30},
		{Path: filepath.Join(dir, "a.wav"), Size: 30},
		{Path: filepath.Join(dir, "a.flac"), Size: 30},
		{Path: filepath.Join(dir, "a.m4a"), Size: 30},
		{Path: filepath.Join(dir, "a.ogg"), Size: 30},
		{Path: filepath.Join(dir, "a.aac"), Size: 30},
		{Path: filepath.Join(dir, "a.aiff"), Size: 30},
		{Path: filepath.Join(dir, "dir/a.aiff"), Size: 30},
		{Path: filepath.Join(dir, "dir/a.aac"), Size: 30},
		{Path: filepath.Join(dir, "dir/a.txt"), Size: 30},
		{Path: filepath.Join(dir, "a.jpg"), Size: 30},
		{Path: filepath.Join(dir, "a.txt"), Size: 30},
		{Path: filepath.Join(dir, "a.pdf"), Size: 30},
	}
	for _, f := range testFiles {
		touch(t, f.Path, f.Size)
	}

	var want = []audio.File{
		{Path: filepath.Join(dir, "a.mp3"), Size: 30},
		{Path: filepath.Join(dir, "a.wav"), Size: 30},
		{Path: filepath.Join(dir, "a.flac"), Size: 30},
		{Path: filepath.Join(dir, "a.m4a"), Size: 30},
		{Path: filepath.Join(dir, "a.ogg"), Size: 30},
		{Path: filepath.Join(dir, "a.aac"), Size: 30},
		{Path: filepath.Join(dir, "a.aiff"), Size: 30},
		{Path: filepath.Join(dir, "dir/a.aiff"), Size: 30},
		{Path: filepath.Join(dir, "dir/a.aac"), Size: 30},
	}

	// testing
	res, err := Scan(dir)
	if err != nil {
		t.Errorf("error: %v", err)
	}
	out := res.Files

	byPath := func(a, b audio.File) int { return strings.Compare(a.Path, b.Path) }
	slices.SortFunc(want, byPath)
	slices.SortFunc(out, byPath)

	if !slices.Equal(out, want) {
		t.Errorf("got  %+v\nwant %+v", out, want)
	}
} */


// test scanning empty dir
func TestScanEmptyDir(t *testing.T) {
	// test cases
	dir := t.TempDir()
	var want = []audio.File{}

	// testing
	res, err := Scan(dir)
	out := res.Files
	if err != nil {
		t.Errorf("error: %v", err)
	}
	if len(out) != 0 {
		t.Errorf("got  %+v\nwant %+v", out, want)
	}
}

// test non existant path
func TestScanNonExistantPath(t *testing.T) {
	// testing
	dir := t.TempDir()
	_, err := Scan(filepath.Join(dir, "dir"))
	if err == nil{
		t.Errorf("got %v, expected error", err)
	}
}


// test path is file
func TestScanPathIsFile(t *testing.T) {
	// test cases
	dir := filepath.Join(t.TempDir(), "a.jpg")
	touch(t, dir, 1)

	// testing
	_, err := Scan(dir)
	if err == nil{
		t.Errorf("got %v, expected error", err)
	}
}


// test path named like audio file
func TestScanPathNamedLikeAudio(t *testing.T) {
	// test cases
	dir := filepath.Join(t.TempDir(), "a.mp3")
	touch(t, dir, 1)

	// testing
	_, err := Scan(dir)
	if err == nil{
		t.Errorf("got %v, expected error", err)
	}
}