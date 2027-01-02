package db

import (
	"strconv"
)

func NewKeyFromInt(key int) string {
	return strconv.Itoa(key)
}

func (e TemplateVault) GetDbKey() string {
	return NewKeyFromInt(e.ID)
}

func (e Task) GetDbKey() string {
	return NewKeyFromInt(e.ID)
}

func (e Integration) GetDbKey() string {
	return NewKeyFromInt(e.ID)
}

func (e Project) GetDbKey() string {
	return NewKeyFromInt(e.ID)
}
func (e User) GetDbKey() string {
	return NewKeyFromInt(e.ID)
}
func (e Template) GetDbKey() string {
	return NewKeyFromInt(e.ID)
}

func (e Environment) GetDbKey() string {
	return NewKeyFromInt(e.ID)
}

func (e Repository) GetDbKey() string {
	return NewKeyFromInt(e.ID)
}

func (e SecretStorage) GetDbKey() string {
	return NewKeyFromInt(e.ID)
}

func (key AccessKey) GetDbKey() string {
	return NewKeyFromInt(key.ID)
}

func (e Inventory) GetDbKey() string {
	return NewKeyFromInt(e.ID)
}

func (e InventoryHost) GetDbKey() string {
	return NewKeyFromInt(e.ID)
}

func (e InventoryGroup) GetDbKey() string {
	return NewKeyFromInt(e.ID)
}

func (e InventorySource) GetDbKey() string {
	return NewKeyFromInt(e.ID)
}

func (e HostConfig) GetDbKey() string {
	return NewKeyFromInt(e.ID)
}

func (e Role) GetDbKey() string {
	return NewKeyFromInt(e.ID)
}

func (e View) GetDbKey() string {
	return NewKeyFromInt(e.ID)
}

func (e Endpoint) GetDbKey() string {
	return NewKeyFromInt(e.ID)
}

func (e EndpointAlias) GetDbKey() string {
	return NewKeyFromInt(e.ID)
}

func (e IntegrationGroup) GetDbKey() string {
	return NewKeyFromInt(e.ID)
}

func (e IntegrationCall) GetDbKey() string {
	return NewKeyFromInt(e.ID)
}

func (e IntegrationExtractValue) GetDbKey() string {
	return NewKeyFromInt(e.ID)
}

func (e IntegrationMatcher) GetDbKey() string {
	return NewKeyFromInt(e.ID)
}

func (e Schedule) GetDbKey() string {
	return NewKeyFromInt(e.ID)
}

func (e TaskStage) GetDbKey() string {
	return NewKeyFromInt(e.ID)
}

func (e TemplateRolePerm) GetDbKey() string {
	return NewKeyFromInt(e.ID)
}

func (e TaskParams) GetDbKey() string {
	return NewKeyFromInt(e.ID)
}

func (e TaskOutput) GetDbKey() string {
	return NewKeyFromInt(e.ID)
}

func (e AnsibleTaskHost) GetDbKey() string {
	return NewKeyFromInt(e.ID)
}

func (e TaskStageResult) GetDbKey() string {
	return NewKeyFromInt(e.ID)
}

func (e Option) GetDbKey() string {
	return e.Key
}

func (e Event) GetDbKey() string {
	return NewKeyFromInt(e.ID)
}

func (e Runner) GetDbKey() string {
	return NewKeyFromInt(e.ID)
}

func (e ExecutionEnvironment) GetDbKey() string {
	return NewKeyFromInt(e.ID)
}
