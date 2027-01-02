package export

import (
	"errors"
	"fmt"
	"strconv"

	"github.com/semaphoreui/semaphore/db"
)

const (
	User                    = "User"
	Project                 = "Project"
	AccessKey               = "AccessKey"
	Environment             = "Environment"
	Template                = "Template"
	TemplateVault           = "TemplateVault"
	TemplateRole            = "TemplateRole"
	SecretStorage           = "SecretStorage"
	Inventory               = "Inventory"
	InventoryHost           = "InventoryHost"
	InventoryGroup          = "InventoryGroup"
	InventorySource         = "InventorySource"
	Repository              = "Repository"
	HostConfig              = "HostConfig"
	ExecutionEnvironment    = "ExecutionEnvironment"
	View                    = "View"
	Role                    = "Role"
	RoleMapping             = "RoleMapping"
	TaskParams              = "TaskParams"
	Integration             = "Integration"
	Endpoint                = "Endpoint"
	EndpointAlias           = "EndpointAlias"
	IntegrationGroup        = "IntegrationGroup"
	IntegrationExtractValue = "IntegrationExtractValue"
	IntegrationMatcher      = "IntegrationMatcher"
	IntegrationCall         = "IntegrationCall"
	Schedule                = "Schedule"
	Task                    = "Task"
	TaskStage               = "TaskStage"
	TaskStageResult         = "TaskStageResult"
	TaskOutput              = "TaskOutput"
	TaskAnsibleHost         = "TaskAnsibleHost"
	ProjectUser             = "ProjectUser"
	Option                  = "Option"
	Event                   = "Event"
	Runner                  = "Runner"
)

type EntityKey = string

func NewKeyFromInt(key int) EntityKey {
	return strconv.Itoa(key)
}

type KeyMapper interface {
	getNewKey(name string, scope string, oldKey EntityKey) (EntityKey, error)

	getNewKeyInt(name string, scope string, oldKey int) (int, error)

	getNewKeyIntRef(name string, scope string, oldKey *int, errHandler ErrorHandler) (*int, error)

	mapKeys(name string, scope string, oldKey EntityKey, newKey EntityKey) error

	//mapIntKeys(name string, scope string, oldKey int, newKey int) error

	ignoreKeyNotFound() bool
}

type DataExporter interface {
	KeyMapper

	getTypeExporter(name string) TypeExporter

	getLoadedKeys(name string, scope string) ([]EntityKey, error)

	getLoadedKeysInt(name string, scope string) ([]int, error)
}

type Progress interface {
	update(progress float32, count int64)
}

type ErrorHandler interface {
	onError(err string)
}

type TypeExporter interface {
	load(store db.Store, exporter DataExporter, progress Progress) error

	restore(store db.Store, exporter DataExporter, progress Progress) error

	getLoadedKeys(scope string) ([]EntityKey, error)

	getLoadedValues(scope string) ([]EntityType, error)

	getName() string

	exportDependsOn() []string

	importDependsOn() []string

	getErrors() []string

	clear()

	setUniqueKeys(uniqueKeys bool)
}

var KeyNotFound = -1
var GlobalScope = ""

type EntityType interface {
	GetDbKey() EntityKey
}

type TypeKeyMapper struct {
	Keys                 map[string]map[string]map[EntityKey]EntityKey
	IgnoreKeyNotFoundErr bool
}

func (d *TypeKeyMapper) getNewKeyInt(name string, scope string, oldKey int) (int, error) {
	key, err := d.getNewKey(name, scope, NewKeyFromInt(oldKey))

	if err != nil {
		return KeyNotFound, err
	}

	newKey, err := strconv.Atoi(key)
	if err != nil {
		return KeyNotFound, err
	}

	return newKey, nil
}

func (d *TypeKeyMapper) getNewKeyIntRef(name string, scope string, oldKey *int, errHandler ErrorHandler) (*int, error) {
	if oldKey == nil {
		return nil, nil
	}

	key, err := d.getNewKey(name, scope, NewKeyFromInt(*oldKey))

	if err != nil {
		if d.ignoreKeyNotFound() {
			errHandler.onError(err.Error())
			return nil, nil
		}
		return nil, err
	}

	newKey, err := strconv.Atoi(key)
	if err != nil {
		return nil, err
	}

	return &newKey, nil
}

