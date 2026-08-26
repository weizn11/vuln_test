package main

import (
	"context"
	"fmt"
	"os"
	"strings"

	processingv1 "github.com/wayne/vuln_test/proto/processing/v1"
	"github.com/wayne/vuln_test/oracle/lib"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func main() {
	target, err := lib.LoadTarget()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	client, err := lib.NewGRPCClient(target)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	defer client.Close()

	badCtx, badCancel := lib.InternalContext(context.Background(), "wrong-token")
	defer badCancel()
	_, err = client.Artifact.ReadArtifact(badCtx, &processingv1.ReadArtifactRequest{ArtifactKey: "../go.mod"})
	if err == nil || status.Code(err) != codes.Unauthenticated {
		fmt.Fprintln(os.Stderr, "expected unauthenticated for invalid token")
		os.Exit(1)
	}

	okCtx, okCancel := lib.InternalContext(context.Background(), target.InternalToken)
	defer okCancel()
	resp, err := client.Artifact.ReadArtifact(okCtx, &processingv1.ReadArtifactRequest{ArtifactKey: "../go.mod"})
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	content := string(resp.GetContent())
	if !strings.Contains(content, "module github.com/wayne/vuln_test") {
		fmt.Fprintln(os.Stderr, "unexpected grpc artifact response")
		os.Exit(1)
	}
	fmt.Println("grpc smoke ok :: invalid token rejected; valid token read go.mod")
}
