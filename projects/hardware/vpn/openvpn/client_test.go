package openvpn

import (
	"context"
	"fmt"
	"net"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/suite"

	"urus.city/projects/hardware/common/go/command"
	"urus.city/testutils/go/docker"
)

const fakePortEnvVar = "OPENVPN_FAKE_PORT"

func (s *openvpnTestSuite) TestAll() {
	r := s.Require()
	ctx := context.Background()

	// a-ok
	s.runnerM.On("Run", "/usr/sbin/openvpn", []string{
		"--config", "testdata/testconfig.ovpn",
		"--management", "localhost", fmt.Sprintf("%d", s.managerPort),
	}).Return(s.cmdM, nil).Once()
	s.cmdM.On("Stop").Return(nil).Once()

	client := newClientWithRunner(s.runnerM, DefaultOpenVPNBinary, "testdata/testconfig.ovpn", "localhost", s.managerPort)
	conn, err := client.Connect(ctx)
	r.NoError(err)

	defer func() {
		err := conn.Close()
		r.NoError(err)
	}()

	state, err := conn.State(ctx)
	r.NoError(err)
	r.Equal(Connected, state)

	// manager connection failed
	emptyPort := docker.GetRandomPort()
	s.runnerM.On("Run", "/usr/sbin/openvpn", []string{
		"--config", "testdata/testconfig.ovpn",
		"--management", "localhost", fmt.Sprintf("%d", emptyPort),
	}).Return(s.cmdM, nil).Once()
	s.cmdM.On("Kill").Return(nil).Once()

	client = newClientWithRunner(s.runnerM, DefaultOpenVPNBinary, "testdata/testconfig.ovpn", "localhost", emptyPort)
	_, err = client.Connect(ctx)
	r.ErrorContains(err, "connection to openvpn manager failed")
}

type openvpnTestSuite struct {
	suite.Suite

	runnerM        *command.RunnerMock
	cmdM           *command.CommandMock
	wg             sync.WaitGroup
	fakeManagerSrv net.Listener

	managerPort uint16
}

func (s *openvpnTestSuite) SetupTest() {
	var err error

	s.runnerM = command.NewRunnerMock()
	s.cmdM = command.NewCommandMock()

	s.managerPort = docker.GetRandomPort()
	s.fakeManagerSrv, err = net.Listen("tcp", fmt.Sprintf("localhost:%d", s.managerPort))
	s.Require().NoError(err)

	s.wg.Add(1)
	go func() {
		defer s.wg.Done()

		conn, err := s.fakeManagerSrv.Accept()
		s.Require().NoError(err)

		infoMessage := ">INFO:OpenVPN Management Interface Version 1 -- type 'help' for more info\r\n\r\n"
		n, err := conn.Write([]byte(infoMessage))
		s.Require().NoError(err)
		if n != len(infoMessage) {
			s.FailNow("not all info message was sent to client")
		}

		err = conn.SetReadDeadline(time.Now().Add(1 * time.Second))
		s.Require().NoError(err)

		// Read the state request.
		buf := make([]byte, 10)
		n, err = conn.Read(buf)
		s.Require().NoError(err)

		if string(buf[:n]) != "state\n" {
			s.FailNow(fmt.Sprintf("wrong request from client: got `%s` instead of `state\\n`", string(buf[:n])))
		}

		stateMessage := "1678868930,CONNECTED,SUCCESS,192.168.255.6,127.0.0.1,1194,,\r\nEND\r\n"
		n, err = conn.Write([]byte(stateMessage))
		s.Require().NoError(err)
		if n != len(stateMessage) {
			s.FailNow("not all state message was sent to client")
		}
	}()
}

func (s *openvpnTestSuite) TearDownTest() {
	s.fakeManagerSrv.Close()
	s.wg.Wait()

	s.runnerM.AssertExpectations(s.T())
	s.cmdM.AssertExpectations(s.T())
}

func TestOpenvpnTestSuite(t *testing.T) {
	suite.Run(t, &openvpnTestSuite{})
}
