package project

import (
	"encoding/json"
	"fmt"
	"reflect"
	"slices"
	"strings"

	"github.com/semaphoreui/semaphore/db"
	"github.com/semaphoreui/semaphore/pkg/random"
)

func findNameByID[T db.BackupEntity](ID int, items []T) (*string, error) {
	for _, o := range items {
		if o.GetID() == ID {
			name := o.GetName()
			return &name, nil
		}
	}
	return nil, fmt.Errorf("item %d does not exist", ID)
}

func findEntityByName[T db.BackupEntity](name *string, items []T) *T {
	if name == nil {
		return nil
	}
	for _, o := range items {
		if o.GetName() == *name {
			return &o
		}
	}
	return nil
}

func getSchedulesByProject(projectID int, schedules []db.Schedule) []db.Schedule {
	result := make([]db.Schedule, 0)
	for _, o := range schedules {
		if o.ProjectID == projectID {
			result = append(result, o)
		}
	}
	return result
}

func getScheduleByTemplate(templateID int, schedules []db.Schedule) *string {
	for _, o := range schedules {
		if o.TemplateID != nil && *o.TemplateID == templateID {
			return &o.CronFormat
		}
	}
	return nil
}

func getRandomName(name string) string {
	return name + " - " + random.String(10)
}

func makeUniqueNames[T any](items []T, getter func(item *T) string, setter func(item *T, name string)) {
	for i := len(items) - 1; i >= 0; i-- {
		for k, other := range items {
			if k == i {
				break
			}

			name := getter(&items[i])

			if name == getter(&other) {
				randomName := getRandomName(name)
				setter(&items[i], randomName)
				break
			}
		}
	}
}

func (b *BackupDB) makeUniqueNames() {

	makeUniqueNames(b.templates, func(item *db.Template) string {
		return item.Name
	}, func(item *db.Template, name string) {
		item.Name = name
	})

	makeUniqueNames(b.repositories, func(item *db.Repository) string {
		return item.Name
	}, func(item *db.Repository, name string) {
		item.Name = name
	})

	makeUniqueNames(b.inventories, func(item *db.Inventory) string {
		return item.Name
	}, func(item *db.Inventory, name string) {
		item.Name = name
	})

	makeUniqueNames(b.environments, func(item *db.Environment) string {
		return item.Name
	}, func(item *db.Environment, name string) {
		item.Name = name
	})

	makeUniqueNames(b.keys, func(item *db.AccessKey) string {
		return item.Name
	}, func(item *db.AccessKey, name string) {
		item.Name = name
	})

	makeUniqueNames(b.views, func(item *db.View) string {
		return item.Title
	}, func(item *db.View, name string) {
		item.Title = name
	})

	makeUniqueNames(b.endpoints, func(item *db.Endpoint) string {
		return item.Name
	}, func(item *db.Endpoint, name string) {
		item.Name = name
	})

	makeUniqueNames(b.integrationGroups, func(item *db.IntegrationGroup) string {
		return item.Name
	}, func(item *db.IntegrationGroup, name string) {
		item.Name = name
	})

	makeUniqueNames(b.integrations, func(item *db.Integration) string {
		return item.Name
	}, func(item *db.Integration, name string) {
		item.Name = name
	})

	makeUniqueNames(b.schedules, func(item *db.Schedule) string {
		return item.Name
	}, func(item *db.Schedule, name string) {
		item.Name = name
	})

	makeUniqueNames(b.runners, func(item *db.Runner) string {
		return item.Name
	}, func(item *db.Runner, name string) {
		item.Name = name
	})

	makeUniqueNames(b.workflows, func(item *db.WorkflowTemplate) string {
		return item.Name
	}, func(item *db.WorkflowTemplate, name string) {
		item.Name = name
	})

}

