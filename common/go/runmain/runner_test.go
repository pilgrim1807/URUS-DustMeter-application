package runmain

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/suite"
)

func (s *runnerTestSuite) TestStop() {
	r := NewTaskRunner(context.Background(), 10*time.Millisecond)
	stop := false

	r.Go("test-stop", func() error {
		<-r.Context().Done()
		stop = true
		return nil
	})

	r.Stop()
	err := r.Wait()
	s.Require().NoError(err)
	s.Require().True(stop)
}

func (s *runnerTestSuite) TestOnContextDone() {
	r := NewTaskRunner(context.Background(), 10*time.Millisecond)

	done := make(chan struct{})

	r.OnContextDone(func(ctx context.Context) {
		done <- struct{}{}
	})

	r.Go("test-on-context-done", func() error {
		return nil
	})

	err := r.Wait()
	s.Require().NoError(err)

	select {
	case <-done:
	case <-time.After(time.Second):
		s.Fail("time out ont waitring for done callback")
	}
}

func (s *runnerTestSuite) TestWait() {
	r := NewTaskRunner(context.Background(), 10*time.Millisecond)
	r.Go("test-wait", func() error {
		return nil
	})
	err := r.Wait()
	s.Require().NoError(err)
}

func (s *runnerTestSuite) TestWaitError() {
	r := NewTaskRunner(context.Background(), 10*time.Millisecond)
	r.Go("test-wait-error", func() error {
		return errors.New("something went wrong")
	})
	err := r.Wait()
	s.Require().Errorf(err, "something went wrong")
}

func (s *runnerTestSuite) TestWaitTimeout() {
	r := NewTaskRunner(context.Background(), 5*time.Millisecond)
	r.Go("test-wait-timeout", func() error {
		time.Sleep(10 * time.Millisecond)
		return nil
	})

	r.Stop()
	err := r.Wait()
	s.Require().Errorf(err, "wait timeout")
}

type runnerTestSuite struct {
	suite.Suite
}

func TestRunnerSuite(t *testing.T) {
	suite.Run(t, &runnerTestSuite{})
}
