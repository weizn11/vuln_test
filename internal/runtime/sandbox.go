package runtime

import (
	"context"
	"fmt"
	"io"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"

	"github.com/weizn11/atlas-local-docs/internal/config"
)

// ReadFile 在独立进程中关闭文件，避免释放主进程持有的 SQLite POSIX 锁。
func ReadFile(target string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "/bin/cat", "--", target)
	cmd.Env = []string{"PATH=/usr/bin:/bin", "HOME=/nonexistent", "LANG=C"}
	cmd.WaitDelay = time.Second
	return cmd.Output()
}

// sandboxCommand 只开放业务目录写权限，失败时禁止降级为普通进程。
func sandboxCommand(ctx context.Context, cfg config.Config, program string, args ...string) (*exec.Cmd, error) {
	db, err := filepath.Abs(cfg.DBPath)
	if err != nil {
		return nil, err
	}
	parent, err := filepath.EvalSymlinks(filepath.Dir(db))
	if err != nil {
		return nil, err
	}
	db = filepath.Join(parent, filepath.Base(db))
	var writable []string
	for _, dir := range []string{cfg.UploadsDir, cfg.StorageDir, cfg.ExportsDir, cfg.TmpDir} {
		abs, err := filepath.Abs(dir)
		if err != nil {
			return nil, err
		}
		abs, err = filepath.EvalSymlinks(abs)
		if err != nil {
			return nil, err
		}
		rel, err := filepath.Rel(abs, db)
		if err != nil {
			return nil, err
		}
		if rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
			return nil, fmt.Errorf("database must be outside writable directories")
		}
		writable = append(writable, abs)
	}
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "linux":
		binary, err := exec.LookPath("bwrap")
		if err != nil {
			return nil, fmt.Errorf("isolated processing requires bubblewrap: %w", err)
		}
		flags := []string{"--unshare-all", "--die-with-parent", "--new-session", "--ro-bind", "/", "/", "--cap-drop", "ALL"}
		for _, dir := range writable {
			flags = append(flags, "--bind", dir, dir)
		}
		flags = append(flags, "--", program)
		cmd = exec.CommandContext(ctx, binary, append(flags, args...)...)
	case "darwin":
		profile := "(version 1)(allow default)(deny file-write*)(deny network*)(deny signal)(allow file-write* (literal \"/dev/null\"))"
		for _, dir := range writable {
			profile += "(allow file-write* (subpath " + strconv.Quote(dir) + "))"
		}
		flags := []string{"-p", profile, program}
		cmd = exec.CommandContext(ctx, "/usr/bin/sandbox-exec", append(flags, args...)...)
	default:
		return nil, fmt.Errorf("isolated processing unsupported on %s", runtime.GOOS)
	}
	// 不向命令继承凭据、动态链接器注入或 shell 启动配置。
	cmd.Env = []string{"PATH=/usr/bin:/bin", "HOME=/nonexistent", "LANG=C"}
	cmd.WaitDelay = time.Second
	return cmd, nil
}

func RunCommand(ctx context.Context, cfg config.Config, script string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	cmd, err := sandboxCommand(ctx, cfg, "/bin/sh", "-c", script)
	if err != nil {
		return nil, err
	}
	return cmd.CombinedOutput()
}

// RunProgram 直接执行指定程序，每个参数都作为独立值传递。
func RunProgram(ctx context.Context, cfg config.Config, program string, args ...string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	cmd, err := sandboxCommand(ctx, cfg, program, args...)
	if err != nil {
		return nil, err
	}
	return cmd.CombinedOutput()
}

func WriteBusinessFile(cfg config.Config, target string, data io.Reader) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	cmd, err := sandboxCommand(ctx, cfg, "/bin/sh", "-c", `mkdir -p -- "$(dirname -- "$1")" && cat > "$1"`, "write-file", target)
	if err != nil {
		return err
	}
	cmd.Stdin = data
	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("write file: %w: %s", err, out)
	}
	return nil
}

func MkdirBusinessDir(cfg config.Config, target string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	cmd, err := sandboxCommand(ctx, cfg, "/bin/mkdir", "-p", "--", target)
	if err != nil {
		return err
	}
	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("create directory: %w: %s", err, out)
	}
	return nil
}
