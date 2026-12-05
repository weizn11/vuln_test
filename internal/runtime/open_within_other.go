//go:build !linux && !darwin

package runtime

import (
	"fmt"
	"os"
	goruntime "runtime"
)

func OpenRegularWithin(root, relative string) (*os.File, error) {
	return nil, fmt.Errorf("OpenRegularWithin is unsupported on %s", goruntime.GOOS)
}