func (d *TypeKeyMapper) getNewKey(name string, scope string, oldKey EntityKey) (EntityKey, error) {
	newKey, ok := d.Keys[name][scope][oldKey]
	if !ok {
		msg := fmt.Sprintf("%s key %s not found", name, oldKey)
		return "", errors.New(msg)
	}

	return newKey, nil
}

func (d *TypeKeyMapper) mapKeys(name string, scope string, oldKey EntityKey, newKey EntityKey) error {
	_, ok := d.Keys[name]
	if !ok {
		d.Keys[name] = make(map[string]map[EntityKey]EntityKey)
	}

	_, ok = d.Keys[name][scope]
	if !ok {
		d.Keys[name][scope] = make(map[EntityKey]EntityKey)
	}

	d.Keys[name][scope][oldKey] = newKey
	return nil
}

//func (d *TypeKeyMapper) mapIntKeys(name string, scope string, oldKey int, newKey int) error {
//	newStrKey := strconv.Itoa(newKey)
//	oldStrKey := strconv.Itoa(oldKey)
//	return d.mapKeys(name, scope, oldStrKey, newStrKey)
//}

func (d *TypeKeyMapper) ignoreKeyNotFound() bool {
	return d.IgnoreKeyNotFoundErr
}

type EntityObject[T EntityType] struct {
	value T
	scope string
}

type ValueExporter[T EntityType] interface {
	restoreValue(val EntityObject[T], store db.Store, exporter DataExporter) (err error)

	getName() string
}

type ValueMap[T EntityType] struct {
	values      []EntityObject[T]
	keyScopeMap map[string]bool
	errs        []string
	uniqueKeys  bool
}

func (t *ValueMap[T]) getLoadedKeys(scope string) ([]EntityKey, error) {

	if t.values == nil {
		return nil, fmt.Errorf("values not loaded")
	}

	keys := make([]EntityKey, 0, len(t.values))
	for _, v := range t.values {
		if v.scope == scope {
			keys = append(keys, v.value.GetDbKey())
		}
	}

	return keys, nil
}

func (t *ValueMap[T]) getLoadedKeysInt(scope string) ([]int, error) {
	keys, err := t.getLoadedKeys(scope)
	if err != nil {
		return nil, err
	}
	keysInt := make([]int, 0)
	for _, k := range keys {
		intKey, err := strconv.Atoi(k)
		if err != nil {
			return nil, err
		}
		keysInt = append(keysInt, intKey)
	}
	return keysInt, nil
}

func (t *ValueMap[T]) getLoadedValues(scope string) ([]EntityType, error) {
	keys := make([]EntityType, 0)
	for _, v := range t.values {
		if v.scope == scope {
			keys = append(keys, v.value)
		}
	}
	return keys, nil
}

func (t *ValueMap[T]) appendValues(values []T, scope string) error {
	return t.appendValuesAndCheck(values, scope, t.uniqueKeys)
}

func (t *ValueMap[T]) appendValuesAndCheck(values []T, scope string, checkDuplicates bool) error {
	if t.values == nil {
		t.keyScopeMap = make(map[string]bool)
		t.values = make([]EntityObject[T], 0)
	}
	for _, v := range values {
		if checkDuplicates {
			// A scope is a project id or empty, so the slash keeps 1 and 23 apart from 12 and 3
			key := scope + "/" + v.GetDbKey()
			if t.keyScopeMap[key] {
				return fmt.Errorf("duplicate key %s", v.GetDbKey())
			}
			t.keyScopeMap[key] = true
		}
		t.values = append(t.values, EntityObject[T]{value: v, scope: scope})
	}
	return nil
}

func (t *ValueMap[T]) exportDependsOn() []string {
	return []string{}
}

func (t *ValueMap[T]) importDependsOn() []string {
	return []string{}
}

func (t *ValueMap[T]) onError(err string) {
	if t.errs == nil {
		t.errs = []string{err}
	} else {
		t.errs = append(t.errs, err)
	}
}

func (t *ValueMap[T]) getErrors() []string {
	return t.errs
}

