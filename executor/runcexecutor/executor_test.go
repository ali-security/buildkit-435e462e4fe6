//go:build linux
// +build linux

package runcexecutor

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/moby/buildkit/executor"
	"github.com/stretchr/testify/require"
)

func TestRuncRunInvalidContainerID(t *testing.T) {
	t.Parallel()

	base := t.TempDir()
	root := filepath.Join(base, "root")
	require.NoError(t, os.MkdirAll(root, 0o711))

	w := &runcExecutor{
		root:    root,
		running: make(map[string]chan error),
	}

	_, err := w.Run(context.TODO(), "../escape", executor.Mount{}, nil, executor.ProcessInfo{}, nil)
	require.Error(t, err)
	require.Contains(t, err.Error(), "invalid container id")

	_, err = os.Stat(filepath.Join(base, "escape"))
	require.True(t, os.IsNotExist(err), "bundle must not be created outside of the executor root")
	require.Empty(t, w.running)
}
