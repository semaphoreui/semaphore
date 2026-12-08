package sql

import (
	"fmt"
	"strings"

	"github.com/go-gorp/gorp/v3"
	"github.com/semaphoreui/semaphore/util"
	log "github.com/sirupsen/logrus"
)

// migration_2_21_14 moves webhook aliases and authorization from integrations
// to endpoints and integration groups. The data moves in v2.21.14.sql and
// back in v2.21.14.err.sql; the hooks do what SQL cannot: log what the
// migration removes, drop a foreign key one dialect left unnamed, and refuse
// a rollback that would not be safe.
type migration_2_21_14 struct {
	db *SqlDb
}

// PreApply logs the matchers the migration is about to remove, then drops the
// unnamed MySQL foreign key on project__integration.auth_secret_id, which
// v2.9.61 created without a name, so the SQL can drop the column. Postgres
// drops a column's constraints with it, and SQLite rebuilds the table.
func (m migration_2_21_14) PreApply(tx *gorp.Transaction) error {
	if err := m.logDormantMatchers(tx); err != nil {
		return err
	}

	if m.db.GetDialect() != util.DbDriverMySQL {
		return nil
	}

	return dropMysqlForeignKey(tx, "project__integration", "auth_secret_id")
}

// logDormantMatchers names every integration that is reached by its own
// aliases and still has matchers. The receiver never checked them, so
// v2.21.14.sql removes them instead of letting them start to filter; the log
// is where an administrator finds out which integrations that was.
func (m migration_2_21_14) logDormantMatchers(tx *gorp.Transaction) error {
	var integrations []struct {
		ID        int    `db:"id"`
		ProjectID int    `db:"project_id"`
		Name      string `db:"name"`
		Matchers  int    `db:"matchers"`
	}
	_, err := tx.Select(&integrations, m.db.PrepareQuery(`
		select i.id, i.project_id, i.name, count(*) as matchers
		from project__integration i
		join project__integration_matcher mt on mt.integration_id = i.id
		where i.searchable = false
		group by i.id, i.project_id, i.name
		order by i.id
	`))
	if err != nil {
		return err
	}

	for _, i := range integrations {
		log.WithFields(log.Fields{
			"context":        "migration",
			"version":        "2.21.14",
			"project_id":     i.ProjectID,
			"integration_id": i.ID,
			"integration":    i.Name,
			"matchers":       i.Matchers,
		}).Warn("Removing the matchers of an integration with its own aliases: they were never checked and would start filtering its webhooks")
	}

	return nil
}

// rollbackEndpoint is an endpoint as the rollback sees it: what reaches it
// and what it starts. IntegrationCount counts active runs only (a run without
// matchers never starts), and MatcherCount the matchers that filter (not
// Always, which accepts every request).
type rollbackEndpoint struct {
	ID               int    `db:"id"`
	ProjectID        int    `db:"project_id"`
	Name             string `db:"name"`
	AliasCount       int    `db:"alias_count"`
	IntegrationCount int    `db:"integration_count"`
	MatcherCount     int    `db:"matcher_count"`
}

// needsProjectAlias reports whether the endpoint can only come back as
// project aliases with searchable integrations: the previous receiver runs
// several integrations from one URL, and checks matchers, on that path only.
// v2.21.14.err.sql applies the same rule to the data.
func (e rollbackEndpoint) needsProjectAlias() bool {
	return e.AliasCount > 0 && (e.IntegrationCount > 1 || e.MatcherCount > 0)
}

// startsNothing reports whether the endpoint has URLs and no active runs.
// Its aliases come back as project aliases, which is right only while no
// integration of the project is searchable.
func (e rollbackEndpoint) startsNothing() bool {
	return e.AliasCount > 0 && e.IntegrationCount == 0
}

func (e rollbackEndpoint) String() string {
	return fmt.Sprintf("%q (id %d)", e.Name, e.ID)
}

// PreRollback refuses a rollback that would let a URL start a job it does not
// start now. The previous schema has one set of project aliases per project,
// and each of them reaches every searchable integration of the project. So a
// project can bring back one endpoint that needs project aliases, and next to
// it no alias of an endpoint without integrations: a second such endpoint
// would be started by the URLs of the first, and the alias of an empty
// endpoint would start them all, past the endpoint's own auth.
//
// Nothing is changed before the check, and the error names what to fix. An
// alias is a bearer secret and is never part of it.
func (m migration_2_21_14) PreRollback(tx *gorp.Transaction) error {
	var endpoints []rollbackEndpoint
	_, err := tx.Select(&endpoints, m.db.PrepareQuery(`
		select
		  e.id, e.project_id, e.name,
		  (select count(*) from project__endpoint_alias a where a.endpoint_id = e.id) as alias_count,
		  (select count(*)
		   from project__integration i
		   join project__integration_group g on g.id = i.group_id
		   where g.endpoint_id = e.id
		     and exists (select 1 from project__integration_matcher m where m.integration_id = i.id)) as integration_count,
		  (select count(*)
		   from project__integration_matcher mt
		   join project__integration i on i.id = mt.integration_id
		   join project__integration_group g on g.id = i.group_id
		   where g.endpoint_id = e.id and mt.match_type <> 'always') as matcher_count
		from project__endpoint e
		order by e.project_id, e.id
	`))
	if err != nil {
		return err
	}

	type projectEndpoints struct {
		needProjectAlias []string
		startNothing     []string
	}
	projects := map[int]*projectEndpoints{}
	var projectIDs []int
	for _, e := range endpoints {
		p, ok := projects[e.ProjectID]
		if !ok {
			p = &projectEndpoints{}
			projects[e.ProjectID] = p
			projectIDs = append(projectIDs, e.ProjectID)
		}
		switch {
		case e.needsProjectAlias():
			p.needProjectAlias = append(p.needProjectAlias, e.String())
		case e.startsNothing():
			p.startNothing = append(p.startNothing, e.String())
		}
	}

	var problems []string
	for _, projectID := range projectIDs {
		p := projects[projectID]
		if len(p.needProjectAlias) > 1 {
			problems = append(problems, fmt.Sprintf(
				"project %d: endpoints %s each have several integrations with matchers or an integration with a matcher other than Always, "+
					"and the URLs of one would start the integrations of the others; leave one such endpoint",
				projectID, strings.Join(p.needProjectAlias, ", ")))
		}
		if len(p.needProjectAlias) > 0 && len(p.startNothing) > 0 {
			problems = append(problems, fmt.Sprintf(
				"project %d: the URLs of endpoints %s start nothing now and would start the integrations of endpoint %s; "+
					"delete these endpoints or their aliases",
				projectID, strings.Join(p.startNothing, ", "), p.needProjectAlias[0]))
		}
	}

	if len(problems) > 0 {
		return fmt.Errorf(
			"the endpoints do not fit the schema before 2.21.14, where every alias of a project reaches all its "+
				"integrations that share a URL or have matchers: %s", strings.Join(problems, "; "))
	}

	return nil
}