func (t *ValueMap[T]) clear() {
	t.keyScopeMap = nil
	t.values = nil
	t.errs = nil
}

func (t *ValueMap[T]) setUniqueKeys(uniqueKeys bool) {
	t.uniqueKeys = uniqueKeys
}

func (t *ValueMap[T]) restoreValues(store db.Store, exporter DataExporter, progress Progress, valueExporter ValueExporter[T]) (err error) {

	size := len(t.values)

	for index, val := range t.values {
		progress.update(float32(index)/float32(size), int64(index)+1)

		err := valueExporter.restoreValue(val, store, exporter)
		if err != nil {
			t.onError(fmt.Sprintf("Unable to restore %s: %s", valueExporter.getName(), err.Error()))
			continue
		}
	}

	return nil
}

type ExporterChain struct {
	exporters map[string]TypeExporter
	KeyMapper
}

func (p *ExporterChain) getTypeExporter(name string) TypeExporter {
	return p.exporters[name]
}

func (p *ExporterChain) getLoadedKeys(name string, scope string) ([]EntityKey, error) {
	exporter, ok := p.exporters[name]
	if !ok {
		return nil, fmt.Errorf("type %s not found", name)
	}

	return exporter.getLoadedKeys(scope)
}

func (p *ExporterChain) getLoadedKeysInt(name string, scope string) ([]int, error) {
	exporter, ok := p.exporters[name]
	if !ok {
		return nil, fmt.Errorf("type %s not found", name)
	}

	keys, err := exporter.getLoadedKeys(scope)
	if err != nil {
		return nil, err
	}

	out := make([]int, len(keys))
	for i, v := range keys {
		n, err := strconv.Atoi(v)

		if err != nil {
			return nil, err
		}
		out[i] = n
	}
	return out, nil
}

func getSortedKeys(exporters map[string]TypeExporter, dependsOn func(t TypeExporter) []string) ([]string, error) {
	var sorted []string
	visited := make(map[string]bool)
	visiting := make(map[string]bool)

	var visit func(name string) error
	visit = func(name string) error {
		if visiting[name] {
			return fmt.Errorf("cyclic dependency detected involving %s", name)
		}
		if visited[name] {
			return nil
		}

		visiting[name] = true

		if exporter, ok := exporters[name]; ok {

			order := dependsOn(exporter)

			for _, dep := range order {
				if _, exists := exporters[dep]; exists {
					if err := visit(dep); err != nil {
						return err
					}
				}
			}
		}

		visiting[name] = false
		visited[name] = true
		sorted = append(sorted, name)
		return nil
	}

	for name := range exporters {
		if err := visit(name); err != nil {
			return nil, err
		}
	}

	return sorted, nil
}

func getUniqueKeys(exporters map[string]TypeExporter) map[string]bool {
	uniqueKeys := make(map[string]bool)
	for _, e := range exporters {
		for _, dep := range e.importDependsOn() {
			uniqueKeys[dep] = true
		}
	}
	return uniqueKeys
}

