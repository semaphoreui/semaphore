package audit

import (
	"fmt"
	"reflect"
	"slices"
)

type Event struct {
	Kind Kind
	// Empty means success.
	Outcome   Outcome
	Reason    Reason
	Target    *Target
	ProjectID int
	Metadata  any
}

func (e Event) outcome() Outcome {
	if e.Outcome == "" {
		return OutcomeSuccess
	}
	return e.Outcome
}

type Entry struct {
	Kind    Kind
	Type    Type
	Reasons []Reason
	// Reasons allowed on a success whose follow-up step failed.
	Partial  []Reason
	Metadata any
	Pro      bool
}

func Catalog() []Entry {
	return []Entry{
		{Kind: AuthLogin, Type: TypeStart, Metadata: AuthMethodMetadata{}, Reasons: []Reason{
			ReasonInvalidCredentials, ReasonUserNotFound, ReasonAccountConflict, ReasonMethodDisabled, ReasonInvalidState, ReasonProviderError, ReasonInternalError,
		}},
		{Kind: AuthLogout, Type: TypeEnd},
		{Kind: AuthMFAVerifyTOTP, Type: TypeInfo, Reasons: []Reason{ReasonInvalidPasscode}},
		{Kind: AuthMFAVerifyEmail, Type: TypeInfo, Reasons: []Reason{ReasonInvalidPasscode, ReasonCodeExpired, ReasonTooManyAttempts}, Pro: true},
		{Kind: AuthMFARecover, Type: TypeInfo, Reasons: []Reason{ReasonInvalidRecoveryCode}},
		{Kind: AuthAPITokenReject, Type: TypeDenied, Reasons: []Reason{ReasonTokenUnknown, ReasonTokenExpired}},
		{Kind: AuthAuthorizationDeny, Type: TypeDenied, Metadata: DenyMetadata{}, Reasons: []Reason{ReasonForbidden}},
		{Kind: AuthCSRFBlock, Type: TypeDenied, Metadata: DenyMetadata{}, Reasons: []Reason{ReasonCrossOrigin}},

		{Kind: IAMUserCreate, Type: TypeCreation, Metadata: UserCreateMetadata{}},
		{Kind: IAMUserUpdate, Type: TypeChange, Metadata: UserUpdateMetadata{}},
		{Kind: IAMUserDelete, Type: TypeDeletion},
		{Kind: IAMUserAutoProvision, Type: TypeCreation, Metadata: AuthMethodMetadata{}},
		{Kind: IAMUserPasswordChange, Type: TypeChange, Reasons: []Reason{ReasonInvalidCurrentPassword}},
		{Kind: IAMUserPasswordAdminReset, Type: TypeChange},
		{Kind: IAMMFAEnable, Type: TypeChange},
		{Kind: IAMMFADisable, Type: TypeChange},
		{Kind: IAMMFAViewQR, Type: TypeAccess},
		{Kind: IAMExternalIdentityLink, Type: TypeChange, Metadata: AuthMethodMetadata{}},
		{Kind: IAMExternalIdentityUnlink, Type: TypeChange, Metadata: AuthMethodMetadata{}},
		{Kind: IAMAPITokenCreate, Type: TypeCreation},
		{Kind: IAMAPITokenDelete, Type: TypeDeletion},
		{Kind: IAMMembershipAdd, Type: TypeChange, Metadata: MembershipMetadata{}},
		{Kind: IAMMembershipRemove, Type: TypeChange, Metadata: MembershipMetadata{}, Reasons: []Reason{ReasonLastOwner}},
		{Kind: IAMProjectRoleChange, Type: TypeChange, Metadata: ProjectRoleMetadata{}, Reasons: []Reason{ReasonLastOwner}},
		{Kind: IAMRoleCreate, Type: TypeCreation, Metadata: RoleMetadata{}, Pro: true},
		{Kind: IAMRoleUpdate, Type: TypeChange, Metadata: RoleMetadata{}, Pro: true},
		{Kind: IAMRoleDelete, Type: TypeDeletion, Metadata: RoleDeleteMetadata{}, Pro: true},
		{Kind: IAMProjectRoleDefinitionCreate, Type: TypeCreation, Metadata: RoleMetadata{}, Pro: true},
		{Kind: IAMProjectRoleDefinitionUpdate, Type: TypeChange, Metadata: RoleMetadata{}, Pro: true},
		{Kind: IAMProjectRoleDefinitionDelete, Type: TypeDeletion, Metadata: RoleDeleteMetadata{}, Pro: true},
		{Kind: IAMGlobalRoleCreate, Type: TypeCreation, Metadata: RoleMetadata{}, Pro: true},
		{Kind: IAMGlobalRoleUpdate, Type: TypeChange, Metadata: RoleMetadata{}, Pro: true},
		{Kind: IAMGlobalRoleDelete, Type: TypeDeletion, Metadata: RoleDeleteMetadata{}, Pro: true},
		{Kind: IAMGlobalRoleAssign, Type: TypeChange, Metadata: GlobalRoleMetadata{}, Pro: true},
		{Kind: IAMGlobalRoleUnassign, Type: TypeChange, Metadata: GlobalRoleMetadata{}, Pro: true},
		{Kind: IAMMappedRoleAdd, Type: TypeChange, Metadata: MappedRoleMetadata{}, Pro: true},
		{Kind: IAMMappedRoleRemove, Type: TypeChange, Metadata: MappedRoleMetadata{}, Pro: true},
		{Kind: IAMRoleMappingCreate, Type: TypeCreation, Metadata: RoleMappingMetadata{}, Pro: true},
		{Kind: IAMRoleMappingUpdate, Type: TypeChange, Metadata: RoleMappingMetadata{}, Pro: true},
		{Kind: IAMRoleMappingDelete, Type: TypeDeletion, Metadata: RoleMappingMetadata{}, Pro: true},
		{Kind: IAMTemplatePermissionCreate, Type: TypeCreation, Metadata: TemplatePermissionMetadata{}},
		{Kind: IAMTemplatePermissionUpdate, Type: TypeChange, Metadata: TemplatePermissionMetadata{}},
		{Kind: IAMTemplatePermissionDelete, Type: TypeDeletion, Metadata: TemplatePermissionMetadata{}},
		{Kind: IAMWorkflowPermissionCreate, Type: TypeCreation, Metadata: WorkflowPermissionMetadata{}, Pro: true},
		{Kind: IAMWorkflowPermissionUpdate, Type: TypeChange, Metadata: WorkflowPermissionMetadata{}, Pro: true},
		{Kind: IAMWorkflowPermissionDelete, Type: TypeDeletion, Metadata: WorkflowPermissionMetadata{}, Pro: true},

		{Kind: ResourceProjectCreate, Type: TypeCreation, Metadata: ProjectCreateMetadata{}},
		{Kind: ResourceProjectUpdate, Type: TypeChange},
		{Kind: ResourceProjectDelete, Type: TypeDeletion},
		{Kind: ResourceProjectBackupExport, Type: TypeAccess},
		{Kind: ResourceProjectBackupRestore, Type: TypeCreation, Metadata: BackupRestoreMetadata{}},
		{Kind: ResourceInventoryCreate, Type: TypeCreation, Metadata: InventoryMetadata{}},
		{Kind: ResourceInventoryUpdate, Type: TypeChange, Metadata: InventoryMetadata{}},
		{Kind: ResourceInventoryDelete, Type: TypeDeletion},
		{Kind: ResourceInventoryHostCreate, Type: TypeCreation, Metadata: InventoryHostMetadata{}},
		{Kind: ResourceInventoryHostUpdate, Type: TypeChange, Metadata: InventoryHostMetadata{}},
		{Kind: ResourceInventoryHostEnable, Type: TypeChange, Metadata: InventoryHostMetadata{}},
		{Kind: ResourceInventoryHostDisable, Type: TypeChange, Metadata: InventoryHostMetadata{}},
		{Kind: ResourceInventoryHostDelete, Type: TypeDeletion, Metadata: InventoryHostMetadata{}},
		{Kind: ResourceInventoryGroupCreate, Type: TypeCreation, Metadata: InventoryGroupMetadata{}},
		{Kind: ResourceInventoryGroupUpdate, Type: TypeChange, Metadata: InventoryGroupMetadata{}},
		{Kind: ResourceInventoryGroupDelete, Type: TypeDeletion, Metadata: InventoryGroupMetadata{}},
		{Kind: ResourceInventoryGroupHostAdd, Type: TypeChange, Metadata: InventoryGroupMetadata{}},
		{Kind: ResourceInventoryGroupHostRemove, Type: TypeChange, Metadata: InventoryGroupMetadata{}},
		{Kind: ResourceInventoryGroupChildAdd, Type: TypeChange, Metadata: InventoryGroupMetadata{}},
		{Kind: ResourceInventoryGroupChildRemove, Type: TypeChange, Metadata: InventoryGroupMetadata{}},
		{Kind: ResourceInventorySourceCreate, Type: TypeCreation, Metadata: InventorySourceMetadata{}},
		{Kind: ResourceInventorySourceUpdate, Type: TypeChange, Metadata: InventorySourceMetadata{}},
		{Kind: ResourceInventorySourceDelete, Type: TypeDeletion, Metadata: InventorySourceMetadata{}},
		{Kind: ResourceInventorySourceSync, Type: TypeChange, Metadata: InventorySourceSyncMetadata{}},
		{Kind: ResourceRepositoryCreate, Type: TypeCreation},
		{Kind: ResourceRepositoryUpdate, Type: TypeChange},
		{Kind: ResourceRepositoryDelete, Type: TypeDeletion},
		{Kind: ResourceTemplateCreate, Type: TypeCreation, Metadata: TemplateMetadata{}, Partial: []Reason{ReasonInventoryFailed}},
		{Kind: ResourceTemplateUpdate, Type: TypeChange, Metadata: TemplateMetadata{}},
		{Kind: ResourceTemplateDelete, Type: TypeDeletion},
		{Kind: ResourceTemplateAttachInventory, Type: TypeChange, Metadata: TemplateInventoryMetadata{}},
		{Kind: ResourceTemplateDetachInventory, Type: TypeChange, Metadata: TemplateInventoryMetadata{}},
		{Kind: ResourceTemplateSetDefaultInventory, Type: TypeChange, Metadata: TemplateInventoryMetadata{}},
		{Kind: ResourceScheduleCreate, Type: TypeCreation, Metadata: ScheduleMetadata{}},
		{Kind: ResourceScheduleUpdate, Type: TypeChange, Metadata: ScheduleMetadata{}},
		{Kind: ResourceScheduleDelete, Type: TypeDeletion},
		{Kind: ResourceScheduleActivate, Type: TypeChange, Metadata: ScheduleMetadata{}},
		{Kind: ResourceScheduleDeactivate, Type: TypeChange, Metadata: ScheduleMetadata{}},
		{Kind: ResourceIntegrationCreate, Type: TypeCreation, Metadata: IntegrationMetadata{}},
		{Kind: ResourceIntegrationUpdate, Type: TypeChange, Metadata: IntegrationMetadata{}},
		{Kind: ResourceIntegrationDelete, Type: TypeDeletion},
		{Kind: ResourceIntegrationMatcherCreate, Type: TypeCreation, Metadata: IntegrationPartMetadata{}},
		{Kind: ResourceIntegrationMatcherUpdate, Type: TypeChange, Metadata: IntegrationPartMetadata{}},
		{Kind: ResourceIntegrationMatcherDelete, Type: TypeDeletion, Metadata: IntegrationPartMetadata{}},
		{Kind: ResourceIntegrationExtractorCreate, Type: TypeCreation, Metadata: IntegrationPartMetadata{}},
		{Kind: ResourceIntegrationExtractorUpdate, Type: TypeChange, Metadata: IntegrationPartMetadata{}},
		{Kind: ResourceIntegrationExtractorDelete, Type: TypeDeletion, Metadata: IntegrationPartMetadata{}},
		{Kind: ResourceIntegrationAliasCreate, Type: TypeCreation, Metadata: IntegrationPartMetadata{}},
		{Kind: ResourceIntegrationAliasDelete, Type: TypeDeletion, Metadata: IntegrationPartMetadata{}},
		{Kind: ResourceEndpointCreate, Type: TypeCreation, Metadata: EndpointMetadata{}},
		{Kind: ResourceEndpointUpdate, Type: TypeChange, Metadata: EndpointMetadata{}},
		{Kind: ResourceEndpointDelete, Type: TypeDeletion},
		{Kind: ResourceEndpointAliasCreate, Type: TypeCreation, Metadata: EndpointPartMetadata{}},
		{Kind: ResourceEndpointAliasDelete, Type: TypeDeletion, Metadata: EndpointPartMetadata{}},
		{Kind: ResourceIntegrationGroupCreate, Type: TypeCreation, Metadata: IntegrationGroupMetadata{}},
		{Kind: ResourceIntegrationGroupUpdate, Type: TypeChange, Metadata: IntegrationGroupMetadata{}},
		{Kind: ResourceIntegrationGroupDelete, Type: TypeDeletion},
		{Kind: ResourceHostConfigCreate, Type: TypeCreation, Metadata: HostConfigMetadata{}},
		{Kind: ResourceHostConfigUpdate, Type: TypeChange, Metadata: HostConfigMetadata{}},
		{Kind: ResourceHostConfigDelete, Type: TypeDeletion},
		{Kind: ResourceExecutionEnvironmentCreate, Type: TypeCreation, Metadata: ExecutionEnvironmentMetadata{}},
		{Kind: ResourceExecutionEnvironmentUpdate, Type: TypeChange, Metadata: ExecutionEnvironmentMetadata{}},
		{Kind: ResourceExecutionEnvironmentDelete, Type: TypeDeletion},
		{Kind: ResourceWorkflowCreate, Type: TypeCreation, Pro: true},
		{Kind: ResourceWorkflowUpdate, Type: TypeChange, Pro: true},
		{Kind: ResourceWorkflowDelete, Type: TypeDeletion, Pro: true},
		{Kind: ResourceEnvironmentCreate, Type: TypeCreation, Metadata: EnvironmentMetadata{}, Partial: []Reason{ReasonSecretFailed}},
		{Kind: ResourceEnvironmentUpdate, Type: TypeChange, Metadata: EnvironmentMetadata{}, Partial: []Reason{ReasonSecretFailed}},
		{Kind: ResourceEnvironmentDelete, Type: TypeDeletion, Metadata: DeleteMetadata{}, Partial: []Reason{ReasonSecretFailed}},
		{Kind: ResourceEnvironmentSync, Type: TypeChange, Pro: true},

		{Kind: SecretCredentialCreate, Type: TypeCreation, Metadata: CredentialMetadata{}},
		{Kind: SecretCredentialUpdate, Type: TypeChange, Metadata: CredentialMetadata{}},
		{Kind: SecretCredentialDelete, Type: TypeDeletion},
		{Kind: SecretStorageCreate, Type: TypeCreation, Metadata: SecretStorageMetadata{}},
		{Kind: SecretStorageUpdate, Type: TypeChange, Metadata: SecretStorageMetadata{}},
		{Kind: SecretStorageDelete, Type: TypeDeletion, Metadata: DeleteMetadata{}},
		{Kind: SecretStorageSync, Type: TypeChange, Pro: true},

		{Kind: TaskExecutionCreate, Type: TypeCreation, Metadata: TaskCreateMetadata{}},
		{Kind: TaskExecutionComplete, Type: TypeEnd, Metadata: TaskCompleteMetadata{}},
		{Kind: TaskApprovalRequest, Type: TypeInfo, Metadata: TaskMetadata{}},
		{Kind: TaskApprovalApprove, Type: TypeChange, Metadata: TaskMetadata{}},
		{Kind: TaskApprovalReject, Type: TypeChange, Metadata: TaskMetadata{}},
		{Kind: TaskControlStop, Type: TypeChange, Metadata: TaskMetadata{}},
		{Kind: TaskControlForceStop, Type: TypeChange, Metadata: TaskMetadata{}},
		{Kind: TaskControlStopAll, Type: TypeChange},

		{Kind: WorkflowApprovalApprove, Type: TypeChange, Metadata: WorkflowApprovalMetadata{}, Pro: true},
		{Kind: WorkflowApprovalReject, Type: TypeChange, Metadata: WorkflowApprovalMetadata{}, Pro: true},
		{Kind: TaskHistoryDelete, Type: TypeDeletion, Metadata: TaskMetadata{}},

		{Kind: RunnerLifecycleCreate, Type: TypeCreation},
		{Kind: RunnerLifecycleUpdate, Type: TypeChange},
		{Kind: RunnerLifecycleDelete, Type: TypeDeletion},
		{Kind: RunnerLifecycleEnable, Type: TypeChange},
		{Kind: RunnerLifecycleDisable, Type: TypeChange},
		{Kind: RunnerLifecycleRegister, Type: TypeCreation, Metadata: RunnerRegisterMetadata{}, Reasons: []Reason{ReasonInvalidRegistrationToken}},
		{Kind: RunnerLifecycleUnregister, Type: TypeDeletion},
		{Kind: RunnerCredentialRotate, Type: TypeChange},
		{Kind: RunnerCacheClear, Type: TypeDeletion},
		{Kind: RunnerProgressReject, Type: TypeDenied, Reasons: []Reason{ReasonInvalidStatus}},

		{Kind: SystemSettingsUpdate, Type: TypeChange, Metadata: SettingsMetadata{}},
		{Kind: SystemLicenseActivate, Type: TypeChange, Reasons: []Reason{ReasonActivationFailed}, Pro: true},

		{Kind: AuditLifecycleStart, Type: TypeStart, Metadata: LifecycleMetadata{}},
		{Kind: AuditRetentionDelete, Type: TypeDeletion, Metadata: RetentionMetadata{}},
		{Kind: AuditLogExport, Type: TypeAccess, Metadata: ExportMetadata{}, Pro: true},
	}
}

