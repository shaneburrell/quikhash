package manifest

import (
	"os"
	"path/filepath"
)

func writeTempAndRename(dest, pattern string, write func(*os.File) error) error {
	f, err := os.CreateTemp(filepath.Dir(dest), pattern)
	if err != nil {
		return err
	}
	tmp := f.Name()
	ok := false
	defer func() {
		if !ok {
			_ = f.Close()
			_ = os.Remove(tmp)
		}
	}()
	if err := write(f); err != nil {
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	ok = true
	return os.Rename(tmp, dest)
}

func createTempInDestDir(dest, pattern string) (*os.File, error) {
	return os.CreateTemp(filepath.Dir(dest), pattern)
}
