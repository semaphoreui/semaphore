package tasks

import (
	"crypto/rand"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/semaphoreui/semaphore/db"
	"github.com/semaphoreui/semaphore/pkg/ansible_vault"
	"github.com/semaphoreui/semaphore/util"
	log "github.com/sirupsen/logrus"
	"gopkg.in/yaml.v3"
)

// Extra vars from tasks, webhook extraction and variable groups are data.
// Apply the same rule after merging them, including nested lists and maps.
func extraVarsYAML(vars map[string]any) ([]byte, error) {
	var root yaml.Node
	if err := root.Encode(vars); err != nil {
		return nil, err
	}
	markUnsafe(&root)
	return yaml.Marshal(&root)
}

// Only tag strings Ansible might template. Recent ansible-core versions
// resolve !unsafe scalars as plain YAML even when quoted, changing strings
// such as "00123", "true" and "2026.08" into numbers or booleans.
func markUnsafe(node *yaml.Node) {
	if node.Kind == yaml.ScalarNode && node.Tag == "!!str" {
		node.Style = yaml.DoubleQuotedStyle
		s := node.Value
		if strings.HasPrefix(s, "#jinja2:") || strings.Contains(s, "{{") ||
			strings.Contains(s, "{%") || strings.Contains(s, "{#") {
			node.Tag = "!unsafe"
		}
	}
	for _, child := range node.Content {
		markUnsafe(child)
	}
}

// writeExtraVarsFile keeps values off argv. If any extra var is secret,
// encrypt the document before writing it and supply the one-off password
// through the same prompt handler used for template vaults.
func (t *LocalExecutor) writeExtraVarsFile(username string, incomingVersion *string) (vaultID, password string, err error) {
	vars, hasSecrets, err := t.getEnvironmentExtraVars(username, incomingVersion)
	if err != nil {
		return "", "", err
	}
	// Group secrets used to be passed last, overriding earlier values.
	for _, secret := range t.Environment.Secrets {
		if secret.Type == db.EnvironmentSecretVar {
			vars[secret.Name] = secret.Secret
			hasSecrets = true
		}
	}

	content, err := extraVarsYAML(vars)
	if err != nil {
		return "", "", err
	}
	if hasSecrets {
		vaultID, password = rand.Text(), rand.Text()
		content, err = ansible_vault.Encrypt(content, password, vaultID)
		if err != nil {
			return "", "", err
		}
	}

	// Ansible runs in the checked-out repository, which may have a
	// different working directory from the server or runner.
	dir, err := filepath.Abs(util.Config.GetProjectTmpDir(t.Template.ProjectID))
	if err != nil {
		return "", "", err
	}
	if err = os.MkdirAll(dir, 0o755); err != nil {
		return "", "", err
	}
	f, err := os.CreateTemp(dir, fmt.Sprintf("task_%d_extra_vars_*.yml", t.Task.ID))
	if err != nil {
		return "", "", err
	}
	t.extraVarsFile = f.Name()
	_, err = f.Write(content)
	if closeErr := f.Close(); err == nil {
		err = closeErr
	}
	if err == nil && util.Config.Process != nil {
		err = util.ChownDir(f.Name())
	}
	if err != nil {
		t.destroyExtraVarsFile()
		return "", "", err
	}
	return vaultID, password, nil
}

func (t *LocalExecutor) destroyExtraVarsFile() {
	if t.extraVarsFile == "" {
		return
	}
	if err := os.Remove(t.extraVarsFile); err != nil && !os.IsNotExist(err) {
		log.WithError(err).WithField("task_id", t.Task.ID).Warn("Failed to remove Ansible extra vars file")
	}
	t.extraVarsFile = ""
}
