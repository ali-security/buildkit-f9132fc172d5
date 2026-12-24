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

func TestRunInvalidContainerID(t *testing.T) {
	t.Parallel()

	base := t.TempDir()
	root := filepath.Join(base, "root")
	require.NoError(t, os.Mkdir(root, 0o700))

	w := &runcExecutor{
		root:    root,
		running: make(map[string]chan error),
	}

	for _, id := range []string{"../escape", "../../escape", "/escape", "a/b"} {
		_, err := w.Run(context.TODO(), id, executor.Mount{}, nil, executor.ProcessInfo{}, nil)
		require.Error(t, err)
		require.ErrorContains(t, err, "invalid container id")
	}

	_, err := os.Stat(filepath.Join(base, "escape"))
	require.ErrorIs(t, err, os.ErrNotExist)

	w.mu.Lock()
	require.Empty(t, w.running)
	w.mu.Unlock()
}
