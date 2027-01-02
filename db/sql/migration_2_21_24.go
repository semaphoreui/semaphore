package sql

import (
	"strings"

	"github.com/go-gorp/gorp/v3"
	"github.com/semaphoreui/semaphore/db"
	log "github.com/sirupsen/logrus"
)

// migration_2_21_24 replaces project__template.executor_image with execution environments: one
// environment for every distinct image of a project. The hook only reads and writes rows, so a
// failure leaves the database as it was on MySQL too; v2.21.24.sql drops the column after it.
type migration_2_21_24 struct {
	db *SqlDb
}

type migration_2_21_24_environment struct {
	ID    int    `db:"id"`
	Name  string `db:"name"`
	Image string `db:"image"`
}

// PreApply compares images in Go, because the collation of a MySQL column ignores the case and a
// tag does not. An image that is not a valid reference is taken as it is: its tasks fail the way
// they did, and the upgrade goes on.
func (m migration_2_21_24) PreApply(tx *gorp.Transaction) error {
	var templates []struct {
		ID        int    `db:"id"`
		ProjectID int    `db:"project_id"`
		Name      string `db:"name"`
		Image     string `db:"executor_image"`
	}
	_, err := tx.Select(&templates, m.db.PrepareQuery(`
		select id, project_id, name, executor_image
		from project__template
		where executor_image is not null and execution_environment_id is null
		order by project_id, id
	`))
	if err != nil {
		return err
	}

	projects := make(map[int][]migration_2_21_24_environment)

	for _, tpl := range templates {
		image := strings.TrimSpace(tpl.Image)
		if image == "" {
			continue
		}

		environments, loaded := projects[tpl.ProjectID]
		if !loaded {
			// A rollback of this migration keeps the environments, so they may be there already.
			_, err = tx.Select(&environments, m.db.PrepareQuery(`
				select id, name, image from project__execution_environment
				where project_id = ? and pull_policy is null and registry_key_id is null
				order by id
			`), tpl.ProjectID)
			if err != nil {
				return err
			}
		}

		id := 0
		for _, env := range environments {
			if env.Image == image {
				id = env.ID
				break
			}
		}

		if id == 0 {
			var names []string
			if _, err = tx.Select(&names, m.db.PrepareQuery(
				"select name from project__execution_environment where project_id = ?"), tpl.ProjectID); err != nil {
				return err
			}
			name := db.ExecutionEnvironmentNameForImage(image, names)

			if _, err = tx.Exec(m.db.PrepareQuery(
				"insert into project__execution_environment (project_id, name, description, image) values (?, ?, '', ?)"),
				tpl.ProjectID, name, image); err != nil {
				return err
			}

			var inserted int64
			if inserted, err = tx.SelectInt(m.db.PrepareQuery(
				"select id from project__execution_environment where project_id = ? and name = ?"),
				tpl.ProjectID, name); err != nil {
				return err
			}
			id = int(inserted)
			environments = append(environments, migration_2_21_24_environment{ID: id, Name: name, Image: image})
		}
		projects[tpl.ProjectID] = environments

		if _, err = tx.Exec(m.db.PrepareQuery(
			"update project__template set execution_environment_id = ? where id = ?"), id, tpl.ID); err != nil {
			return err
		}

		// Only a container runner used the image; a template that ran on another runner does not
		// run there any more, and this is where an administrator finds out which ones to check.
		log.WithFields(log.Fields{
			"context":                  "migration",
			"version":                  "2.21.24",
			"project_id":               tpl.ProjectID,
			"template_id":              tpl.ID,
			"template":                 tpl.Name,
			"execution_environment_id": id,
			"image":                    image,
		}).Warn("The container image of the template is now an execution environment of the project")
	}

	return nil
}
