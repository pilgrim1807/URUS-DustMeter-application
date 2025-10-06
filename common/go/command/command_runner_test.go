package command

import (
	"context"
	"testing"
	"time"

	"github.com/bazelbuild/rules_go/go/tools/bazel"
	"github.com/samber/lo"
	"github.com/stretchr/testify/require"
)

func TestContextCancel(t *testing.T) {
	r := require.New(t)
	ctx, cancel := context.WithCancel(context.Background())
	cmd := runTestHelperAppSignals(ctx, r)

	cancel()

	err := cmd.Wait()
	r.Error(err, context.Canceled)
}

func TestStop(t *testing.T) {
	r := require.New(t)
	cmd := runTestHelperAppSignals(context.Background(), r)
	err := cmd.Stop()
	r.NoError(err)
}

func TestKill(t *testing.T) {
	r := require.New(t)
	cmd := runTestHelperAppSignals(context.Background(), r)
	err := cmd.Kill()
	r.ErrorContains(err, "signal: killed")
}

func runTestHelperAppSignals(ctx context.Context, r *require.Assertions) Command {
	binary := lo.Must(bazel.FindBinary("//common/go/command/testapps/signals", "signals"))
	cmd, err := New(WithStdoutPipe()).
		Run(ctx, binary)
	r.NoError(err)

	buf := make([]byte, 6)
	n, err := cmd.Stdout().Read(buf)
	r.NoError(err)
	r.Equal(n, len(buf))
	r.Equal("READY\n", string(buf))
	time.Sleep(10 * time.Millisecond)
	return cmd
}

func TestStdio(t *testing.T) {
	r := require.New(t)
	binary := lo.Must(bazel.FindBinary("//common/go/command/testapps/stdio", "stdio"))

	cmd, err := New(
		WithStdinPipe(),
		WithStdoutPipe(),
		WithStderrPipe(),
	).Run(context.Background(), binary)
	r.NoError(err)

	bytesWritten, err := cmd.Stdin().Write([]byte("hi"))
	r.NoError(err)
	r.Equal(2, bytesWritten)

	buf := make([]byte, 100)
	bytesRead, err := cmd.Stdout().Read(buf)
	r.NoError(err)
	r.Equal(3, bytesRead)
	r.Equal("hoi", string(buf[:bytesRead]))

	bytesRead, err = cmd.Stderr().Read(buf)
	r.NoError(err)
	r.Equal(4, bytesRead)
	r.Equal("hola", string(buf[:bytesRead]))

	err = cmd.Wait()
	r.NoError(err)
}

func TestRunWithCombinedOutput(t *testing.T) {
	r := require.New(t)
	binary := lo.Must(bazel.FindBinary("//common/go/command/testapps/combined", "combined"))

	output, err := New().RunWithCombinedOutput(context.Background(), binary)
	r.NoError(err)
	r.Equal(
		"this is stdout\n"+
			"and this is stderr\n",
		string(output),
	)
}
