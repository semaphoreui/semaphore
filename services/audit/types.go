package audit

// Type is the ECS event.type.
type Type string

const (
	TypeCreation Type = "creation"
	TypeChange   Type = "change"
	TypeDeletion Type = "deletion"
	TypeAccess   Type = "access"
	TypeStart    Type = "start"
	TypeEnd      Type = "end"
	TypeDenied   Type = "denied"
	TypeInfo     Type = "info"
)

func validTypes() []Type {
	return []Type{TypeCreation, TypeChange, TypeDeletion, TypeAccess, TypeStart, TypeEnd, TypeDenied, TypeInfo}
}

func validCategories() []string {
	return []string{"auth", "iam", "resource", "secret", "task", "workflow", "runner", "system", "audit"}
}

type Outcome string

const (
	OutcomeSuccess Outcome = "success"
	OutcomeFailure Outcome = "failure"
)

// Reason is an enum, never error text.
type Reason string

const (
	ReasonNone                     Reason = ""
	ReasonInvalidCredentials       Reason = "invalid_credentials"
	ReasonUserNotFound             Reason = "user_not_found"
	ReasonAccountConflict          Reason = "account_conflict"
	ReasonMethodDisabled           Reason = "method_disabled"
	ReasonProviderError            Reason = "provider_error"
	ReasonInvalidState             Reason = "invalid_state"
	ReasonInternalError            Reason = "internal_error"
	ReasonInvalidPasscode          Reason = "invalid_passcode"
	ReasonInvalidRecoveryCode      Reason = "invalid_recovery_code"
	ReasonCodeExpired              Reason = "code_expired"
	ReasonTooManyAttempts          Reason = "too_many_attempts"
	ReasonTokenUnknown             Reason = "token_unknown"
	ReasonTokenExpired             Reason = "token_expired"
	ReasonForbidden                Reason = "forbidden"
	ReasonCrossOrigin              Reason = "cross_origin"
	ReasonInvalidCurrentPassword   Reason = "invalid_current_password"
	ReasonLastOwner                Reason = "last_owner"
	ReasonActivationFailed         Reason = "activation_failed"
	ReasonSecretFailed             Reason = "secret_failed"
	ReasonInventoryFailed          Reason = "inventory_failed"
	ReasonInvalidRegistrationToken Reason = "invalid_registration_token"
	ReasonInvalidStatus            Reason = "invalid_status"
)

func knownReasons() []Reason {
	return []Reason{
		ReasonInvalidCredentials, ReasonUserNotFound, ReasonAccountConflict, ReasonMethodDisabled, ReasonProviderError,
		ReasonInvalidState, ReasonInternalError, ReasonInvalidPasscode, ReasonInvalidRecoveryCode,
		ReasonCodeExpired, ReasonTooManyAttempts, ReasonTokenUnknown, ReasonTokenExpired,
		ReasonForbidden, ReasonCrossOrigin, ReasonInvalidCurrentPassword, ReasonLastOwner,
		ReasonActivationFailed, ReasonSecretFailed, ReasonInventoryFailed,
		ReasonInvalidRegistrationToken, ReasonInvalidStatus,
	}
}

type ActorType string

const (
	ActorUser        ActorType = "user"
	ActorAnonymous   ActorType = "anonymous"
	ActorSystem      ActorType = "system"
	ActorRunner      ActorType = "runner"
	ActorIntegration ActorType = "integration"
)

type AuthMethod string

const (
	AuthSession  AuthMethod = "session"
	AuthAPIToken AuthMethod = "api_token"
	AuthMCPToken AuthMethod = "mcp_token"
)

const (
	TargetUser                  = "user"
	TargetAPIToken              = "api_token"
	TargetMCPToken              = "mcp_token"
	TargetRoute                 = "route"
	TargetRole                  = "role"
	TargetGlobalRole            = "global_role"
	TargetProjectRoleDefinition = "project_role_definition"
	TargetTemplatePermission    = "template_permission"
	TargetWorkflowPermission    = "workflow_permission"
	TargetRoleMapping           = "role_mapping"
	TargetLicense               = "license"
	TargetProject               = "project"
	TargetInventory             = "inventory"
	TargetInventoryHost         = "inventory_host"
	TargetInventoryGroup        = "inventory_group"
	TargetInventorySource       = "inventory_source"
	TargetRepository            = "repository"
	TargetTemplate              = "template"
	TargetSchedule              = "schedule"
	TargetIntegration           = "integration"
	TargetIntegrationMatcher    = "integration_matcher"
	TargetIntegrationExtractor  = "integration_extractor"
	TargetIntegrationAlias      = "integration_alias" // Deprecated: aliases belong to endpoints since 2.21.14.
	TargetEndpoint              = "endpoint"
	TargetEndpointAlias         = "endpoint_alias"
	TargetIntegrationGroup      = "integration_group"
	TargetHostConfig            = "host_config"
	TargetExecutionEnvironment  = "execution_environment"
	TargetWorkflow              = "workflow"
	TargetEnvironment           = "environment"
	TargetCredential            = "credential"
	TargetSecretStorage         = "secret_storage"
	TargetTask                  = "task"
	TargetRunner                = "runner"
)

const (
	ComponentScheduler  = "scheduler"
	ComponentTaskRunner = "task_runner"
	ComponentReconciler = "reconciler"
	ComponentServer     = "server"
	ComponentRetention  = "retention"
	ComponentWorkflow   = "workflow"
)

// Equal to db.IdentityTypeLdap and db.IdentityTypeOidc.
const (
	LoginMethodPassword = "password"
	LoginMethodLDAP     = "ldap"
	LoginMethodOIDC     = "oidc"
)

// Values of metadata.trigger of task.execution/create.
const (
	TriggerAPI         = "api"
	TriggerSchedule    = "schedule"
	TriggerIntegration = "integration"
	TriggerAutorun     = "autorun"
	TriggerWorkflow    = "workflow"
)

// Values of metadata.end_reason of task.execution/complete.
const (
	EndReasonTimeout    = "timeout"
	EndReasonRunnerLost = "runner_lost"
)

// Values of metadata.token of runner.lifecycle/register.
const (
	RunnerTokenOneTime = "one_time"
	RunnerTokenGlobal  = "global"
)
