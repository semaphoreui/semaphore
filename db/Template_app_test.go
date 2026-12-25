package db

import (
	"encoding/json"
	"testing"

	"github.com/semaphoreui/semaphore/pkg/agentprompt"
	"github.com/semaphoreui/semaphore/pkg/common_errors"
	"github.com/semaphoreui/semaphore/util"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestTemplate_Validate_App(t *testing.T) {
	orig := util.Config
	defer func() { util.Config = orig }()

	util.Config = &util.ConfigType{
		Apps: map[string]util.App{"bash": {Active: true}},
	}

	// Arbitrary binary not in the whitelist must be rejected before persisting.
	tpl := &Template{Name: "rce", Playbook: "-c", App: "/bin/sh"}
	assert.EqualError(t, tpl.Validate(), "invalid app: /bin/sh")

	// Whitelisted app is accepted.
	ok := &Template{Name: "legit", Playbook: "script.sh", App: "bash"}
	assert.NoError(t, ok.Validate())

	// Empty legacy app runs no command and stays allowed.
	empty := &Template{Name: "legacy", Playbook: "site.yml", App: ""}
	assert.NoError(t, empty.Validate())
}

func TestTemplateApp_IsAgent(t *testing.T) {
	tests := []struct {
		app      TemplateApp
		expected bool
	}{
		{AppCodex, true},
		{AppClaude, true},
		{AppAnsible, false},
		{AppTerraform, false},
		{AppBash, false},
		{"", false},
	}
	for _, tt := range tests {
		t.Run(string(tt.app), func(t *testing.T) {
			assert.Equal(t, tt.expected, tt.app.IsAgent())
		})
	}
}

func TestTemplateApp_AgentInventoryTypes(t *testing.T) {
	for _, app := range []TemplateApp{AppCodex, AppClaude} {
		t.Run(string(app), func(t *testing.T) {
			assert.Equal(t, []InventoryType{InventoryMcp}, app.InventoryTypes())
			assert.True(t, app.HasInventoryType(InventoryMcp))
			assert.False(t, app.HasInventoryType(InventoryStatic))
			assert.True(t, app.RepositoryFileFilter().OnlyDirectories)
		})
	}

	for _, app := range []TemplateApp{AppAnsible, AppTerraform, AppTofu, AppBash} {
		t.Run(string(app)+" has no mcp", func(t *testing.T) {
			assert.False(t, app.HasInventoryType(InventoryMcp))
		})
	}
}

func agentTemplate(app TemplateApp, params MapStringAnyField) *Template {
	keyID := 5
	return &Template{Name: "agent", App: app, TaskParams: params, HarnessKeyID: &keyID}
}

func TestTemplate_Validate_HarnessKey(t *testing.T) {
	orig := util.Config
	defer func() { util.Config = orig }()

	util.Config = &util.ConfigType{
		Apps: map[string]util.App{"codex": {Active: true}, "claude": {Active: true}, "bash": {Active: true}},
	}

	for _, app := range []TemplateApp{AppCodex, AppClaude} {
		t.Run(string(app)+" needs a key", func(t *testing.T) {
			tpl := agentTemplate(app, MapStringAnyField{"prompt": "fix the tests"})
			require.NoError(t, tpl.Validate())

			tpl.HarnessKeyID = nil
			assert.EqualError(t, tpl.Validate(), "agent template API key can not be empty")
		})
	}

	t.Run("a script takes none", func(t *testing.T) {
		tpl := agentTemplate(AppBash, nil)
		tpl.Playbook = "deploy.sh"
		assert.EqualError(t, tpl.Validate(), "template API key is supported only for AI agent templates")

		tpl.HarnessKeyID = nil
		assert.NoError(t, tpl.Validate())
	})
}

// The key never travels with the template, whoever serializes it.
func TestTemplate_HarnessKeyIsNotSerialized(t *testing.T) {
	tpl := agentTemplate(AppClaude, nil)
	secret := "ciphertext"
	tpl.HarnessKey = &AccessKey{ID: 5, Name: "llm key", Secret: &secret, String: "sk-plain"}

	body, err := json.Marshal(tpl)
	require.NoError(t, err)

	assert.Contains(t, string(body), `"harness_key_id":5`)
	for _, leaked := range []string{"sk-plain", "ciphertext", "llm key"} {
		assert.NotContains(t, string(body), leaked)
	}
}

func TestTemplate_Validate_Agent(t *testing.T) {
	orig := util.Config
	defer func() { util.Config = orig }()

	util.Config = &util.ConfigType{
		Apps: map[string]util.App{"codex": {Active: true}, "claude": {Active: true}},
	}

	tests := []struct {
		name    string
		params  MapStringAnyField
		errText string
	}{
		{"prompt set, no playbook needed", MapStringAnyField{"prompt": "fix the tests"}, ""},
		{"empty prompt but override allowed", MapStringAnyField{"allow_override_prompt": true}, ""},
		{"no prompt", MapStringAnyField{}, "agent template prompt can not be empty"},
		{"blank prompt", MapStringAnyField{"prompt": "   "}, "agent template prompt can not be empty"},
		{"wrong prompt type", MapStringAnyField{"prompt": 42}, "invalid task params"},
	}
	for _, tt := range tests {
		for _, app := range []TemplateApp{AppCodex, AppClaude} {
			t.Run(string(app)+"/"+tt.name, func(t *testing.T) {
				err := agentTemplate(app, tt.params).Validate()
				if tt.errText == "" {
					assert.NoError(t, err)
				} else {
					assert.ErrorContains(t, err, tt.errText)
				}
			})
		}
	}
}

func TestTemplate_AgentPrompt(t *testing.T) {
	tests := []struct {
		name       string
		tplParams  MapStringAnyField
		taskPrompt string
		expected   string
		errText    string
	}{
		{"template prompt", MapStringAnyField{"prompt": "tpl"}, "", "tpl", ""},
		{"task prompt allowed", MapStringAnyField{"prompt": "tpl", "allow_override_prompt": true}, "task", "task", ""},
		{"blank task prompt falls back", MapStringAnyField{"prompt": "tpl", "allow_override_prompt": true}, "  ", "tpl", ""},
		{"task prompt not allowed", MapStringAnyField{"prompt": "tpl"}, "task", "", "does not allow overriding the prompt"},
		{"nothing to run", MapStringAnyField{"allow_override_prompt": true}, "", "", "agent prompt can not be empty"},
		{"expressions stay until the run", MapStringAnyField{"prompt": "${{ secrets.env.KEY }} ${{ vars.extra.a }}"}, "",
			"${{ secrets.env.KEY }} ${{ vars.extra.a }}", ""},
		{"malformed expression", MapStringAnyField{"prompt": "${{ vars.a }}"}, "", "", "invalid prompt expression"},
		{"task prompt is not checked", MapStringAnyField{"prompt": "tpl", "allow_override_prompt": true},
			"${{ secrets.env.KEY }} ${{ vars.a }}", "${{ secrets.env.KEY }} ${{ vars.a }}", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tpl := agentTemplate(AppClaude, tt.tplParams)
			prompt, err := tpl.AgentPrompt(AgentTaskParams{Prompt: tt.taskPrompt})
			if tt.errText == "" {
				require.NoError(t, err)
				assert.Equal(t, tt.expected, prompt)
			} else {
				assert.ErrorContains(t, err, tt.errText)
			}
		})
	}
}

