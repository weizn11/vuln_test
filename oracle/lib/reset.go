package lib

import (
	"context"
	"fmt"
	"os/exec"
)

func ResetEnv(ctx context.Context, target TargetConfig) error {
	cmd := exec.CommandContext(ctx, "make",
		fmt.Sprintf("HTTP_PORT=%d", target.HTTPPort),
		fmt.Sprintf("GRPC_PORT=%d", target.GRPCPort),
		"reset",
	)
	cmd.Dir = RepoRoot()
	return cmd.Run()
}
