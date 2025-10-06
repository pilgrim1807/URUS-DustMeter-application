package runmain

import (
	"context"
	"errors"
	"net/http"
	"os"
	"syscall"
	"testing"
	"time"

	"github.com/sirupsen/logrus"
	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"
)

type runmainTestConfig struct {
	DebugOptions
}

func (c *runmainTestConfig) Validate() error {
	return c.DebugOptions.Validate()
}

func (s *runmainTestSuite) TestInvalidDebugSrvParamsShouldPanic() {
	var cfg runmainTestConfig

	os.Setenv("TEST_INIT_DEBUGSRV_HTTPADDR", ":-1")

	app := NewAppBuilder(s.application, s.version).
		WithEnvConfig(s.envConfigPrefix, &cfg).
		WithDebugServer()

	s.PanicsWithError("error executing goroutine `debug-server`: error running debug server: listen tcp: address -1: invalid port", func() {
		app.Run(func(app Context) error {
			time.Sleep(1 * time.Second)
			return nil
		})
	})
}

func (s *runmainTestSuite) TestShouldPanicOnError() {
	var cfg runmainTestConfig

	app := NewAppBuilder(s.application, s.version).
		WithEnvConfig(s.envConfigPrefix, &cfg)

	s.Panics(func() {
		app.Run(func(app Context) error {
			return errors.New("something bad happened")
		})
	})
}

func (s *runmainTestSuite) TestShouldntPanicOnSuccesfulCompletition() {
	var cfg runmainTestConfig

	app := NewAppBuilder(s.application, s.version).
		WithEnvConfig(s.envConfigPrefix, &cfg).
		WithDebugServer().
		WithExitTimeout(5 * time.Second)

	s.Require().NotPanics(func() {
		app.Run(func(app Context) error {
			// pretend we are doing something
			time.Sleep(2 * time.Millisecond)
			return nil
		})
	})
}

func (s *runmainTestSuite) TestTerminationSignalHandler() {
	done := false

	var cfg runmainTestConfig

	NewAppBuilder(s.application, s.version).
		WithEnvConfig(s.envConfigPrefix, &cfg).
		WithDebugServer().
		Run(func(app Context) error {
			// Run web server on any random port with graceful shutdown.
			// Not needed for actual testing, but gonna leave it here as example.
			srv := &http.Server{
				Addr: ":0",
			}

			go func() {
				if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
					s.Require().NoError(err)
				}
			}()

			go func() {
				// Give a few moments to web server to settle in and send SIGTERM
				time.Sleep(5 * time.Millisecond)
				syscall.Kill(syscall.Getpid(), syscall.SIGTERM)
			}()

			<-app.Context().Done()

			srv.Shutdown(context.Background())

			done = true
			return nil
		})

	s.True(done)
}

func (s *runmainTestSuite) TestShouldWorkWithoutEnvConfig() {
	app := NewAppBuilder(s.application, s.version)

	s.Require().NotPanics(func() {
		app.Run(func(app Context) error {
			time.Sleep(1 * time.Second)
			return nil
		})
	})
}

func (s *runmainTestSuite) TestLogLevelSetup() {
	type testCase struct {
		name        string
		app         AppBuilder
		expLogLevel string
		expPanic    bool
	}

	tcs := []testCase{
		{
			name:        "set debug log level",
			app:         NewAppBuilder(s.application, s.version).SetLogLevel("debug"),
			expLogLevel: "debug",
		},
		{
			name:        "use default log level",
			app:         NewAppBuilder(s.application, s.version),
			expLogLevel: "error",
		},
		{
			name:        "set unexpected log level",
			app:         NewAppBuilder(s.application, s.version).SetLogLevel("blah"),
			expLogLevel: "blah",
			expPanic:    true,
		},
	}

	for _, tc := range tcs {
		s.T().Run(tc.name, func(t *testing.T) {
			r := require.New(t)

			appBuilder := tc.app.(*appBuilder)
			r.Equal(tc.expLogLevel, appBuilder.getLogLevel())

			runFn := func(app Context) error {
				time.Sleep(1 * time.Second)
				return nil
			}

			if tc.expPanic {
				r.Panics(func() {
					tc.app.Run(runFn)
				}, "")
			} else {
				r.NotPanics(func() {
					tc.app.Run(runFn)
				})
			}
		})
	}
}

func (s *runmainTestSuite) TestSetupLogger() {
	var cfg runmainTestConfig

	logrus.SetLevel(logrus.WarnLevel)

	NewAppBuilder(s.application, s.version).
		WithEnvConfig(s.envConfigPrefix, &cfg).
		Run(func(app Context) error {
			return nil
		})

	s.Equal(logrus.GetLevel(), logrus.DebugLevel)
}

type runmainTestSuite struct {
	suite.Suite

	envConfigPrefix string
	envLogLevel     string
	envDebugSrv     string
	application     string
	version         string
}

func (s *runmainTestSuite) SetupTest() {
	s.envConfigPrefix = "TEST_INIT"
	s.envLogLevel = s.envConfigPrefix + "_LOG_LEVEL"
	s.envDebugSrv = s.envConfigPrefix + "_DEBUGSRV_HTTPADDR"
	s.application = "test_init"
	s.version = "runmain test suite (no version)"

	os.Setenv(s.envLogLevel, "debug")
	os.Setenv(s.envDebugSrv, ":0")
}

func (s *runmainTestSuite) TearDownTest() {
	os.Unsetenv(s.envLogLevel)
}

func TestRunMainTestSuite(t *testing.T) {
	suite.Run(t, &runmainTestSuite{})
}
