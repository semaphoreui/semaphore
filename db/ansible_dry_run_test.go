package db

import (
	"testing"

	"github.com/semaphoreui/semaphore/pkg/common_errors"
	"github.com/stretchr/testify/assert"
)

func TestTemplate_CheckDryRun(t *testing.T) {
	hidden := MapStringAnyField{"hide_dry_run": true}
	tests := []struct {
		name       string
		app        TemplateApp
		tplParams  MapStringAnyField
		taskParams MapStringAnyField
		refused    bool
	}{
		{"dry run of a template that hides it", AppAnsible, hidden, MapStringAnyField{"dry_run": true}, true},
		{"real run of a template that hides it", AppAnsible, hidden, MapStringAnyField{"dry_run": false}, false},
		{"no params", AppAnsible, hidden, nil, false},
		{"dry run of a template that offers it", AppAnsible, nil, MapStringAnyField{"dry_run": true}, false},
		{"another app", AppBash, hidden, MapStringAnyField{"dry_run": true}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tpl := Template{App: tt.app, TaskParams: tt.tplParams}

			err := tpl.CheckDryRun(Task{Params: tt.taskParams})

			if !tt.refused {
				assert.NoError(t, err)
				return
			}
			var validationErr *common_errors.ValidationError
			assert.ErrorAs(t, err, &validationErr)
		})
	}
}
