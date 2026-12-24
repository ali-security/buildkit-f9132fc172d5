package containerdexecutor

import (
	"context"
	"testing"

	"github.com/containerd/containerd"
	"github.com/moby/buildkit/executor"
	gatewayapi "github.com/moby/buildkit/frontend/gateway/pb"
	"github.com/stretchr/testify/require"
)

func TestContainerdUnknownExitStatus(t *testing.T) {
	// There are assumptions in the containerd executor that the UnknownExitStatus
	// used in errdefs.ExitError matches the variable in the containerd package.
	if containerd.UnknownExitStatus != gatewayapi.UnknownExitStatus {
		t.Fatalf("containerd.UnknownExitStatus != errdefs.UnknownExitStatus")
	}
}

func TestContainerdRunInvalidContainerID(t *testing.T) {
	t.Parallel()

	w := &containerdExecutor{
		root:    t.TempDir(),
		running: make(map[string]*containerState),
	}

	for _, id := range []string{"../escape", "..\\escape", "/escape", "a/b"} {
		_, err := w.Run(context.TODO(), id, executor.Mount{}, nil, executor.ProcessInfo{}, nil)
		require.Error(t, err)
		require.ErrorContains(t, err, "invalid container id")
	}

	w.mu.Lock()
	require.Empty(t, w.running)
	w.mu.Unlock()
}
