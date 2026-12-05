//go:build linux || darwin

package runtime

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/sys/unix"
)

// OpenRegularWithin opens a regular file below root without following links in
// any component of relative.
func OpenRegularWithin(root, relative string) (*os.File, error) {
	clean, err := cleanRelativeFilePath(relative)
	if err != nil {
		return nil, err
	}

	dirFD, err := unix.Open(root, unix.O_RDONLY|unix.O_DIRECTORY|unix.O_NOFOLLOW|unix.O_CLOEXEC, 0)
	if err != nil {
		return nil, fmt.Errorf("open root directory: %w", err)
	}
	defer func() {
		if dirFD >= 0 {
			_ = unix.Close(dirFD)
		}
	}()

	parts := strings.Split(clean, string(filepath.Separator))
	for _, part := range parts[:len(parts)-1] {
		nextFD, openErr := unix.Openat(dirFD, part, unix.O_RDONLY|unix.O_DIRECTORY|unix.O_NOFOLLOW|unix.O_CLOEXEC, 0)
		if openErr != nil {
			return nil, fmt.Errorf("open directory component %q: %w", part, openErr)
		}
		_ = unix.Close(dirFD)
		dirFD = nextFD
	}

	name := parts[len(parts)-1]
	fileFD, err := unix.Openat(dirFD, name, unix.O_RDONLY|unix.O_NOFOLLOW|unix.O_CLOEXEC|unix.O_NONBLOCK, 0)
	if err != nil {
		return nil, fmt.Errorf("open regular file %q: %w", name, err)
	}
	_ = unix.Close(dirFD)
	dirFD = -1

	var info unix.Stat_t
	if err := unix.Fstat(fileFD, &info); err != nil {
		_ = unix.Close(fileFD)
		return nil, fmt.Errorf("stat regular file %q: %w", name, err)
	}
	if info.Mode&unix.S_IFMT != unix.S_IFREG {
		_ = unix.Close(fileFD)
		return nil, fmt.Errorf("path %q is not a regular file", relative)
	}
	file := os.NewFile(uintptr(fileFD), filepath.Join(root, clean))
	if file == nil {
		_ = unix.Close(fileFD)
		return nil, fmt.Errorf("open regular file %q: invalid file descriptor", relative)
	}
	return file, nil
}

func cleanRelativeFilePath(relative string) (string, error) {
	if relative == "" || filepath.IsAbs(relative) {
		return "", fmt.Errorf("file path must be relative")
	}
	clean := filepath.Clean(filepath.FromSlash(relative))
	if clean == "." || clean == ".." || filepath.IsAbs(clean) || strings.HasPrefix(clean, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("file path must name a file below the root")
	}
	return clean, nil
}
