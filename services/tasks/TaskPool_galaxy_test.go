package tasks

import (
	"errors"
	"testing"

	"github.com/semaphoreui/semaphore/db"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type fakeGalaxyService struct {
	err    error
	issued []int
}

func (s *fakeGalaxyService) IssueTaskToken(task db.Task) (string, error) {
	s.issued = append(s.issued, task.ID)
	return "secret", s.err
}

func TestTaskPool_GalaxyToken(t *testing.T) {
	on := db.MapStringAnyField{"use_galaxy_server": true}
	tests := []struct {
		name     string
		template db.Template
		expected string
	}{
		{"on", db.Template{App: db.AppAnsible, TaskParams: on}, "secret"},
		{"off", db.Template{App: db.AppAnsible}, ""},
		{"another app", db.Template{App: db.AppBash, TaskParams: on}, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := &fakeGalaxyService{}
			pool := &TaskPool{}
			pool.SetGalaxyService(svc)
			token, err := pool.GalaxyToken(db.Task{ID: 7}, tt.template)
			require.NoError(t, err)
			assert.Equal(t, tt.expected, token)
			assert.Equal(t, tt.expected != "", len(svc.issued) == 1)
		})
	}

	t.Run("the task fails instead of using another server", func(t *testing.T) {
		pool := &TaskPool{}
		pool.SetGalaxyService(&fakeGalaxyService{err: errors.New("only in PRO")})
		_, err := pool.GalaxyToken(db.Task{ID: 7}, tests[0].template)
		assert.ErrorContains(t, err, "only in PRO")
	})
}
