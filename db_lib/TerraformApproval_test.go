package db_lib

import (
	"testing"
	"time"

	"github.com/semaphoreui/semaphore/pkg/task_logger"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestTerraformApproval_Wait(t *testing.T) {
	tests := []struct {
		name      string
		statuses  []task_logger.TaskStatus
		confirmed bool
		decided   bool
	}{
		{"confirmed", []task_logger.TaskStatus{task_logger.TaskWaitingConfirmation, task_logger.TaskConfirmed}, true, true},
		{"rejected", []task_logger.TaskStatus{task_logger.TaskWaitingConfirmation, task_logger.TaskRejected}, false, true},
		{"answer overtakes the prompt", []task_logger.TaskStatus{task_logger.TaskConfirmed, task_logger.TaskWaitingConfirmation}, true, true},
		{"stopping", []task_logger.TaskStatus{task_logger.TaskWaitingConfirmation, task_logger.TaskStoppingStatus}, false, false},
		{"stopped", []task_logger.TaskStatus{task_logger.TaskWaitingConfirmation, task_logger.TaskStoppedStatus}, false, false},
	}
	for _, tt := range tests {
		for _, early := range []bool{true, false} {
			name := tt.name + "/while waiting"
			if early {
				name = tt.name + "/before waiting"
			}
			t.Run(name, func(t *testing.T) {
				approval := &terraformApproval{}
				send := func() {
					for _, status := range tt.statuses {
						approval.setStatus(status)
					}
				}
				if early {
					send()
				} else {
					go send()
				}
				confirmed, decided := approval.wait(nil, nil)
				assert.Equal(t, tt.confirmed, confirmed)
				assert.Equal(t, tt.decided, decided)
			})
		}
	}
}

func TestTerraformApproval_SecondPromptNeedsItsOwnAnswer(t *testing.T) {
	approval := &terraformApproval{}
	for _, status := range []task_logger.TaskStatus{
		task_logger.TaskWaitingConfirmation, task_logger.TaskConfirmed, task_logger.TaskRunningStatus, task_logger.TaskWaitingConfirmation,
	} {
		approval.setStatus(status)
	}
	done := make(chan struct{})
	time.AfterFunc(50*time.Millisecond, func() { close(done) })

	_, decided := approval.wait(nil, done)

	assert.False(t, decided)
}

func TestTerraformApproval_ClosedChannelsEndTheWait(t *testing.T) {
	for _, name := range []string{"stop", "done"} {
		t.Run(name, func(t *testing.T) {
			approval := &terraformApproval{}
			approval.setStatus(task_logger.TaskWaitingConfirmation)
			stopCh, done := make(chan struct{}), make(chan struct{})
			result := make(chan bool, 1)
			go func() {
				_, decided := approval.wait(stopCh, done)
				result <- decided
			}()
			if name == "stop" {
				close(stopCh)
			} else {
				close(done)
			}
			select {
			case decided := <-result:
				assert.False(t, decided)
			case <-time.After(5 * time.Second):
				require.Fail(t, "still waiting")
			}
		})
	}
}