func InitProjectExporters(mapper KeyMapper, skipTaskOutput bool, mergeExistingUsers bool) *ExporterChain {

	contents := &inventoryContents{byInventory: map[int]db.InventoryContent{}}

	exporters := map[string]TypeExporter{
		User:                    &UserExporter{MergeExisting: mergeExistingUsers},
		Project:                 &ProjectExporter{},
		Template:                &TemplateExporter{},
		TemplateVault:           &TemplateVaultExporter{},
		TemplateRole:            &TemplateRoleExporter{},
		AccessKey:               &AccessKeyExporter{},
		Environment:             &EnvironmentExporter{},
		Repository:              &RepositoryExporter{},
		HostConfig:              &HostConfigExporter{},
		ExecutionEnvironment:    &ExecutionEnvironmentExporter{},
		SecretStorage:           &SecretStorageExporter{},
		Inventory:               &InventoryExporter{},
		InventoryHost:           &InventoryHostExporter{contents: contents},
		InventoryGroup:          &InventoryGroupExporter{contents: contents},
		InventorySource:         &InventorySourceExporter{contents: contents},
		View:                    &ViewExporter{},
		Role:                    &RoleExporter{},
		RoleMapping:             &RoleMappingExporter{},
		Schedule:                &ScheduleExporter{},
		ProjectUser:             &ProjectUserExporter{},
		Endpoint:                &EndpointExporter{},
		EndpointAlias:           &EndpointAliasExporter{},
		IntegrationGroup:        &IntegrationGroupExporter{},
		Integration:             &IntegrationExporter{},
		IntegrationExtractValue: &IntegrationExtractValueExporter{},
		IntegrationMatcher:      &IntegrationMatcherExporter{},
		IntegrationCall:         &IntegrationCallExporter{},
		Task:                    &TaskExporter{},
		TaskAnsibleHost:         &TaskAnsibleHostExporter{},
		//TaskStage:               &TaskStageExporter{},
		Option: &OptionExporter{},
		Event:  &EventExporter{},
		Runner: &RunnerExporter{},
	}

	if !skipTaskOutput {
		exporters[TaskOutput] = &TaskOutputExporter{}
	}

	uniqueKeys := getUniqueKeys(exporters)

	for _, e := range exporters {
		e.setUniqueKeys(uniqueKeys[e.getName()])
	}

	return &ExporterChain{exporters: exporters, KeyMapper: mapper}
}

func NewKeyMapper() *TypeKeyMapper {
	return &TypeKeyMapper{Keys: make(map[string]map[string]map[EntityKey]EntityKey), IgnoreKeyNotFoundErr: true}
}

type ProgressBar struct {
	progress float32
	printer  func(float32, int64)
	count    int64
}

func (p *ProgressBar) update(progress float32, count int64) {
	if progress-p.progress > 0.01 {
		p.updateForce(progress, count)
	}
}

func (p *ProgressBar) updateForce(progress float32, count int64) {
	p.printer(progress, count)
	p.progress = progress
	p.count = count
}

func (p *ExporterChain) Load(store db.Store) (err error) {

	keys, err := getSortedKeys(p.exporters, func(t TypeExporter) []string {
		return t.exportDependsOn()
	})

	if err != nil {
		return
	}

	for _, name := range keys {
		progress := &ProgressBar{printer: func(progress float32, count int64) {
			strLen := len(name)
			spaces := fmt.Sprintf("%*s", 45-strLen, " ")

			fmt.Printf("\rExporting %s%s %d%%", name, spaces, int(progress*100))
		}, progress: 0}

		progress.updateForce(0, 0)
		exporter := p.exporters[name]
		err = exporter.load(store, p, progress)
		if err != nil {
			fmt.Println()
			return fmt.Errorf("failed to export %s: %s", name, err.Error())
		}
		progress.updateForce(1, progress.count)
		fmt.Println()
	}
	return
}

func (p *ExporterChain) Restore(store db.Store, errLogSize int) error {
	keys, err := getSortedKeys(p.exporters, func(t TypeExporter) []string {
		return t.importDependsOn()
	})
	if err != nil {
		return err
	}

	for _, name := range keys {

		progress := &ProgressBar{printer: func(progress float32, count int64) {
			strLen := len(name)
			if progress == 1 {
				spaces := fmt.Sprintf("%*s", 50-strLen-len(strconv.FormatInt(count, 10)), " ")
				fmt.Printf("\rImported %s%s %d", name, spaces, count)
			} else {
				spaces := fmt.Sprintf("%*s", 45-strLen, " ")
				fmt.Printf("\rImporting %s%s %d%%", name, spaces, int(progress*100))
			}
		}, progress: 0}

		progress.updateForce(0, 0)
		exporter := p.exporters[name]
		err := exporter.restore(store, p, progress)
		if err != nil {
			fmt.Println()
			return fmt.Errorf("failed to import %s: %s", name, err.Error())
		}
		progress.updateForce(1, progress.count)
		fmt.Println()

		errCount := len(exporter.getErrors())
		if errCount > 0 {
			fmt.Printf("    Errors: %d\n", errCount)

			if errLogSize > 0 {
				for i, err := range exporter.getErrors() {
					if i > errLogSize {
						break
					}
					fmt.Println("      ", err)
				}
			}
		}
		exporter.clear()
	}

	return nil
}