func (b *BackupDB) load(projectID int, store db.Store, workflowStore db.WorkflowManager) (err error) {

	b.workflowStore = workflowStore

	b.templates, err = store.GetTemplates(projectID, db.TemplateFilter{}, db.RetrieveQueryParams{})
	if err != nil {
		return
	}

	for i := range b.templates {
		var vaults []db.TemplateVault
		vaults, err = store.GetTemplateVaults(b.templates[i].ProjectID, b.templates[i].ID)
		if err != nil {
			return
		}
		b.templates[i].Vaults = vaults
	}

	b.repositories, err = store.GetRepositories(projectID, db.RetrieveQueryParams{})
	if err != nil {
		return
	}

	b.hostConfigs, err = store.GetHostConfigs(projectID, db.RetrieveQueryParams{})
	if err != nil {
		return
	}

	b.executionEnvironments, err = store.GetExecutionEnvironments(projectID)
	if err != nil {
		return
	}

	b.keys, err = store.GetAccessKeys(projectID, db.GetAccessKeyOptions{IgnoreOwner: true}, db.RetrieveQueryParams{})
	if err != nil {
		return
	}

	// Task-bound survey-secret keys are ephemeral internals of a single task
	// run; they don't belong in a project backup.
	filteredKeys := make([]db.AccessKey, 0, len(b.keys))
	for _, k := range b.keys {
		if k.Owner == db.AccessKeyTaskSecret {
			continue
		}
		filteredKeys = append(filteredKeys, k)
	}
	b.keys = filteredKeys

	b.views, err = store.GetViews(projectID, nil)
	if err != nil {
		return
	}

	// One state: an inventory created and attached between two reads would be
	// attached to a template here and missing from the inventories
	inventories, err := store.GetInventoriesWithAttachments(projectID)
	if err != nil {
		return
	}
	b.inventories, b.templateInventories = inventories.Inventories, inventories.Attachments

	b.inventoryHosts = make(map[int][]db.InventoryHost)
	b.inventoryGroups = make(map[int][]db.InventoryGroup)
	b.inventorySources = make(map[int][]db.InventorySource)
	for _, inv := range b.inventories {
		if inv.Type != db.InventoryManaged {
			continue
		}
		// A sync between separate reads would leave a host without its owner or its group
		var content db.InventoryContent
		content, err = store.GetInventoryContent(projectID, inv.ID)
		if err != nil {
			return
		}
		groups := make(map[int][]int)
		for _, member := range content.Members {
			groups[member.HostID] = append(groups[member.HostID], member.GroupID)
		}
		for i, host := range content.Hosts {
			content.Hosts[i].Groups = groups[host.ID]
		}
		slices.SortFunc(content.Hosts, func(a, b db.InventoryHost) int { return strings.Compare(a.Name, b.Name) })
		slices.SortFunc(content.Groups, func(a, b db.InventoryGroup) int { return strings.Compare(a.Name, b.Name) })
		// The restore numbers the sources again in the order of their ids, a task prefers the variables of the lower number
		b.inventoryHosts[inv.ID], b.inventoryGroups[inv.ID], b.inventorySources[inv.ID] = content.Hosts, content.Groups, content.Sources
	}

	b.environments, err = store.GetEnvironments(projectID, db.RetrieveQueryParams{})
	if err != nil {
		return
	}

	schedules, err := store.GetProjectSchedules(projectID, true, true)
	if err != nil {
		return
	}

	for _, s := range schedules {
		b.schedules = append(b.schedules, s.Schedule)
	}

	b.secretStorages, err = store.GetSecretStorages(projectID)
	if err != nil {
		return
	}

	b.roles, err = store.GetProjectRoles(projectID)
	if err != nil {
		return
	}

	b.meta, err = store.GetProject(projectID)
	if err != nil {
		return
	}

	b.endpoints, err = store.GetEndpoints(projectID, db.RetrieveQueryParams{})
	if err != nil {
		return
	}

	b.endpointAliases = make(map[int][]db.EndpointAlias)
	for _, o := range b.endpoints {
		b.endpointAliases[o.ID], err = store.GetEndpointAliases(projectID, o.ID)
		if err != nil {
			return
		}
	}

	b.integrationGroups, err = store.GetIntegrationGroups(projectID, db.RetrieveQueryParams{})
	if err != nil {
		return
	}

	b.integrations, err = store.GetIntegrations(projectID, db.RetrieveQueryParams{}, true)
	if err != nil {
		return
	}

	b.integrationMatchers = make(map[int][]db.IntegrationMatcher)
	b.integrationExtractValues = make(map[int][]db.IntegrationExtractValue)
	for _, o := range b.integrations {
		b.integrationMatchers[o.ID], err = store.GetIntegrationMatchers(projectID, db.RetrieveQueryParams{}, o.ID)
		if err != nil {
			return
		}
		b.integrationExtractValues[o.ID], err = store.GetIntegrationExtractValues(projectID, db.RetrieveQueryParams{}, o.ID)
		if err != nil {
			return
		}
	}

	b.templateRoles = make(map[int][]db.TemplateRolePerm)
	for _, t := range b.templates {
		b.templateRoles[t.ID], err = store.GetTemplateRoles(projectID, t.ID)
		if err != nil {
			return
		}
	}

	b.runners, err = store.GetRunners(projectID, false, db.RunnerFilterIgnoreTags, nil)
	if err != nil {
		return
	}

	b.workflows, err = workflowStore.GetWorkflowTemplates(projectID, nil, db.RetrieveQueryParams{})
	if err != nil {
		return
	}
	b.workflowRoles = make(map[int][]db.WorkflowRolePerm)
	for _, w := range b.workflows {
		b.workflowRoles[w.ID], err = store.GetWorkflowRoles(projectID, w.ID)
		if err != nil {
			return
		}
	}

	b.makeUniqueNames()

	return
}

