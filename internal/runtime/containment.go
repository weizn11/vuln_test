package runtime

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// PathWithin 报告 target 是否为 root 本身或位于 root 内。
// 已存在的路径组件会解析符号链接，尚不存在的末段也可以检查。
func PathWithin(root, target string) (bool, error) {
	resolvedRoot, err := resolveLocalPath(root, 0)
	if err != nil {
		return false, err
	}
	resolvedTarget, err := resolveLocalPath(target, 0)
	if err != nil {
		return false, err
	}
	rel, err := filepath.Rel(resolvedRoot, resolvedTarget)
	if err != nil {
		return false, err
	}
	if rel == "." {
		return true, nil
	}
	return rel != ".." && !filepath.IsAbs(rel) && !strings.HasPrefix(rel, ".."+string(filepath.Separator)), nil
}

func resolveLocalPath(path string, depth int) (string, error) {
	if depth > 255 {
		return "", fmt.Errorf("resolve %q: too many symbolic links", path)
	}
	abs, err := filepath.Abs(path)
	if err != nil {
		return "", err
	}
	abs = filepath.Clean(abs)
	resolved, err := filepath.EvalSymlinks(abs)
	if err == nil {
		return resolved, nil
	}
	if !errors.Is(err, os.ErrNotExist) {
		return "", err
	}

	current := abs
	var missing []string
	for {
		info, lstatErr := os.Lstat(current)
		if lstatErr == nil {
			if info.Mode()&os.ModeSymlink != 0 {
				link, readErr := os.Readlink(current)
				if readErr != nil {
					return "", readErr
				}
				if !filepath.IsAbs(link) {
					link = filepath.Join(filepath.Dir(current), link)
				}
				return resolveLocalPath(joinMissing(link, missing), depth+1)
			}
			resolved, evalErr := filepath.EvalSymlinks(current)
			if evalErr != nil {
				return "", evalErr
			}
			return joinMissing(resolved, missing), nil
		}
		if !errors.Is(lstatErr, os.ErrNotExist) {
			return "", lstatErr
		}
		parent := filepath.Dir(current)
		if parent == current {
			return "", lstatErr
		}
		missing = append(missing, filepath.Base(current))
		current = parent
	}
}

func joinMissing(base string, missing []string) string {
	parts := make([]string, 0, len(missing)+1)
	parts = append(parts, base)
	for i := len(missing) - 1; i >= 0; i-- {
		parts = append(parts, missing[i])
	}
	return filepath.Join(parts...)
}
