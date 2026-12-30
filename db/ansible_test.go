package db

import (
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAnsibleTemplateParams_RunFilter(t *testing.T) {
	template := AnsibleTemplateParams{Limit: []string{"web"}, Tags: []string{"deploy"}, SkipTags: []string{"slow"}}
	task := AnsibleTaskParams{Limit: []string{"db"}, Tags: []string{"check"}, SkipTags: []string{}}
	allowed := template
	allowed.AllowOverrideLimit, allowed.AllowOverrideTags, allowed.AllowOverrideSkipTags = true, true, true

	tests := []struct {
		name     string
		template AnsibleTemplateParams
		task     AnsibleTaskParams
		want     AnsibleRunFilter
	}{
		{"the template does not allow a choice", template, task, AnsibleRunFilter{Limit: []string{"web"}, Tags: []string{"deploy"}, SkipTags: []string{"slow"}}},
		{"the task chooses", allowed, task, AnsibleRunFilter{Limit: []string{"db"}, Tags: []string{"check"}, SkipTags: []string{}}},
		{"the task does not choose", allowed, AnsibleTaskParams{}, AnsibleRunFilter{Limit: []string{"web"}, Tags: []string{"deploy"}, SkipTags: []string{"slow"}}},
		{"nothing is set", AnsibleTemplateParams{}, AnsibleTaskParams{}, AnsibleRunFilter{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, tt.template.RunFilter(tt.task))
		})
	}
}

func TestAnsibleRunFilter_LimitFile(t *testing.T) {
	long := make([]string, 6000)
	for i := range long {
		long[i] = fmt.Sprintf("host-%05d.example.com", i)
	}

	_, isFile := AnsibleRunFilter{Limit: []string{"web", "db"}}.LimitFile()
	assert.False(t, isFile)

	content, isFile := AnsibleRunFilter{Limit: long}.LimitFile()
	require.True(t, isFile)
	assert.Contains(t, string(content), "host-00000.example.com\nhost-00001.example.com\n")
	assert.Equal(t, byte('\n'), content[len(content)-1])

	content, isFile = AnsibleRunFilter{Limit: append([]string{"web,db"}, long...)}.LimitFile()
	require.True(t, isFile)
	assert.True(t, strings.HasPrefix(string(content), "web\ndb\nhost-00000.example.com\n"))
}