func (b *BackupDB) format() (*BackupFormat, error) {

	roles := make([]BackupRole, len(b.roles))
	for i, r := range b.roles {
		roles[i] = BackupRole{
			r,
		}
	}

	schedules := make([]BackupSchedule, 0, len(b.schedules))
	for _, o := range b.schedules {

		// The target is stored by name. A schedule whose target is not in the
		// backup (a workflow in a build without workflows) is left out rather
		// than written as an entry nothing can restore.
		var tplName, workflowName *string
		switch {
		case o.TemplateID != nil:
			tplName, _ = findNameByID[db.Template](*o.TemplateID, b.templates)
		case o.WorkflowID != nil:
			workflowName, _ = findNameByID[db.WorkflowTemplate](*o.WorkflowID, b.workflows)
		}
		if tplName == nil && workflowName == nil {
			continue
		}

		var repoName *string
		if o.RepositoryID != nil {
			repoName, _ = findNameByID[db.Repository](*o.RepositoryID, b.repositories)
		}

		schedule := BackupSchedule{
			Schedule:            o,
			Template:            tplName,
			Workflow:            workflowName,
			CheckableRepository: repoName,
		}

		if o.TaskParams != nil && o.TaskParams.InventoryID != nil {
			schedule.TaskParams.InventoryName, _ = findNameByID[db.Inventory](*o.TaskParams.InventoryID, b.inventories)
		}

		schedules = append(schedules, schedule)
	}

	keys := make([]BackupAccessKey, len(b.keys))
	for i, o := range b.keys {
		keys[i] = BackupAccessKey{
			AccessKey: o,
		}
	}

	secretStorages := make([]BackupSecretStorage, len(b.secretStorages))
	for i, o := range b.secretStorages {
		secretStorages[i] = BackupSecretStorage{
			SecretStorage: o,
		}

		for k := range keys {
			if keys[k].StorageID != nil && *keys[k].StorageID == o.ID {
				keys[k].Storage = &o.Name
			}
			if keys[k].SourceStorageID != nil && *keys[k].SourceStorageID == o.ID {
				keys[k].SourceStorage = &o.Name
			}
		}
	}

	environments := make([]BackupEnvironment, len(b.environments))
	for i, o := range b.environments {
		environments[i] = BackupEnvironment{
			o,
		}
	}

	inventories := make([]BackupInventory, len(b.inventories))
	for i, o := range b.inventories {
		var SSHKey *string = nil
		if o.SSHKeyID != nil {
			SSHKey, _ = findNameByID[db.AccessKey](*o.SSHKeyID, b.keys)
		}
		var BecomeKey *string = nil
		if o.BecomeKeyID != nil {
			BecomeKey, _ = findNameByID[db.AccessKey](*o.BecomeKeyID, b.keys)
		}
		var sources []BackupInventorySource
		sourceNames := make(map[int]*string)
		for _, src := range b.inventorySources[o.ID] {
			var repository *string
			if src.RepositoryID != nil {
				repository, _ = findNameByID[db.Repository](*src.RepositoryID, b.repositories)
			}
			var key *string
			if src.KeyID != nil {
				key, _ = findNameByID[db.AccessKey](*src.KeyID, b.keys)
			}
			sources = append(sources, BackupInventorySource{Name: src.Name, Type: src.Type, Repository: repository, Key: key, Params: src.Params, Variables: src.Variables, SyncEnabled: src.SyncEnabled, SyncInterval: src.SyncInterval})
			sourceNames[src.ID] = &src.Name
		}
		var hosts []BackupInventoryHost
		groupHosts := make(map[int][]string)
		for _, h := range b.inventoryHosts[o.ID] {
			var source *string
			if h.SourceID != nil {
				source = sourceNames[*h.SourceID]
			}
			hosts = append(hosts, BackupInventoryHost{Name: h.Name, Description: h.Description, Enabled: h.Enabled, Variables: h.Variables, Source: source})
			for _, g := range h.Groups {
				groupHosts[g] = append(groupHosts[g], h.Name)
			}
		}
		groupNames := make(map[int]string)
		for _, g := range b.inventoryGroups[o.ID] {
			groupNames[g.ID] = g.Name
		}
		var groups []BackupInventoryGroup
		for _, g := range b.inventoryGroups[o.ID] {
			var children []string
			for _, c := range g.Children {
				// A child created after the groups were read has no name here
				if name, ok := groupNames[c]; ok {
					children = append(children, name)
				}
			}
			var source *string
			if g.SourceID != nil {
				source = sourceNames[*g.SourceID]
			}
			groups = append(groups, BackupInventoryGroup{Name: g.Name, Description: g.Description, Variables: g.Variables, Hosts: groupHosts[g.ID], Children: children, Source: source})
		}
		inventories[i] = BackupInventory{
			Inventory: o,
			SSHKey:    SSHKey,
			BecomeKey: BecomeKey,
			Sources:   sources,
			Hosts:     hosts,
			Groups:    groups,
		}
	}

	views := make([]BackupView, len(b.views))
	for i, o := range b.views {
		views[i] = BackupView{
			o,
		}
	}

	repositories := make([]BackupRepository, len(b.repositories))
	for i, o := range b.repositories {
		SSHKey, _ := findNameByID[db.AccessKey](o.SSHKeyID, b.keys)
		repositories[i] = BackupRepository{
			Repository: o,
			SSHKey:     SSHKey,
		}
	}

	hostConfigs := make([]BackupHostConfig, len(b.hostConfigs))
	for i, o := range b.hostConfigs {
		SSHKey, _ := findNameByID[db.AccessKey](o.SSHKeyID, b.keys)
		hostConfigs[i] = BackupHostConfig{
			HostConfig: o,
			SSHKey:     SSHKey,
		}
	}

	executionEnvironments := make([]BackupExecutionEnvironment, len(b.executionEnvironments))
	for i, o := range b.executionEnvironments {
		var registryKey *string
		if o.RegistryKeyID != nil {
			registryKey, _ = findNameByID[db.AccessKey](*o.RegistryKeyID, b.keys)
		}
		executionEnvironments[i] = BackupExecutionEnvironment{
			ExecutionEnvironment: o,
			RegistryKey:          registryKey,
		}
	}

	var defaultExecutionEnvironment *string
	if b.meta.DefaultExecutionEnvironmentID != nil {
		var err error
		defaultExecutionEnvironment, err = findNameByID[db.ExecutionEnvironment](*b.meta.DefaultExecutionEnvironmentID, b.executionEnvironments)
		if err != nil {
			return nil, fmt.Errorf("default execution environment: %w", err)
		}
	}

	templates := make([]BackupTemplate, len(b.templates))
	for i, o := range b.templates {
		var View *string = nil
		if o.ViewID != nil {
			View, _ = findNameByID[db.View](*o.ViewID, b.views)
		}
		var vaults []BackupTemplateVault = nil
		for _, vault := range o.Vaults {
			var vaultKey *string = nil
			if vault.VaultKeyID != nil {
				vaultKey, _ = findNameByID[db.AccessKey](*vault.VaultKeyID, b.keys)
			}
			vaults = append(vaults, BackupTemplateVault{
				TemplateVault: vault,
				VaultKey:      vaultKey,
			})

		}
		var Environments []string
		for _, envID := range o.EnvironmentIDs {
			name, _ := findNameByID[db.Environment](envID, b.environments)
			if name != nil {
				Environments = append(Environments, *name)
			}
		}
		var BuildTemplate *string = nil
		if o.BuildTemplateID != nil {
			BuildTemplate, _ = findNameByID[db.Template](*o.BuildTemplateID, b.templates)
		}
		Repository, _ := findNameByID[db.Repository](o.RepositoryID, b.repositories)

		var Inventory *string = nil
		if o.InventoryID != nil {
			Inventory, _ = findNameByID[db.Inventory](*o.InventoryID, b.inventories)
		}

		var attachedInventories []string
		for _, inventoryID := range b.templateInventories[o.ID] {
			// The links are read with the inventories, so each has a name; one without is left out, not written as a blank
			if name, _ := findNameByID[db.Inventory](inventoryID, b.inventories); name != nil {
				attachedInventories = append(attachedInventories, *name)
			}
		}
		slices.Sort(attachedInventories)

		// The tables are read one after another. Without the name the restored template would
		// run on the host, so a backup that misses it is not written.
		var executionEnvironment *string
		if o.ExecutionEnvironmentID != nil {
			var err error
			executionEnvironment, err = findNameByID[db.ExecutionEnvironment](*o.ExecutionEnvironmentID, b.executionEnvironments)
			if err != nil {
				return nil, fmt.Errorf("execution environment of template %q: %w", o.Name, err)
			}
		}

		if o.SurveyVarsJSON != nil {
			surveyVars := make([]db.SurveyVar, 0)
			err := json.Unmarshal([]byte(*o.SurveyVarsJSON), &surveyVars)
			if err != nil {
				return nil, err
			}
			o.SurveyVars = surveyVars
		}

		var roles []BackupTemplateRole
		for _, r := range b.templateRoles[o.ID] {
			roles = append(roles, BackupTemplateRole{Slug: r.RoleSlug, Permissions: r.Permissions})
		}

		templates[i] = BackupTemplate{
			Template:      o,
			View:          View,
			Repository:    *Repository,
			Inventory:     Inventory,
			Inventories:   attachedInventories,
			Environments:  Environments,
			BuildTemplate: BuildTemplate,
			Vaults:        vaults,
			Roles:         roles,

			ExecutionEnvironment: executionEnvironment,
		}
	}

	endpoints := make([]BackupEndpoint, 0, len(b.endpoints))
	for _, o := range b.endpoints {
		aliases := make([]string, 0, len(b.endpointAliases[o.ID]))
		for _, a := range b.endpointAliases[o.ID] {
			aliases = append(aliases, a.Alias)
		}

		var keyName *string
		if o.AuthSecretID != nil {
			keyName, _ = findNameByID[db.AccessKey](*o.AuthSecretID, b.keys)
		}

		endpoints = append(endpoints, BackupEndpoint{Endpoint: o, Aliases: aliases, AuthSecretName: keyName})
	}

	// The tables are read in separate queries, so a group may name an endpoint
	// the backup did not read. Such a group is left out, and with it its
	// integrations: a backup never names a group it does not contain.
	integrationGroups := make([]BackupIntegrationGroup, 0, len(b.integrationGroups))
	writtenGroups := make(map[int]bool, len(b.integrationGroups))
	for _, o := range b.integrationGroups {
		endpointName, _ := findNameByID[db.Endpoint](o.EndpointID, b.endpoints)
		if endpointName == nil {
			continue
		}
		writtenGroups[o.ID] = true

		var keyName *string
		if o.AuthSecretID != nil {
			keyName, _ = findNameByID[db.AccessKey](*o.AuthSecretID, b.keys)
		}

		integrationGroups = append(integrationGroups, BackupIntegrationGroup{IntegrationGroup: o, Endpoint: *endpointName, AuthSecretName: keyName})
	}

	integrations := make([]BackupIntegration, 0, len(b.integrations))
	for _, o := range b.integrations {
		if !writtenGroups[o.GroupID] {
			continue
		}
		groupName, _ := findNameByID[db.IntegrationGroup](o.GroupID, b.integrationGroups)

		// The target is stored by name. An integration whose target is not in
		// the backup (a workflow in a build without workflows) is left out
		// rather than written as an entry nothing can restore.
		var tplName, workflowName *string
		switch {
		case o.TemplateID != nil:
			tplName, _ = findNameByID[db.Template](*o.TemplateID, b.templates)
		case o.WorkflowID != nil:
			workflowName, _ = findNameByID[db.WorkflowTemplate](*o.WorkflowID, b.workflows)
		}
		if tplName == nil && workflowName == nil {
			continue
		}

		integration := BackupIntegration{
			Integration:   o,
			Group:         groupName,
			Matchers:      b.integrationMatchers[o.ID],
			ExtractValues: b.integrationExtractValues[o.ID],
			Template:      tplName,
			Workflow:      workflowName,
		}

		if o.TaskParams != nil && o.TaskParams.InventoryID != nil {
			integration.TaskParams.InventoryName, _ = findNameByID[db.Inventory](*o.TaskParams.InventoryID, b.inventories)
		}

		integrations = append(integrations, integration)
	}

	runners := make([]BackupRunner, len(b.runners))
	for i, o := range b.runners {
		runners[i] = BackupRunner{
			Runner: o,
		}
	}

	workflows := make([]BackupWorkflow, len(b.workflows))
	for i, o := range b.workflows {
		nodes := make([]BackupWorkflowNode, len(o.Nodes))
		for j, n := range o.Nodes {
			node := BackupWorkflowNode{
				WorkflowNode: n,
			}
			if n.TemplateID != 0 {
				node.Template, _ = findNameByID[db.Template](n.TemplateID, b.templates)
			}
			if n.InventoryID != nil {
				node.Inventory, _ = findNameByID[db.Inventory](*n.InventoryID, b.inventories)
			}
			if n.TaskParams != nil && n.TaskParams.InventoryID != nil {
				node.TaskParams.InventoryName, _ = findNameByID[db.Inventory](*n.TaskParams.InventoryID, b.inventories)
			}
			nodes[j] = node
		}
		var roles []BackupWorkflowRole
		for _, r := range b.workflowRoles[o.ID] {
			roles = append(roles, BackupWorkflowRole{Slug: r.RoleSlug, Permissions: r.Permissions})
		}

		workflows[i] = BackupWorkflow{
			WorkflowTemplate: o,
			Nodes:            nodes,
			Roles:            roles,
		}
	}

	return &BackupFormat{
		Version: BackupFormatVersion,
		Meta: BackupMeta{
			Project:                     b.meta,
			DefaultExecutionEnvironment: defaultExecutionEnvironment,
		},
		ExecutionEnvironments: executionEnvironments,
		Inventories:           inventories,
		Environments:          environments,
		Views:                 views,
		Repositories:          repositories,
		HostConfigs:           hostConfigs,
		Keys:                  keys,
		Templates:             templates,
		Endpoints:             endpoints,
		IntegrationGroups:     integrationGroups,
		Integration:           integrations,
		Schedules:             schedules,
		SecretStorages:        secretStorages,
		Roles:                 roles,
		Runners:               runners,
		Workflows:             workflows,
	}, nil
}

func GetBackup(projectID int, store db.Store, workflowStore db.WorkflowManager) (*BackupFormat, error) {
	backup := BackupDB{}
	if err := backup.load(projectID, store, workflowStore); err != nil {
		return nil, err
	}
	return backup.format()
}

func (b *BackupFormat) Marshal() (res string, err error) {
	data, err := marshalValue(reflect.ValueOf(b))
	if err != nil {
		return
	}

	bytes, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return
	}

	res = string(bytes)

	return
}

func (b *BackupFormat) Unmarshal(res string) (err error) {
	// Parse the JSON data into a map
	var jsonData any
	if err = json.Unmarshal([]byte(res), &jsonData); err != nil {
		return
	}

	// Start the recursive unmarshaling process
	err = unmarshalValueWithBackupTags(jsonData, reflect.ValueOf(b))
	return
}
