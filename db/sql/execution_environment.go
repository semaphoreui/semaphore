package sql

import (
	"errors"

	"github.com/semaphoreui/semaphore/db"
	"github.com/semaphoreui/semaphore/pkg/common_errors"
)

const executionEnvironmentSelect = "select e.*, " +
	"case when p.default_execution_environment_id = e.id then 1 else 0 end project_default " +
	"from project__execution_environment e " +
	"join project p on p.id = e.project_id " +
	"where e.project_id=?"

func (d *SqlDb) GetExecutionEnvironment(projectID int, id int) (env db.ExecutionEnvironment, err error) {
	err = d.selectOne(&env, executionEnvironmentSelect+" and e.id=?", projectID, id)
	return
}

func (d *SqlDb) GetExecutionEnvironments(projectID int) (envs []db.ExecutionEnvironment, err error) {
	envs = make([]db.ExecutionEnvironment, 0)
	_, err = d.selectAll(&envs, executionEnvironmentSelect+" order by e.name", projectID)
	return
}

// verifyExecutionEnvironment rejects a name another environment of the project has, whatever its
// case, and a credential that is not a login with password of the same project.
func (d *SqlDb) verifyExecutionEnvironment(env *db.ExecutionEnvironment) error {
	if err := env.Validate(); err != nil {
		return err
	}

	if err := d.verifyExecutionEnvironmentName(*env); err != nil {
		return err
	}

	if env.RegistryKeyID == nil {
		return nil
	}

	key, err := d.GetAccessKey(env.ProjectID, *env.RegistryKeyID)
	if errors.Is(err, db.ErrNotFound) {
		return common_errors.NewValidationError("the registry credential is not found in the project")
	}
	if err != nil {
		return err
	}

	// A secret variable or the secret of a task is not a credential of the Key Store.
	if key.Owner != db.AccessKeyShared {
		return common_errors.NewValidationError("the registry credential is not found in the project")
	}

	return env.ValidateRegistryKey(key)
}

// The name is compared exactly, like the unique index does: a looser rule here could be broken by two
// requests at the same moment, and the backup of such a project would be refused.
func (d *SqlDb) verifyExecutionEnvironmentName(env db.ExecutionEnvironment) error {
	existing, err := d.GetExecutionEnvironments(env.ProjectID)
	if err != nil {
		return err
	}

	for _, other := range existing {
		if other.ID != env.ID && other.Name == env.Name {
			return common_errors.NewValidationError("execution environment with name " + env.Name + " already exists")
		}
	}

	return nil
}

func (d *SqlDb) CreateExecutionEnvironment(env db.ExecutionEnvironment) (newEnv db.ExecutionEnvironment, err error) {
	env.ID = 0
	if err = d.verifyExecutionEnvironment(&env); err != nil {
		return
	}

	id, err := d.insert(
		"id",
		"insert into project__execution_environment "+
			"(project_id, name, description, image, pull_policy, registry_key_id) values (?, ?, ?, ?, ?, ?)",
		env.ProjectID,
		env.Name,
		env.Description,
		env.Image,
		env.PullPolicy,
		env.RegistryKeyID)
	if err != nil {
		// Saved at the same moment on another node, the unique index decides.
		if nameErr := d.verifyExecutionEnvironmentName(env); nameErr != nil {
			err = nameErr
		}
		return
	}

	newEnv = env
	newEnv.ID = id
	newEnv.ProjectDefault = false
	return
}

func (d *SqlDb) UpdateExecutionEnvironment(env db.ExecutionEnvironment) error {
	if _, err := d.GetExecutionEnvironment(env.ProjectID, env.ID); err != nil {
		return err
	}

	if err := d.verifyExecutionEnvironment(&env); err != nil {
		return err
	}

	_, err := d.exec(
		"update project__execution_environment set name=?, description=?, image=?, pull_policy=?, registry_key_id=? "+
			"where id=? and project_id=?",
		env.Name,
		env.Description,
		env.Image,
		env.PullPolicy,
		env.RegistryKeyID,
		env.ID,
		env.ProjectID)
	if err != nil {
		if nameErr := d.verifyExecutionEnvironmentName(env); nameErr != nil {
			return nameErr
		}
	}

	return err
}

func (d *SqlDb) DeleteExecutionEnvironment(projectID int, id int) error {
	refs, err := d.GetExecutionEnvironmentRefs(projectID, id)
	if err != nil {
		return err
	}

	inUse := common_errors.NewValidationError("the execution environment is in use")
	if refs.InUse() {
		return inUse
	}

	err = requireDeletedRow(d.exec(
		"delete from project__execution_environment where project_id=? and id=?", projectID, id))

	// Taken into use after the check, the foreign keys keep it.
	if errors.Is(err, db.ErrInvalidOperation) {
		return inUse
	}

	return err
}

func (d *SqlDb) GetExecutionEnvironmentRefs(projectID int, id int) (refs db.ExecutionEnvironmentReferrers, err error) {
	refs.Projects = make([]db.ObjectReferrer, 0)

	refs.Templates, err = d.getObjectRefsByColumn(projectID, db.TemplateProps, "execution_environment_id", id)
	if err != nil {
		return
	}

	project, err := d.GetProject(projectID)
	if err != nil {
		return
	}

	if project.DefaultExecutionEnvironmentID != nil && *project.DefaultExecutionEnvironmentID == id {
		refs.Projects = append(refs.Projects, db.ObjectReferrer{ID: project.ID, Name: project.Name})
	}

	return
}

func (d *SqlDb) SetDefaultExecutionEnvironment(projectID int, id *int) error {
	if err := d.verifyExecutionEnvironmentScope(projectID, id); err != nil {
		return err
	}

	_, err := d.exec("update project set default_execution_environment_id=? where id=?", id, projectID)
	return err
}

// verifyExecutionEnvironmentScope rejects an environment which the project does not have.
func (d *SqlDb) verifyExecutionEnvironmentScope(projectID int, id *int) error {
	if id == nil {
		return nil
	}

	_, err := d.GetExecutionEnvironment(projectID, *id)
	if errors.Is(err, db.ErrNotFound) {
		return common_errors.NewValidationError("the execution environment is not found in the project")
	}

	return err
}

// verifyTemplateExecutionEnvironment checks what a template runs in: an environment of its own
// project, or none, but not both.
func (d *SqlDb) verifyTemplateExecutionEnvironment(tmpl db.Template) error {
	if tmpl.ExecutionEnvironmentDisabled && tmpl.ExecutionEnvironmentID != nil {
		return common_errors.NewValidationError(
			"execution_environment_disabled can not be combined with execution_environment_id")
	}

	return d.verifyExecutionEnvironmentScope(tmpl.ProjectID, tmpl.ExecutionEnvironmentID)
}

// verifyExecutionEnvironmentsAcceptKey keeps a registry credential from becoming another kind of
// key: the change would be accepted and the image pull would fail when a task runs.
func (d *SqlDb) verifyExecutionEnvironmentsAcceptKey(key db.AccessKey) error {
	envs, err := d.GetExecutionEnvironments(*key.ProjectID)
	if err != nil {
		return err
	}

	for _, env := range envs {
		if env.RegistryKeyID == nil || *env.RegistryKeyID != key.ID {
			continue
		}

		if err = env.ValidateRegistryKey(key); err != nil {
			return common_errors.NewValidationError(
				"the execution environment " + env.Name + " uses this credential: " + err.Error())
		}
	}

	return nil
}
