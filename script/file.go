package script

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
)

// PutDefinitionFile puts a definition into a script file, as PutDefinition
// puts it into its contents, and writes it back; a file that is not there yet
// is written with the definition alone. It reports whether the definition took
// the place of the one defined under replace.
//
// The file is never left half written: the contents go to a file next to it,
// which then takes its place, keeping the permissions the file had.
func PutDefinitionFile(path, replace, key, definition string) (replaced bool, err error) {
	existing, err := os.ReadFile(path)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return false, err
	}

	merged, replaced, err := PutDefinition(string(existing), replace, key, definition)
	if err != nil {
		return false, err
	}

	return replaced, WriteFile(path, []byte(merged))
}

// WriteFile writes a file so that it is never left half written: the
// contents go to a file next to it, which then takes its place. The file
// keeps the permissions it had; a new one gets the usual ones rather than
// the private ones a temporary file is created with.
func WriteFile(path string, contents []byte) error {
	temporary, err := os.CreateTemp(filepath.Dir(path), "."+filepath.Base(path)+".*")
	if err != nil {
		return err
	}

	// Removing it after a successful rename fails harmlessly.
	defer os.Remove(temporary.Name())

	mode := fs.FileMode(0o644)
	if info, err := os.Stat(path); err == nil {
		mode = info.Mode().Perm()
	}

	if err := temporary.Chmod(mode); err != nil {
		temporary.Close()

		return err
	}

	if _, err := temporary.Write(contents); err != nil {
		temporary.Close()

		return err
	}

	if err := temporary.Close(); err != nil {
		return err
	}

	return os.Rename(temporary.Name(), path)
}
