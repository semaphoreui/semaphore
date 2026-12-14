package db

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestIntegration_Validate(t *testing.T) {
	templateID := 7
	workflowID := 9

	tests := []struct {
		name        string
		integration Integration
		wantErr     string
	}{
		{"template target", Integration{Name: "hook", GroupID: 1, TemplateID: &templateID}, ""},
		{"workflow target", Integration{Name: "hook", GroupID: 1, WorkflowID: &workflowID}, ""},
		{"no name", Integration{GroupID: 1, TemplateID: &templateID}, "No Name set for integration"},
		{"no group", Integration{Name: "hook", TemplateID: &templateID}, "Integration must belong to an integration group"},
		{"no target", Integration{Name: "hook", GroupID: 1}, "Integration must run a template or a workflow"},
		{"both targets", Integration{Name: "hook", GroupID: 1, TemplateID: &templateID, WorkflowID: &workflowID}, "Integration can run either a template or a workflow, not both"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.integration.Validate()
			if tt.wantErr == "" {
				assert.NoError(t, err)
				return
			}
			assert.ErrorContains(t, err, tt.wantErr)
		})
	}
}

func TestIntegration_RunsWorkflow(t *testing.T) {
	id := 1
	assert.False(t, (&Integration{TemplateID: &id}).RunsWorkflow())
	assert.True(t, (&Integration{WorkflowID: &id}).RunsWorkflow())
}

func TestIntegrationMatcher_Validate(t *testing.T) {
	tests := []struct {
		name    string
		matcher IntegrationMatcher
		valid   bool
	}{
		{"header", IntegrationMatcher{Name: "m", MatchType: IntegrationMatchHeader, Method: IntegrationMatchMethodEquals, Key: "X-Event", Value: "push"}, true},
		{"body", IntegrationMatcher{Name: "m", MatchType: IntegrationMatchBody, BodyDataType: IntegrationBodyDataString, Method: IntegrationMatchMethodContains, Key: "-", Value: "push"}, true},
		{"always needs no key or value", IntegrationMatcher{Name: "m", MatchType: IntegrationMatchAlways}, true},
		{"header without key", IntegrationMatcher{Name: "m", MatchType: IntegrationMatchHeader, Value: "push"}, false},
		{"header without value", IntegrationMatcher{Name: "m", MatchType: IntegrationMatchHeader, Key: "X-Event"}, false},
		{"no match type", IntegrationMatcher{Name: "m"}, false},
		{"unknown match type", IntegrationMatcher{Name: "m", MatchType: "anything", Key: "k", Value: "v"}, false},
		{"no name", IntegrationMatcher{MatchType: IntegrationMatchAlways}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.matcher.Validate()
			if tt.valid {
				assert.NoError(t, err)
			} else {
				assert.Error(t, err)
			}
		})
	}
}

func TestIntegrationMatcher_Normalize(t *testing.T) {
	always := IntegrationMatcher{Name: "m", MatchType: IntegrationMatchAlways, Method: IntegrationMatchMethodEquals, BodyDataType: IntegrationBodyDataJSON, Key: "k", Value: "v"}
	always.Normalize()
	assert.Equal(t, IntegrationMatcher{Name: "m", MatchType: IntegrationMatchAlways}, always)

	header := IntegrationMatcher{Name: "m", MatchType: IntegrationMatchHeader, Method: IntegrationMatchMethodEquals, Key: "k", Value: "v"}
	kept := header
	header.Normalize()
	assert.Equal(t, kept, header, "a header matcher keeps its fields")
}
