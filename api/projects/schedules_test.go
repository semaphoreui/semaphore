package projects

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/semaphoreui/semaphore/db"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSetScheduleActive_RunAt(t *testing.T) {
	past := time.Now().Add(-time.Hour)
	future := time.Now().Add(time.Hour)

	tests := []struct {
		name           string
		runAt          time.Time
		deleteAfterRun bool
		body           string
		wantCode       int
		wantActive     bool
	}{
		{"enable past", past, false, `{"active":true}`, http.StatusBadRequest, false},
		{"enable past with delete after run", past, true, `{"active":true}`, http.StatusBadRequest, false},
		{"disable past", past, false, `{"active":false}`, http.StatusNoContent, false},
		{"enable future", future, true, `{"active":true}`, http.StatusNoContent, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newResourceFixture(t)
			pool := f.schedulePool(t)
			template := f.template(t)
			// Created after the pool, so that only the handler refreshes it.
			schedule, err := f.store.CreateSchedule(db.Schedule{
				Name:           "once",
				ProjectID:      f.project.ID,
				TemplateID:     &template.ID,
				Type:           db.ScheduleTypeRunAt,
				RunAt:          &tt.runAt,
				DeleteAfterRun: tt.deleteAfterRun,
			})
			require.NoError(t, err)

			r, rec := f.request(http.MethodPut, tt.body, map[string]any{"schedule": schedule, "schedule_pool": pool}, nil)
			w := httptest.NewRecorder()

			SetScheduleActive(w, r)

			require.Equal(t, tt.wantCode, w.Code, w.Body.String())
			stored, err := f.store.GetSchedule(f.project.ID, schedule.ID)
			require.NoError(t, err, "the schedule is kept")
			assert.Equal(t, tt.wantActive, stored.Active)
			if tt.wantCode == http.StatusBadRequest {
				assert.Contains(t, w.Body.String(), "run_at must be in the future")
				assert.Empty(t, rec.All())
			}
		})
	}
}
