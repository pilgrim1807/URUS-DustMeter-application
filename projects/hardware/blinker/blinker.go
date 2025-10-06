package blinker

import (
	"context"
	"sync"

	"github.com/pkg/errors"
	log "github.com/sirupsen/logrus"

	a "urus.city/projects/hardware/blinker/actions"
)

// Status is something describing the current status. It's used as a key of the
// status-to-blinking-strategy map, so it needs to be `comparable`. It also
// needs to implement Equal() method, so the action selector can tell if it's
// the same as the previously polled or a new status.
type Status[T any] interface {
	comparable
	Equal(T) bool
}

// Blinker is a thing that controls a LED. It switches blinking strategies
// according to status changes.
//
//   - It must be run in one goroutine via the blocking call to Run().
//   - You tell it about status changes by calling HandleNewStatus() from
//     other goroutines.
type Blinker[S Status[S]] struct {
	cases   map[S]a.Action
	actRecv a.ActionReceiver

	lock          *sync.Mutex // protects prevStatus, cancelCurTask
	prevStatus    *S
	cancelCurTask context.CancelFunc

	taskCh chan task

	log *log.Entry
}

type task struct {
	ctx context.Context
	act a.Action
}

// New creates a new Blinker from an action receiver and a mapping between
// statuses and desired blinking strategies.
func New[S Status[S]](actRecv a.ActionReceiver, cases map[S]a.Action) *Blinker[S] {
	return &Blinker[S]{
		cases:   cases,
		actRecv: actRecv,
		lock:    &sync.Mutex{},
		taskCh:  make(chan task),
		log: log.WithFields(log.Fields{
			"sys": "blinker",
		}),
	}
}

// HandleNewStatus informs the blinker abouts a status change.
// It checks if the new status is actully different from the previously known
// one and, if it is, switches the current blinking stragegy to an appropriate
// one.
//
// NB: must be called with a context which gets cancelled after the worker
// goroutine dies (and is not going to be restarted)! Otherwise there will be a
// deadlock.
func (bl *Blinker[S]) HandleNewStatus(ctx context.Context, newStatus S) error {
	bl.lock.Lock()
	defer bl.lock.Unlock()

	// detect whether it's a new status or the same as before
	statusChanged := bl.prevStatus == nil || !(*bl.prevStatus).Equal(newStatus)
	if !statusChanged {
		// if it's the same, we need to do nothing
		return nil
	}

	bl.log.Infof("status has changed: %v", newStatus)

	bl.prevStatus = &newStatus

	// lookup the status-to-action map trying to find what to do next
	chosenAction, ok := bl.cases[newStatus]
	if !ok {
		bl.log.Errorf("failed to choose action for status: %+v", newStatus)

		// if we don't find a matching record, we just sleep
		chosenAction = a.Sleep(a.Forever)
	}

	// we want to loop the action
	chosenAction = a.Loop(chosenAction)

	// if there's already a task sent to worker, we need to stop its
	// execution
	if bl.cancelCurTask != nil {
		bl.log.Infof("cancelling prev task")
		bl.cancelCurTask()
	}

	newTaskCtx, newTaskCancel := context.WithCancel(ctx)
	bl.cancelCurTask = newTaskCancel
	ct := task{
		ctx: newTaskCtx,
		act: chosenAction,
	}

	bl.log.Infof("sending new task to worker: %v", chosenAction)

	// send it to the worker, and be careful not to block if the worker quits
	select {
	case bl.taskCh <- ct:
	case <-ctx.Done():
		return ctx.Err()
	}

	bl.log.Infof("sent new task to worker")

	return nil
}

// Run runs the main blinking loop. Controlled by the context cancellation and
// commands from HandleNewStatus(). The call blocks.
//
// There must be only one Run() running at a time.
func (bl *Blinker[S]) Run(ctx context.Context) error {
	for {
		bl.log.Infof("waiting for new task")

		var newTask task

		// wait for the next task, and be careful not to block if the poller quits
		select {
		case newTask = <-bl.taskCh:
		case <-ctx.Done():
			return ctx.Err()
		}

		bl.log.Infof("running new task: %v", newTask.act)

		err := newTask.act.Do(newTask.ctx, bl.actRecv)
		if err != nil {
			// if the action's Do() returned one of the context-done errors
			// we treat it as a normal termination, so we just go for the next one
			if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
				bl.log.Infof("task is done: its context's been cancelled")
				continue
			}
			return errors.Wrapf(err, "do action")
		}
	}
}