func Lookup(kind Kind) (Entry, bool) {
	for _, entry := range Catalog() {
		if entry.Kind == kind {
			return entry, true
		}
	}
	return Entry{}, false
}

func Known(kind Kind) bool {
	_, ok := Lookup(kind)
	return ok
}

func Validate(event Event) error {
	entry, ok := Lookup(event.Kind)
	if !ok {
		return fmt.Errorf("unknown audit kind %q", event.Kind)
	}

	switch event.outcome() {
	case OutcomeSuccess:
		if entry.Type == TypeDenied {
			return fmt.Errorf("%s is always a failure", event.Kind)
		}
		if event.Reason != ReasonNone && !slices.Contains(entry.Partial, event.Reason) {
			return fmt.Errorf("%s success cannot have reason %q", event.Kind, event.Reason)
		}
	case OutcomeFailure:
		if len(entry.Reasons) == 0 {
			return fmt.Errorf("%s cannot be recorded as a failure", event.Kind)
		}
		if !slices.Contains(entry.Reasons, event.Reason) {
			return fmt.Errorf("%s: reason %q is not allowed", event.Kind, event.Reason)
		}
	default:
		return fmt.Errorf("%s: invalid outcome %q", event.Kind, event.Outcome)
	}

	if reflect.TypeOf(event.Metadata) != reflect.TypeOf(entry.Metadata) {
		return fmt.Errorf("%s: metadata must be %T, got %T", event.Kind, entry.Metadata, event.Metadata)
	}

	return nil
}
