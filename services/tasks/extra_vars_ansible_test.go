//go:build !windows

package tasks

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/semaphoreui/semaphore/db"
	"github.com/semaphoreui/semaphore/db_lib"
	"github.com/semaphoreui/semaphore/pkg/task_logger"
	"github.com/stretchr/testify/require"
)

type playbookOutput struct {
	task_logger.NopLogger
	bytes.Buffer
}

func (output *playbookOutput) LogCmd(cmd *exec.Cmd) {
	cmd.Stdout, cmd.Stderr = &output.Buffer, &output.Buffer
}

// Exercise Ansible's lazy templating as well as Semaphore's actual password
// prompt handler. Comparing the encoded strings keeps the expected values
// independent of the playbook's own Jinja expressions.
func TestAnsibleExtraVarsPlaybook(t *testing.T) {
	if _, err := exec.LookPath("ansible-playbook"); err != nil {
		t.Skip("ansible-playbook is not installed")
	}
	for _, mode := range []string{"plain", "vault"} {
		t.Run(mode, func(t *testing.T) {
			executor := newExtraVarsExecutor(t)
			executor.Environment.JSON = `{"ref":"{{ 6 * 7 }}","nested":[{"tag":"{{ 6 * 7 }}"}],"release":"2026.08","flag":"true","code":"00123","token":"original"}`
			playbook := `
- hosts: localhost
  gather_facts: false
  tasks:
    - ansible.builtin.assert:
        that:
          - ref | b64encode == 'e3sgNiAqIDcgfX0='
          - nested[0].tag | b64encode == 'e3sgNiAqIDcgfX0='
          - release == '2026.08'
          - flag == 'true'
          - code == '00123'
`
			if mode == "vault" {
				executor.Secret = `{"answer":"{{ 6 * 7 }}","token":"survey"}`
				executor.Environment.Secrets = []db.EnvironmentSecret{
					{Type: db.EnvironmentSecretVar, Name: "token", Secret: "{{ 6 * 7 }}"},
				}
				playbook += `          - answer | b64encode == 'e3sgNiAqIDcgfX0='
          - token | b64encode == 'e3sgNiAqIDcgfX0='
`
			}
			dir := t.TempDir()
			require.NoError(t, os.WriteFile(filepath.Join(dir, executor.Template.Playbook), []byte(playbook), 0o600))
			args, inputs, err := executor.getPlaybookArgs("admin", nil)
			require.NoError(t, err)

			output := &playbookOutput{}
			app := db_lib.AnsiblePlaybook{Repository: db.Repository{GitURL: dir}, Logger: output}
			var timer *time.Timer
			err = app.RunPlaybook(args, []string{"ANSIBLE_HOME=" + dir, "ANSIBLE_VAULT_ID_MATCH=True"}, inputs, func(p *os.Process) {
				timer = time.AfterFunc(30*time.Second, func() { _ = p.Kill() })
			})
			if timer != nil {
				timer.Stop()
			}
			require.NoError(t, err, "%s", output.String())
			require.Contains(t, output.String(), "All assertions passed")
		})
	}
}
