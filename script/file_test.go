package script

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

// A definition is written into a file that is not there yet, takes the place
// of the one it replaces in one that is, keeping the rest and its line
// breaks, and a file that could not be read as it is is left alone.
func TestPutDefinitionFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "test.txt")

	if replaced, err := PutDefinitionFile(path, "a", "a", "a = { x = 1 }"); err != nil || replaced {
		t.Fatalf("a new file: replaced %v, %v", replaced, err)
	}

	if err := os.WriteFile(path, []byte("# kept\r\na = { x = 1 }\r\nb = { x = 2 }\r\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	if replaced, err := PutDefinitionFile(path, "a", "c", "c = {\n\tx = 3\n}"); err != nil || !replaced {
		t.Fatalf("replacing: replaced %v, %v", replaced, err)
	}

	written, _ := os.ReadFile(path)
	if want := "# kept\r\nc = {\r\n\tx = 3\r\n}\r\nb = { x = 2 }\r\n"; string(written) != want {
		t.Errorf("written %q, want %q", written, want)
	}

	broken := "a = { x = 1\n"
	if err := os.WriteFile(path, []byte(broken), 0o644); err != nil {
		t.Fatal(err)
	}

	if _, err := PutDefinitionFile(path, "a", "a", "a = { x = 2 }"); !errors.Is(err, ErrUnreadable) {
		t.Errorf("an unreadable file: %v, want ErrUnreadable", err)
	}

	if written, _ := os.ReadFile(path); string(written) != broken {
		t.Errorf("an unreadable file was changed to %q", written)
	}

	entries, _ := os.ReadDir(filepath.Dir(path))
	if len(entries) != 1 {
		t.Errorf("%d files are left beside it, want none", len(entries)-1)
	}
}
