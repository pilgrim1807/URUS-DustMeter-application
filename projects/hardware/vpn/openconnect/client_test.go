package openconnect

import (
	"context"
	"io"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/suite"

	"urus.city/projects/hardware/common/go/command"
)

func (s *openconnectTestSuite) TestAll() {
	r := s.Require()

	cfg := NewConfig()
	cfg.User = "testuser"
	cfg.Password = "secret"
	cfg.Server = "10.1.0.10:443"

	s.runnerM.On("Run", "/usr/sbin/openconnect", []string{
		"--non-inter",
		"--passwd-on-stdin",
		"--protocol", "anyconnect",
		"--user", "testuser",
		"10.1.0.10:443",
	}).Return(s.cmdM, nil).Once()

	s.cmdM.On("Stdin").Return(s.stdinW).Once()
	s.cmdM.On("Stdout").Return(s.stdoutR).Once()
	s.cmdM.On("Stderr").Return(s.stderrR).Once()
	s.cmdM.On("Stop").Return(nil).Once()

	client, err := newWithRunner(cfg, s.runnerM)
	r.NoError(err)

	var wg sync.WaitGroup
	wg.Add(1)

	go func() {
		defer wg.Done()

		buf := make([]byte, 7)
		_, err := s.stdinR.Read(buf)
		r.NoError(err)
		r.Equal("secret\n", string(buf))
	}()

	conn, err := client.Connect(s.ctx)
	r.NoError(err)
	defer func() {
		err := conn.Close()
		r.NoError(err)
	}()

	wg.Wait()

	stateMsgs := []struct {
		msg      string
		writer   io.Writer
		expState string
	}{
		{
			msg:      "Attempting to connect to server 10.1.0.10:4443\n",
			writer:   s.stdoutW,
			expState: Connecting,
		},
		{
			msg:      "Connected to 10.1.0.10:4443\n",
			writer:   s.stdoutW,
			expState: Connected,
		},
		{
			msg:      "Configured as 192.168.1.12, with SSL connected and DTLS connected\n",
			writer:   s.stdoutW,
			expState: Configured,
		},
		{
			msg:      "Failed to connect to 10.1.0.10:4443: Connection refused\n",
			writer:   s.stderrW,
			expState: ConnectFailed,
		},
		{
			msg:      "Failed to reconnect to host 10.1.0.10:4443\n",
			writer:   s.stderrW,
			expState: ReconnnectFailed,
		},
		{
			msg:      "Failed to complete authentication\n",
			writer:   s.stderrW,
			expState: AuthFailed,
		},
	}

	for _, msg := range stateMsgs {
		_, err := msg.writer.Write([]byte(msg.msg))
		r.NoError(err)
		time.Sleep(10 * time.Millisecond)
		state, err := conn.State(s.ctx)
		r.NoError(err)
		r.Equal(state, msg.expState)
	}

	s.stderrW.Close()
	s.stdoutW.Close()
}

type openconnectTestSuite struct {
	suite.Suite

	ctx context.Context

	stdinR  *io.PipeReader
	stdoutR *io.PipeReader
	stderrR *io.PipeReader

	stdinW  *io.PipeWriter
	stdoutW *io.PipeWriter
	stderrW *io.PipeWriter

	runnerM *command.RunnerMock
	cmdM    *command.CommandMock
}

func (s *openconnectTestSuite) SetupTest() {
	s.ctx = context.Background()

	s.stdinR, s.stdinW = io.Pipe()
	s.stdoutR, s.stdoutW = io.Pipe()
	s.stderrR, s.stderrW = io.Pipe()

	s.runnerM = command.NewRunnerMock()
	s.cmdM = command.NewCommandMock()
}

func (s *openconnectTestSuite) TearDownTest() {
	s.runnerM.AssertExpectations(s.T())
	defer s.cmdM.AssertExpectations(s.T())
}

func TestOpenconnectTestSuite(t *testing.T) {
	suite.Run(t, &openconnectTestSuite{})
}
