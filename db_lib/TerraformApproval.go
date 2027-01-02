package db_lib

import (
	"sync"

	"github.com/semaphoreui/semaphore/pkg/task_logger"
)

// terraformApproval carries the task status from the status listener to the goroutine
// that waits for the user's decision. The zero value is ready to use.
type terraformApproval struct {
	mu      sync.Mutex
	status  task_logger.TaskStatus
	changed chan struct{} // changed is closed on the next status, nil if nobody waits
}

func isApprovalDecision(status task_logger.TaskStatus) bool {
	return status == task_logger.TaskConfirmed || status == task_logger.TaskRejected
}

func (a *terraformApproval) setStatus(status task_logger.TaskStatus) {
	a.mu.Lock()
	defer a.mu.Unlock()

	// A quick answer can be delivered before the prompt it answers: listeners run in
	// the goroutine that sets the status. Running follows every answer, so a prompt
	// right after a decision is always that late one.
	if status == task_logger.TaskWaitingConfirmation && isApprovalDecision(a.status) {
		return
	}

	a.status = status
	if a.changed != nil {
		close(a.changed)
		a.changed = nil
	}
}

// wait blocks until the user has confirmed or rejected. It returns false when there is
// nothing to wait for any more: the task is over or stopping, or a channel is closed.
func (a *terraformApproval) wait(stopCh <-chan struct{}, done <-chan struct{}) (confirmed bool, decided bool) {
	for {
		if isStopped(stopCh) || isStopped(done) {
			return false, false
		}

		a.mu.Lock()
		status := a.status
		if a.changed == nil {
			a.changed = make(chan struct{})
		}
		changed := a.changed
		a.mu.Unlock()

		if isApprovalDecision(status) {
			return status == task_logger.TaskConfirmed, true
		}
		if status.IsFinished() || status == task_logger.TaskStoppingStatus {
			return false, false
		}

		select {
		case <-changed:
		case <-stopCh:
		case <-done:
		}
	}
}
