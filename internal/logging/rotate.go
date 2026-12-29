package logging

import (
	"errors"
	"io/fs"
	"os"
)

const maxLogSize = 5 << 20

// rotateIfLarge renames the log at path to path+".1" when it is larger than
// limit. It returns the size of the file before rotation and whether a
// rotation happened.
func rotateIfLarge(path string, limit int64) (int64, bool, error) {
	info, err := os.Stat(path)
	if errors.Is(err, fs.ErrNotExist) {
		return 0, false, nil
	}
	if err != nil {
		return 0, false, err
	}
	if info.Size() <= limit {
		return info.Size(), false, nil
	}
	if err := os.Rename(path, path+".1"); err != nil {
		return info.Size(), false, err
	}
	return info.Size(), true, nil
}