func TestTask_ValidateNewTask_AgentPrompt(t *testing.T) {
	tpl := agentTemplate(AppCodex, MapStringAnyField{"prompt": "tpl"})

	ok := Task{}
	assert.NoError(t, ok.ValidateNewTask(*tpl))

	overridden := Task{Params: MapStringAnyField{"prompt": "other"}}
	err := overridden.ValidateNewTask(*tpl)
	var validationErr *common_errors.ValidationError
	assert.ErrorAs(t, err, &validationErr)

	tpl.TaskParams["allow_override_prompt"] = true
	assert.NoError(t, overridden.ValidateNewTask(*tpl))
}

func TestTemplate_ExpandAgentPrompt(t *testing.T) {
	values := agentprompt.Values{
		ExtraVars:  map[string]string{"repo": "semaphore"},
		EnvSecrets: map[string]string{"KEY": "key-123"},
	}
	tests := []struct {
		name       string
		tplParams  MapStringAnyField
		taskPrompt string
		expected   string
		secrets    []string
		errText    string
	}{
		{"template prompt", MapStringAnyField{"prompt": "${{ vars.extra.repo }}: ${{ secrets.env.KEY }}"}, "",
			"semaphore: key-123", []string{"key-123"}, ""},
		{"task prompt stays as it is", MapStringAnyField{"prompt": "${{ vars.extra.repo }}", "allow_override_prompt": true},
			"about ${{ vars.extra.repo }}, ${{ secrets.env.KEY }}, ${{ vars.env.NOPE }} and ${{ vars.bad }}",
			"about ${{ vars.extra.repo }}, ${{ secrets.env.KEY }}, ${{ vars.env.NOPE }} and ${{ vars.bad }}", nil, ""},
		{"missing variable", MapStringAnyField{"prompt": "${{ vars.env.NOPE }}"}, "", "", nil,
			`no environment variable "NOPE"`},
		{"task prompt not allowed", MapStringAnyField{"prompt": "tpl"}, "task", "", nil,
			"does not allow overriding the prompt"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tpl := agentTemplate(AppClaude, tt.tplParams)

			prompt, secrets, err := tpl.ExpandAgentPrompt(AgentTaskParams{Prompt: tt.taskPrompt}, values)

			if tt.errText == "" {
				require.NoError(t, err)
				assert.Equal(t, tt.expected, prompt)
				assert.Equal(t, tt.secrets, secrets)
				return
			}
			var validationErr *common_errors.ValidationError
			assert.ErrorAs(t, err, &validationErr)
			assert.ErrorContains(t, err, tt.errText)
		})
	}
}

func TestTemplate_Validate_AgentPromptExpressions(t *testing.T) {
	orig := util.Config
	defer func() { util.Config = orig }()

	util.Config = &util.ConfigType{Apps: map[string]util.App{"claude": {Active: true}}}

	tests := []struct {
		name    string
		prompt  string
		errText string
	}{
		{"variables and secrets", "${{ vars.extra.a }} ${{ secrets.extra.b }}", ""},
		{"another context", "${{ github.sha }}", ""},
		{"malformed", "${{ secrets.TOKEN }}", "invalid prompt expression ${{ secrets.TOKEN }}"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tpl := agentTemplate(AppClaude, MapStringAnyField{"prompt": tt.prompt})

			err := tpl.Validate()

			if tt.errText == "" {
				assert.NoError(t, err)
				return
			}
			assert.ErrorContains(t, err, tt.errText)
		})
	}
}
