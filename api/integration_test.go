package api

import (
	"bytes"
	"crypto/sha256"
	"crypto/sha512"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gorilla/mux"
	"github.com/semaphoreui/semaphore/db"
	"github.com/semaphoreui/semaphore/db/sql"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestExtract_HeaderAndCaseInsensitive(t *testing.T) {
	h := http.Header{}
	h.Set("x-token", "abc123") // lower-case to verify case-insensitive get

	values := []db.IntegrationExtractValue{
		{
			Name:         "Token header",
			ValueSource:  db.IntegrationExtractHeaderValue,
			Key:          "X-Token", // different case
			Variable:     "TOKEN",
			VariableType: db.IntegrationVariableEnvironment,
		},
	}

	got := Extract(values, h, nil)

	require.Equal(t, "abc123", got["TOKEN"], "TOKEN header value should match")
}

func TestExtract_JSONBody_ObjectPreservedAsMap(t *testing.T) {
	payload := []byte(`{"data":{"id":2,"name":"test"}}`)
	values := []db.IntegrationExtractValue{
		{
			ValueSource:  db.IntegrationExtractBodyValue,
			BodyDataType: db.IntegrationBodyDataJSON,
			Key:          "data",
			Variable:     "DATA",
		},
	}
	got := Extract(values, http.Header{}, payload)
	dataVal, ok := got["DATA"].(map[string]any)
	require.True(t, ok, "DATA should be a map[string]interface{}, got %T: %v", got["DATA"], got["DATA"])
	assert.Equal(t, float64(2), dataVal["id"])
	assert.Equal(t, "test", dataVal["name"])
}

func TestExtract_JSONBody_VariousTypesAndMissing(t *testing.T) {
	payload := []byte(`{
		"num": 42,
		"str": "hello",
		"bool": true,
		"nullv": null,
		"obj": {"k":"v"},
		"arr": [1,2,3],
		"nested": {"items":[{"c":123},{"c":"str"}]}
	}`)

	values := []db.IntegrationExtractValue{
		{ // number is preserved as float64 (JSON number)
			ValueSource:  db.IntegrationExtractBodyValue,
			BodyDataType: db.IntegrationBodyDataJSON,
			Key:          "num",
			Variable:     "NUM",
		},
		{ // string stays same content
			ValueSource:  db.IntegrationExtractBodyValue,
			BodyDataType: db.IntegrationBodyDataJSON,
			Key:          "str",
			Variable:     "STR",
		},
		{ // boolean is preserved as bool
			ValueSource:  db.IntegrationExtractBodyValue,
			BodyDataType: db.IntegrationBodyDataJSON,
			Key:          "bool",
			Variable:     "BOOL",
		},
		{ // null should not be set (Find returns nil or we skip when nil)
			ValueSource:  db.IntegrationExtractBodyValue,
			BodyDataType: db.IntegrationBodyDataJSON,
			Key:          "nullv",
			Variable:     "NULLV",
		},
		{ // array is preserved as []interface{}
			ValueSource:  db.IntegrationExtractBodyValue,
			BodyDataType: db.IntegrationBodyDataJSON,
			Key:          "arr",
			Variable:     "ARR",
		},
		{ // object is preserved as map[string]interface{}
			ValueSource:  db.IntegrationExtractBodyValue,
			BodyDataType: db.IntegrationBodyDataJSON,
			Key:          "obj",
			Variable:     "OBJ",
		},
		{ // missing key should not create an entry
			ValueSource:  db.IntegrationExtractBodyValue,
			BodyDataType: db.IntegrationBodyDataJSON,
			Key:          "missing",
			Variable:     "MISSING",
		},
		{ // nested array index path
			ValueSource:  db.IntegrationExtractBodyValue,
			BodyDataType: db.IntegrationBodyDataJSON,
			Key:          "nested.items.[0].c",
			Variable:     "NESTED_C",
		},
		{ // first element of arr
			ValueSource:  db.IntegrationExtractBodyValue,
			BodyDataType: db.IntegrationBodyDataJSON,
			Key:          "arr.[0]",
			Variable:     "ARR0",
		},
	}

	got := Extract(values, http.Header{}, payload)

	// Scalars are preserved as their native Go types (JSON number → float64, string → string, bool → bool)
	assert.Equal(t, float64(42), got["NUM"], "NUM should be float64(42)")
	assert.Equal(t, "hello", got["STR"], "STR should match")
	assert.Equal(t, true, got["BOOL"], "BOOL should be bool true")

	// Indexed lookups
	assert.Equal(t, float64(123), got["NESTED_C"], "NESTED_C should equal nested.items[0].c as float64")
	assert.Equal(t, float64(1), got["ARR0"], "ARR0 should equal arr[0] as float64")

	// Null should be absent
	assert.NotContains(t, got, "NULLV", "NULLV should not be present for null JSON value")

	// Array is preserved as []interface{}
	arrVal, ok := got["ARR"].([]any)
	assert.True(t, ok, "ARR should be a []interface{}")
	assert.Len(t, arrVal, 3, "ARR should have 3 elements")

	// Object is preserved as map[string]interface{}
	objVal, ok := got["OBJ"].(map[string]any)
	assert.True(t, ok, "OBJ should be a map[string]interface{}")
	assert.Equal(t, "v", objVal["k"])

	// Missing should not appear
	assert.NotContains(t, got, "MISSING", "MISSING should not be present for missing key")
}

func TestExtract_BodyString_ReturnsFullPayload(t *testing.T) {
	payload := []byte("raw body data here")
	values := []db.IntegrationExtractValue{
		{
			ValueSource:  db.IntegrationExtractBodyValue,
			BodyDataType: db.IntegrationBodyDataString,
			Variable:     "BODY",
			Key:          "ignored",
		},
	}
	got := Extract(values, http.Header{}, payload)
	if got["BODY"] != string(payload) {
		t.Fatalf("expected BODY to equal full payload; got %q", got["BODY"])
	}
}

func TestExtract_MalformedJSON_SkipsSetting(t *testing.T) {
	payload := []byte("{not: valid json}")
	values := []db.IntegrationExtractValue{
		{
			ValueSource:  db.IntegrationExtractBodyValue,
			BodyDataType: db.IntegrationBodyDataJSON,
			Variable:     "BAD",
			Key:          "a.b",
		},
	}
	got := Extract(values, http.Header{}, payload)
	if _, ok := got["BAD"]; ok {
		t.Fatalf("expected BAD to be absent for malformed JSON payload")
	}
}

func TestIntegrationMatch(t *testing.T) {
	body := []byte("{\"hook_id\": 4856239453}")
	var header = make(http.Header)
	matched := Match(db.IntegrationMatcher{
		ID:            0,
		Name:          "Test",
		IntegrationID: 0,
		MatchType:     db.IntegrationMatchBody,
		Method:        db.IntegrationMatchMethodEquals,
		BodyDataType:  db.IntegrationBodyDataJSON,
		Key:           "hook_id",
		Value:         "4856239453",
	}, header, body)

	assert.True(t, matched)
}

func TestGetTaskDefinitionSuccess(t *testing.T) {
	integration := db.Integration{
		ID:         11,
		ProjectID:  22,
		TemplateID: new(33),
		TaskParams: &db.TaskParams{
			ProjectID:   22,
			Environment: `{"existing":"value"}`,
			Params:      db.MapStringAnyField{"original": "keep"},
		},
	}

	header := make(http.Header)
	header.Set("X-Env", "header-value")
	payload := []byte(`{"data":{"param":"payload-value"}}`)

	extractorCalled := false
	task, err := GetTaskDefinition(integration, payload, header, func(projectID, integrationID int) ([]db.IntegrationExtractValue, error) {
		extractorCalled = true

		if projectID != integration.ProjectID {
			t.Fatalf("expected projectID %d, got %d", integration.ProjectID, projectID)
		}
		if integrationID != integration.ID {
			t.Fatalf("expected integrationID %d, got %d", integration.ID, integrationID)
		}

		return []db.IntegrationExtractValue{
			{
				VariableType: db.IntegrationVariableEnvironment,
				ValueSource:  db.IntegrationExtractHeaderValue,
				Key:          "X-Env",
				Variable:     "HOOK_ENV",
			},
			{
				VariableType: db.IntegrationVariableTaskParam,
				ValueSource:  db.IntegrationExtractBodyValue,
				BodyDataType: db.IntegrationBodyDataJSON,
				Key:          "data.param",
				Variable:     "payloadParam",
			},
		}, nil
	})

	assert.NoError(t, err)
	assert.True(t, extractorCalled)

	if assert.NotNil(t, task.IntegrationID) {
		assert.Equal(t, integration.ID, *task.IntegrationID)
	}

	assert.Equal(t, integration.ProjectID, task.ProjectID)
	assert.Equal(t, *integration.TemplateID, task.TemplateID)
	assert.NotEmpty(t, task.Environment)

	var env map[string]any
	if assert.NoError(t, json.Unmarshal([]byte(task.Environment), &env)) {
		assert.Equal(t, "value", env["existing"])
		assert.Equal(t, "header-value", env["HOOK_ENV"])
	}

	if assert.NotNil(t, task.Params) {
		if assert.Contains(t, task.Params, "original") {
			assert.Equal(t, "keep", task.Params["original"])
		}

		if assert.Contains(t, task.Params, "payloadParam") {
			payloadParam, ok := task.Params["payloadParam"].(string)
			assert.True(t, ok)
			assert.Equal(t, "payload-value", payloadParam)
		}
	}
}

// TestGetTaskDefinition_JSONObjectInEnv verifies the fix for the issue where a JSON object
// extracted from the payload was converted to a Go string (e.g. "map[id:2 name:test]")
// instead of being preserved as a proper JSON object in the environment.
func TestGetTaskDefinition_JSONObjectInEnv(t *testing.T) {
	integration := db.Integration{
		ID:         11,
		ProjectID:  22,
		TemplateID: new(33),
	}

	header := make(http.Header)
	payload := []byte(`{"data":{"id":2,"name":"test"}}`)

	task, err := GetTaskDefinition(integration, payload, header, func(projectID, integrationID int) ([]db.IntegrationExtractValue, error) {
		return []db.IntegrationExtractValue{
			{
				VariableType: db.IntegrationVariableEnvironment,
				ValueSource:  db.IntegrationExtractBodyValue,
				BodyDataType: db.IntegrationBodyDataJSON,
				Key:          "data",
				Variable:     "data",
			},
		}, nil
	})

	assert.NoError(t, err)
	assert.NotEmpty(t, task.Environment)

	var env map[string]any
	if assert.NoError(t, json.Unmarshal([]byte(task.Environment), &env)) {
		dataVal, ok := env["data"].(map[string]any)
		assert.True(t, ok, "data should be a JSON object, not a string (was: %T %v)", env["data"], env["data"])
		assert.Equal(t, float64(2), dataVal["id"])
		assert.Equal(t, "test", dataVal["name"])
	}
}

func TestGetTaskDefinitionTaskParamExtractionWithNilParamsMap(t *testing.T) {
	integration := db.Integration{
		ID:         111,
		ProjectID:  222,
		TemplateID: new(333),
		TaskParams: &db.TaskParams{
			ProjectID: 222,
			GitBranch: nil,
		},
	}

	header := make(http.Header)
	payload := []byte(`{"data":{"limit":"5"}}`)

	task, err := GetTaskDefinition(integration, payload, header, func(projectID, integrationID int) ([]db.IntegrationExtractValue, error) {
		return []db.IntegrationExtractValue{
			{
				VariableType: db.IntegrationVariableTaskParam,
				ValueSource:  db.IntegrationExtractBodyValue,
				BodyDataType: db.IntegrationBodyDataJSON,
				Key:          "data.limit",
				Variable:     "limit",
			},
		}, nil
	})

	require.NoError(t, err)

	if assert.NotNil(t, task.Params) {
		assert.Equal(t, "5", task.Params["limit"])
	}
}

func TestGetTaskDefinitionExtractorError(t *testing.T) {
	integration := db.Integration{
		ID:         44,
		ProjectID:  55,
		TemplateID: new(66),
	}

	header := make(http.Header)
	payload := []byte(`{}`)

	expectedErr := errors.New("extractor failure")

	extractorCalled := false
	task, err := GetTaskDefinition(integration, payload, header, func(projectID, integrationID int) ([]db.IntegrationExtractValue, error) {
		extractorCalled = true
		return nil, expectedErr
	})

	assert.True(t, extractorCalled)
	assert.Error(t, err)
	assert.ErrorIs(t, err, expectedErr)
	assert.Nil(t, task.IntegrationID)
}

func TestGetTaskDefinitionInvalidEnvironmentJSON(t *testing.T) {
	integration := db.Integration{
		ID:         77,
		ProjectID:  88,
		TemplateID: new(99),
		TaskParams: &db.TaskParams{
			ProjectID:   88,
			Environment: "{not-json}",
			Params:      db.MapStringAnyField{},
		},
	}

	header := make(http.Header)
	payload := []byte(`{}`)

	_, err := GetTaskDefinition(integration, payload, header, func(projectID, integrationID int) ([]db.IntegrationExtractValue, error) {
		return nil, nil
	})

	assert.Error(t, err)
}

func TestGetTaskDefinitionIntegrationWithoutTaskParams(t *testing.T) {
	integration := db.Integration{
		ID:         44,
		ProjectID:  55,
		TemplateID: new(66),
	}

	header := make(http.Header)
	payload := []byte(`{}`)
	extractorCalled := false
	task, err := GetTaskDefinition(integration, payload, header, func(projectID, integrationID int) ([]db.IntegrationExtractValue, error) {
		extractorCalled = true

		if projectID != integration.ProjectID {
			t.Fatalf("expected projectID %d, got %d", integration.ProjectID, projectID)
		}
		if integrationID != integration.ID {
			t.Fatalf("expected integrationID %d, got %d", integration.ID, integrationID)
		}

		return []db.IntegrationExtractValue{
			{
				VariableType: db.IntegrationVariableEnvironment,
				ValueSource:  db.IntegrationExtractHeaderValue,
				Key:          "X-Env",
				Variable:     "HOOK_ENV",
			},
			{
				VariableType: db.IntegrationVariableTaskParam,
				ValueSource:  db.IntegrationExtractBodyValue,
				BodyDataType: db.IntegrationBodyDataJSON,
				Key:          "data.param",
				Variable:     "payloadParam",
			},
		}, nil
	})

	assert.True(t, extractorCalled)
	assert.Nil(t, err)
	assert.NotNil(t, task)
}

func TestGetTaskDefinitionWithExtractedEnvValues(t *testing.T) {
	// Test case 1: Empty environment should still include extracted values
	integration := db.Integration{
		ID:         1,
		ProjectID:  1,
		TemplateID: new(1),
	}

	// Create test payload
	payload := []byte("{\"branch\": \"main\", \"commit\": \"abc123\"}")

	// Create test request with headers
	req, _ := http.NewRequest("POST", "/webhook", nil)
	req.Header.Set("X-GitHub-Event", "push")

	// Mock extracted environment values (this would normally come from database)
	envValues := []db.IntegrationExtractValue{
		{
			Variable:     "BRANCH_NAME",
			ValueSource:  db.IntegrationExtractBodyValue,
			BodyDataType: db.IntegrationBodyDataJSON,
			Key:          "branch",
			VariableType: db.IntegrationVariableEnvironment,
		},
		{
			Variable:     "COMMIT_HASH",
			ValueSource:  db.IntegrationExtractBodyValue,
			BodyDataType: db.IntegrationBodyDataJSON,
			Key:          "commit",
			VariableType: db.IntegrationVariableEnvironment,
		},
		{
			Variable:     "EVENT_TYPE",
			ValueSource:  db.IntegrationExtractHeaderValue,
			Key:          "X-GitHub-Event",
			VariableType: db.IntegrationVariableEnvironment,
		},
	}

	// Test Extract function directly first
	extractedEnvResults := Extract(envValues, req.Header, payload)

	if extractedEnvResults["BRANCH_NAME"] != "main" {
		t.Errorf("Expected BRANCH_NAME to be 'main', got '%s'", extractedEnvResults["BRANCH_NAME"])
	}
	if extractedEnvResults["COMMIT_HASH"] != "abc123" {
		t.Errorf("Expected COMMIT_HASH to be 'abc123', got '%s'", extractedEnvResults["COMMIT_HASH"])
	}
	if extractedEnvResults["EVENT_TYPE"] != "push" {
		t.Errorf("Expected EVENT_TYPE to be 'push', got '%s'", extractedEnvResults["EVENT_TYPE"])
	}

	// Test case 1: Empty environment should include extracted values (FIXED behavior)
	taskDef1 := db.Task{
		ProjectID:   1,
		TemplateID:  1,
		Environment: "", // Empty environment
		Params:      make(db.MapStringAnyField),
	}
	taskDef1.IntegrationID = &integration.ID

	// Simulate the FIXED logic from GetTaskDefinition
	env1 := make(map[string]any)

	if taskDef1.Environment != "" {
		err := json.Unmarshal([]byte(taskDef1.Environment), &env1)
		if err != nil {
			t.Fatalf("Failed to unmarshal environment: %v", err)
		}
	}

	// Add extracted environment variables only if they don't conflict with
	// existing task definition variables (task definition has higher priority)
	for k, v := range extractedEnvResults {
		if _, exists := env1[k]; !exists {
			env1[k] = v
		}
	}

	envStr1, _ := json.Marshal(env1)
	taskDef1.Environment = string(envStr1)

	// Verify that extracted values ARE now in the environment
	var envCheck1 map[string]any
	if err := json.Unmarshal([]byte(taskDef1.Environment), &envCheck1); err != nil {
		t.Fatalf("Failed to unmarshal environment: %v", err)
	}

	if envCheck1["BRANCH_NAME"] != "main" {
		t.Errorf("Expected BRANCH_NAME to be 'main' in environment, got '%v'", envCheck1["BRANCH_NAME"])
	}
	if envCheck1["COMMIT_HASH"] != "abc123" {
		t.Errorf("Expected COMMIT_HASH to be 'abc123' in environment, got '%v'", envCheck1["COMMIT_HASH"])
	}
	if envCheck1["EVENT_TYPE"] != "push" {
		t.Errorf("Expected EVENT_TYPE to be 'push' in environment, got '%v'", envCheck1["EVENT_TYPE"])
	}

	// Test case 2: Existing environment should merge with extracted values
	taskDef2 := db.Task{
		ProjectID:   1,
		TemplateID:  1,
		Environment: `{"EXISTING_VAR": "existing_value"}`, // Existing environment
		Params:      make(db.MapStringAnyField),
	}
	taskDef2.IntegrationID = &integration.ID

	env2 := make(map[string]any)

	if taskDef2.Environment != "" {
		if err := json.Unmarshal([]byte(taskDef2.Environment), &env2); err != nil {
			t.Fatalf("Failed to unmarshal environment: %v", err)
		}
	}

	// Add extracted environment variables only if they don't conflict with
	// existing task definition variables (task definition has higher priority)
	for k, v := range extractedEnvResults {
		if _, exists := env2[k]; !exists {
			env2[k] = v
		}
	}

	envStr2, _ := json.Marshal(env2)
	taskDef2.Environment = string(envStr2)

	// Verify that both existing and extracted values are in the environment
	var envCheck2 map[string]any
	if err := json.Unmarshal([]byte(taskDef2.Environment), &envCheck2); err != nil {
		t.Fatalf("Failed to unmarshal environment: %v", err)
	}

	if envCheck2["EXISTING_VAR"] != "existing_value" {
		t.Errorf("Expected EXISTING_VAR to be 'existing_value' in environment, got '%v'", envCheck2["EXISTING_VAR"])
	}
	if envCheck2["BRANCH_NAME"] != "main" {
		t.Errorf("Expected BRANCH_NAME to be 'main' in environment, got '%v'", envCheck2["BRANCH_NAME"])
	}
	if envCheck2["COMMIT_HASH"] != "abc123" {
		t.Errorf("Expected COMMIT_HASH to be 'abc123' in environment, got '%v'", envCheck2["COMMIT_HASH"])
	}
	if envCheck2["EVENT_TYPE"] != "push" {
		t.Errorf("Expected EVENT_TYPE to be 'push' in environment, got '%v'", envCheck2["EVENT_TYPE"])
	}

	// Test case 3: Task definition values should have priority over extracted values
	taskDef3 := db.Task{
		ProjectID:   1,
		TemplateID:  1,
		Environment: `{"BRANCH_NAME": "production", "EXISTING_VAR": "from_task"}`, // Conflicts with extracted BRANCH_NAME
		Params:      make(db.MapStringAnyField),
	}
	taskDef3.IntegrationID = &integration.ID

	env3 := make(map[string]any)

	if taskDef3.Environment != "" {
		if err := json.Unmarshal([]byte(taskDef3.Environment), &env3); err != nil {
			t.Fatalf("Failed to unmarshal environment: %v", err)
		}
	}

	// Add extracted environment variables only if they don't conflict with
	// existing task definition variables (task definition has higher priority)
	for k, v := range extractedEnvResults {
		if _, exists := env3[k]; !exists {
			env3[k] = v
		}
	}

	envStr3, _ := json.Marshal(env3)
	taskDef3.Environment = string(envStr3)

	// Verify that task definition values take precedence over extracted values
	var envCheck3 map[string]any
	if err := json.Unmarshal([]byte(taskDef3.Environment), &envCheck3); err != nil {
		t.Fatalf("Failed to unmarshal environment: %v", err)
	}

	// BRANCH_NAME should remain "production" from task definition, not "main" from extracted
	if envCheck3["BRANCH_NAME"] != "production" {
		t.Errorf("Expected BRANCH_NAME to be 'production' (task definition priority), got '%v'", envCheck3["BRANCH_NAME"])
	}
	// EXISTING_VAR should remain from task definition
	if envCheck3["EXISTING_VAR"] != "from_task" {
		t.Errorf("Expected EXISTING_VAR to be 'from_task', got '%v'", envCheck3["EXISTING_VAR"])
	}
	// Non-conflicting extracted values should still be added
	if envCheck3["COMMIT_HASH"] != "abc123" {
		t.Errorf("Expected COMMIT_HASH to be 'abc123' in environment, got '%v'", envCheck3["COMMIT_HASH"])
	}
	if envCheck3["EVENT_TYPE"] != "push" {
		t.Errorf("Expected EVENT_TYPE to be 'push' in environment, got '%v'", envCheck3["EVENT_TYPE"])
	}
}

// Test the Extract function to ensure it works correctly for both body and header extraction
func TestExtractBodyAndHeaderValues(t *testing.T) {
	// Create test payload with nested JSON
	payload := []byte(`{"repository": {"name": "test-repo"}, "ref": "refs/heads/main", "pusher": {"name": "johndoe"}}`)

	// Create test request with headers
	req, _ := http.NewRequest("POST", "/webhook", nil)
	req.Header.Set("X-GitHub-Event", "push")
	req.Header.Set("X-GitHub-Delivery", "12345")

	// Test various extraction scenarios
	extractValues := []db.IntegrationExtractValue{
		{
			Variable:     "REPO_NAME",
			ValueSource:  db.IntegrationExtractBodyValue,
			BodyDataType: db.IntegrationBodyDataJSON,
			Key:          "repository.name",
		},
		{
			Variable:     "GIT_REF",
			ValueSource:  db.IntegrationExtractBodyValue,
			BodyDataType: db.IntegrationBodyDataJSON,
			Key:          "ref",
		},
		{
			Variable:     "PUSHER_NAME",
			ValueSource:  db.IntegrationExtractBodyValue,
			BodyDataType: db.IntegrationBodyDataJSON,
			Key:          "pusher.name",
		},
		{
			Variable:    "GITHUB_EVENT",
			ValueSource: db.IntegrationExtractHeaderValue,
			Key:         "X-GitHub-Event",
		},
		{
			Variable:    "GITHUB_DELIVERY",
			ValueSource: db.IntegrationExtractHeaderValue,
			Key:         "X-GitHub-Delivery",
		},
		{
			Variable:     "FULL_PAYLOAD",
			ValueSource:  db.IntegrationExtractBodyValue,
			BodyDataType: db.IntegrationBodyDataString,
		},
	}

	result := Extract(extractValues, req.Header, payload)

	// Verify body JSON extractions
	if result["REPO_NAME"] != "test-repo" {
		t.Errorf("Expected REPO_NAME to be 'test-repo', got '%s'", result["REPO_NAME"])
	}
	if result["GIT_REF"] != "refs/heads/main" {
		t.Errorf("Expected GIT_REF to be 'refs/heads/main', got '%s'", result["GIT_REF"])
	}
	if result["PUSHER_NAME"] != "johndoe" {
		t.Errorf("Expected PUSHER_NAME to be 'johndoe', got '%s'", result["PUSHER_NAME"])
	}

	// Verify header extractions
	if result["GITHUB_EVENT"] != "push" {
		t.Errorf("Expected GITHUB_EVENT to be 'push', got '%s'", result["GITHUB_EVENT"])
	}
	if result["GITHUB_DELIVERY"] != "12345" {
		t.Errorf("Expected GITHUB_DELIVERY to be '12345', got '%s'", result["GITHUB_DELIVERY"])
	}

	// Verify string body extraction
	if result["FULL_PAYLOAD"] != string(payload) {
		t.Errorf("Expected FULL_PAYLOAD to match original payload")
	}
}

func TestHmacHashPayload_SHA256AndSHA512(t *testing.T) {
	payload := []byte(`{"ok":true}`)
	secret := "secret"

	assert.Equal(t,
		"f6b4a2841c93f8bf2fb8f2c13d8fb0b6c8e8019f09ee405d248daa8385fad638",
		hmacHashPayload(secret, payload, sha256.New),
	)
	assert.Equal(t,
		"ebaaedc0ee1bba33d6b35bdc16cde6f350232027278da8ec5124a1a2e7d55c07a4a2be89f1c84cb059fecb793ff0c2b9b3c3beb95299f8401d1718e3683d91d2",
		hmacHashPayload(secret, payload, sha512.New),
	)
}

func TestIsValidHmacPayload_SHA512(t *testing.T) {
	payload := []byte(`{"ok":true}`)
	secret := "secret"
	hash := hmacHashPayload(secret, payload, sha512.New)

	assert.True(t, isValidHmacPayload(secret, hash, payload, "", sha512.New))
	assert.False(t, isValidHmacPayload(secret, hash, payload, "", sha256.New))
	assert.False(t, isValidHmacPayload(secret, "deadbeef", payload, "", sha512.New))
}

// stubIntegrationService hands the endpoint or group a decrypted credential:
// the given key, or a login/password key holding password when no key is set.
// It counts the calls, so a test can see how often an auth was checked.
type stubIntegrationService struct {
	password string
	key      *db.AccessKey
	calls    int

	// failMethod is the auth method whose secret cannot be loaded, empty for none.
	failMethod db.IntegrationAuthMethod
}

func (s *stubIntegrationService) FillAuthSecret(projectID int, auth *db.IntegrationAuth) error {
	s.calls++
	if s.failMethod != "" && auth.AuthMethod == s.failMethod {
		return errors.New("secret unavailable")
	}
	if s.key != nil {
		auth.AuthSecret = *s.key
		return nil
	}
	auth.AuthSecret = db.AccessKey{
		Type:          db.AccessKeyLoginPassword,
		LoginPassword: db.LoginPassword{Password: s.password},
	}
	return nil
}

// templateProbeStore wraps a Store and records which integrations ran:
// RunIntegration reads the extract values of an integration first, for a
// template and for a workflow alike, and GetTemplate is made to fail so a
// template run stops before it needs a live task pool.
type templateProbeStore struct {
	db.Store
	getTemplateCalls int
	failTemplate     bool
	ran              []int
}

func (s *templateProbeStore) GetTemplate(projectID int, templateID int) (db.Template, error) {
	s.getTemplateCalls++
	if s.failTemplate {
		return db.Template{}, errors.New("stop before task pool")
	}
	return s.Store.GetTemplate(projectID, templateID)
}

func (s *templateProbeStore) GetIntegrationExtractValues(projectID int, params db.RetrieveQueryParams, integrationID int) ([]db.IntegrationExtractValue, error) {
	s.ran = append(s.ran, integrationID)
	return s.Store.GetIntegrationExtractValues(projectID, params, integrationID)
}

func setupHmacSha512ReceiveIntegration(t *testing.T) (*IntegrationController, *templateProbeStore, string, string) {
	t.Helper()
	const secret = "webhook-secret"
	const authHeader = "X-Signature"
	ctrl, store, alias := setupReceiveIntegration(t, db.IntegrationAuthHmacSha512, authHeader, &stubIntegrationService{password: secret})
	return ctrl, store, alias, authHeader
}

// receiveFixture is a project with one template and one endpoint behind one
// alias; tests add groups and integrations to it.
type receiveFixture struct {
	store    *templateProbeStore
	project  db.Project
	template db.Template
	endpoint db.Endpoint
	alias    string
}

// newReceiveFixture stores a project with a template and an endpoint of the
// given auth method behind the alias.
func newReceiveFixture(t *testing.T, method db.IntegrationAuthMethod, authHeader string, alias string) receiveFixture {
	t.Helper()

	base := sql.InitConfigCreateTestStore()
	store := &templateProbeStore{Store: base, failTemplate: true}

	project, err := store.CreateProject(db.Project{Name: string(method) + " project"})
	require.NoError(t, err)

	key, err := store.CreateAccessKey(db.AccessKey{
		Name:      "repo key",
		Type:      db.AccessKeyNone,
		ProjectID: &project.ID,
	})
	require.NoError(t, err)

	repo, err := store.CreateRepository(db.Repository{
		Name:      "repo",
		ProjectID: project.ID,
		GitURL:    "git@example.com:test/test.git",
		GitBranch: "main",
		SSHKeyID:  key.ID,
	})
	require.NoError(t, err)

	template, err := store.CreateTemplate(db.Template{
		Name:         "tpl",
		ProjectID:    project.ID,
		RepositoryID: repo.ID,
		Playbook:     "run.sh",
		App:          db.AppBash,
	})
	require.NoError(t, err)

	endpoint, err := store.CreateEndpoint(db.Endpoint{
		Name:            string(method) + " endpoint",
		ProjectID:       project.ID,
		IntegrationAuth: db.IntegrationAuth{AuthMethod: method, AuthHeader: authHeader},
	})
	require.NoError(t, err)

	_, err = store.CreateEndpointAlias(db.EndpointAlias{Alias: alias, ProjectID: project.ID, EndpointID: endpoint.ID})
	require.NoError(t, err)

	return receiveFixture{store: store, project: project, template: template, endpoint: endpoint, alias: alias}
}

// addGroup adds a group on the fixture's endpoint; with a method it overrides
// the endpoint's auth.
func (f receiveFixture) addGroup(t *testing.T, name string, override *db.IntegrationAuth) db.IntegrationGroup {
	t.Helper()
	group := db.IntegrationGroup{Name: name, ProjectID: f.project.ID, EndpointID: f.endpoint.ID}
	if override != nil {
		group.AuthOverride = true
		group.IntegrationAuth = *override
	}
	created, err := f.store.CreateIntegrationGroup(group)
	require.NoError(t, err)
	return created
}

// addIntegration adds a template integration to the group with the given
// header matchers (header name → expected value).
func (f receiveFixture) addIntegration(t *testing.T, group db.IntegrationGroup, name string, matchers map[string]string) db.Integration {
	t.Helper()
	integration, err := f.store.CreateIntegration(db.Integration{
		Name: name, ProjectID: f.project.ID, GroupID: group.ID, TemplateID: &f.template.ID,
	})
	require.NoError(t, err)
	for header, value := range matchers {
		_, err = f.store.CreateIntegrationMatcher(f.project.ID, db.IntegrationMatcher{
			Name: header, IntegrationID: integration.ID, MatchType: db.IntegrationMatchHeader,
			Method: db.IntegrationMatchMethodEquals, Key: header, Value: value,
		})
		require.NoError(t, err)
	}
	return integration
}

// addAlwaysIntegration adds a template integration to the group with one
// always matcher: it starts on every request the group lets through.
func (f receiveFixture) addAlwaysIntegration(t *testing.T, group db.IntegrationGroup, name string) db.Integration {
	t.Helper()
	integration := f.addIntegration(t, group, name, nil)
	_, err := f.store.CreateIntegrationMatcher(f.project.ID, db.IntegrationMatcher{
		Name: "always", IntegrationID: integration.ID, MatchType: db.IntegrationMatchAlways,
	})
	require.NoError(t, err)
	return integration
}

// setupReceiveIntegration stores a project with one integration in a group
// that inherits the endpoint's auth of the given method, and a controller
// whose integration service answers with the credential of svc.
func setupReceiveIntegration(t *testing.T, method db.IntegrationAuthMethod, authHeader string, svc *stubIntegrationService) (*IntegrationController, *templateProbeStore, string) {
	t.Helper()

	f := newReceiveFixture(t, method, authHeader, string(method)+"-alias")
	group := f.addGroup(t, "group", nil)
	f.addAlwaysIntegration(t, group, string(method)+" integration")

	ctrl := NewIntegrationController(f.store, svc, nil, nil)
	return ctrl, f.store, f.alias
}

func TestReceiveIntegration_HmacSha512_AcceptsValidSignature(t *testing.T) {
	ctrl, store, alias, authHeader := setupHmacSha512ReceiveIntegration(t)

	payload := []byte(`{"event":"deploy"}`)
	signature := hmacHashPayload("webhook-secret", payload, sha512.New)

	req := httptest.NewRequest(http.MethodPost, "/api/integrations/"+alias, bytes.NewReader(payload))
	req.Header.Set(authHeader, signature)
	req = mux.SetURLVars(req, map[string]string{"integration_alias": alias})

	w := httptest.NewRecorder()
	ctrl.ReceiveIntegration(w, req)

	assert.Equal(t, http.StatusNoContent, w.Code)
	assert.Equal(t, 1, store.getTemplateCalls, "valid hmac-sha512 must reach RunIntegration")
}

func TestReceiveIntegration_HmacSha512_RejectsInvalidSignature(t *testing.T) {
	ctrl, store, alias, authHeader := setupHmacSha512ReceiveIntegration(t)

	payload := []byte(`{"event":"deploy"}`)

	req := httptest.NewRequest(http.MethodPost, "/api/integrations/"+alias, bytes.NewReader(payload))
	req.Header.Set(authHeader, "deadbeef")
	req = mux.SetURLVars(req, map[string]string{"integration_alias": alias})

	w := httptest.NewRecorder()
	ctrl.ReceiveIntegration(w, req)

	assert.Equal(t, http.StatusNoContent, w.Code)
	assert.Equal(t, 0, store.getTemplateCalls, "invalid hmac-sha512 must not run the integration")
}

func TestApplyGitBranchParam(t *testing.T) {
	tests := []struct {
		name           string
		params         db.MapStringAnyField
		initialBranch  *string
		wantBranch     *string
		wantParamsLeft db.MapStringAnyField
	}{
		{
			name:           "moved from params onto the task",
			params:         db.MapStringAnyField{"git_branch": "feature/x", "limit": "web"},
			wantBranch:     new("feature/x"),
			wantParamsLeft: db.MapStringAnyField{"limit": "web"},
		},
		{
			name:           "overrides the static integration branch",
			params:         db.MapStringAnyField{"git_branch": "hotfix"},
			initialBranch:  new("main"),
			wantBranch:     new("hotfix"),
			wantParamsLeft: db.MapStringAnyField{},
		},
		{
			name:           "blank value is stripped and keeps the static branch",
			params:         db.MapStringAnyField{"git_branch": "  "},
			initialBranch:  new("main"),
			wantBranch:     new("main"),
			wantParamsLeft: db.MapStringAnyField{},
		},
		{
			name:           "non-string value is stripped and not applied",
			params:         db.MapStringAnyField{"git_branch": 42},
			wantParamsLeft: db.MapStringAnyField{},
		},
		{
			name:           "nothing to do without the parameter",
			params:         db.MapStringAnyField{"limit": "web"},
			wantParamsLeft: db.MapStringAnyField{"limit": "web"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			task := db.Task{Params: tt.params, GitBranch: tt.initialBranch}

			applyGitBranchParam(&task, true)

			assert.Equal(t, tt.wantBranch, task.GitBranch)
			assert.Equal(t, tt.wantParamsLeft, task.Params)
		})
	}
}

func TestApplyGitBranchParam_NilParams(t *testing.T) {
	task := db.Task{}

	applyGitBranchParam(&task, true)

	assert.Nil(t, task.GitBranch)
}

func TestGetTaskDefinitionGitBranchParam(t *testing.T) {
	integration := db.Integration{ID: 1, ProjectID: 2, TemplateID: new(3)}
	payload := []byte(`{"ref":"release/1.0"}`)

	task, err := GetTaskDefinition(integration, payload, http.Header{}, func(int, int) ([]db.IntegrationExtractValue, error) {
		return []db.IntegrationExtractValue{{
			VariableType: db.IntegrationVariableTaskParam,
			ValueSource:  db.IntegrationExtractBodyValue,
			BodyDataType: db.IntegrationBodyDataJSON,
			Key:          "ref",
			Variable:     db.TaskParamGitBranch,
		}}, nil
	})

	require.NoError(t, err)
	assert.Nil(t, task.GitBranch)
	assert.Equal(t, "release/1.0", task.Params[db.TaskParamGitBranch])
}

// receivedCalls returns the call history recorded for the alias's project.
func receivedCalls(t *testing.T, store db.Store, alias string) []db.IntegrationCall {
	t.Helper()
	endpoint, err := store.GetEndpointByAlias(alias)
	require.NoError(t, err)

	calls, err := store.GetIntegrationCalls(endpoint.ProjectID, db.RetrieveQueryParams{}, "", nil, false)
	require.NoError(t, err)
	return calls
}

// send posts payload to the alias and returns the response.
func send(ctrl *IntegrationController, alias string, payload string, headers map[string]string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodPost, "/api/integrations/"+alias, bytes.NewReader([]byte(payload)))
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	req = mux.SetURLVars(req, map[string]string{"integration_alias": alias})
	w := httptest.NewRecorder()
	ctrl.ReceiveIntegration(w, req)
	return w
}

func TestReceiveIntegration_RecordsRejectedCall(t *testing.T) {
	ctrl, store, alias, authHeader := setupHmacSha512ReceiveIntegration(t)

	send(ctrl, alias, `{}`, map[string]string{authHeader: "deadbeef"})

	calls := receivedCalls(t, store, alias)
	require.Len(t, calls, 1)
	assert.Equal(t, db.IntegrationCallUnauthorized, calls[0].Outcome)
	assert.Equal(t, "Invalid HMAC-SHA512 signature", calls[0].Reason)
	assert.Equal(t, alias, calls[0].Alias)
	assert.Equal(t, http.MethodPost, calls[0].Method)
	assert.Equal(t, "192.0.2.1", calls[0].SourceIP)
	assert.Nil(t, calls[0].TaskID)
	assert.Equal(t, 2, calls[0].RequestSize)
	require.NotNil(t, calls[0].IntegrationID, "the call is filed under the integration it was meant for")
	assert.Equal(t, "hmac-sha512 integration", calls[0].IntegrationName)

	call, err := store.GetIntegrationCall(calls[0].ProjectID, calls[0].ID)
	require.NoError(t, err)
	assert.Nil(t, call.RequestBody, "a caller that failed auth does not get its body stored")
}

// A group that refuses the request records the refusal for each of its
// integrations, so the history can be filtered by any of them.
func TestReceiveIntegration_RecordsRejectedCallForEveryIntegrationOfTheGroup(t *testing.T) {
	f := newReceiveFixture(t, db.IntegrationAuthToken, "X-Token", "token-alias")
	group := f.addGroup(t, "group", nil)
	first := f.addAlwaysIntegration(t, group, "first")
	second := f.addAlwaysIntegration(t, group, "second")

	svc := &stubIntegrationService{key: &db.AccessKey{Type: db.AccessKeyString, String: "s3cret"}}
	ctrl := NewIntegrationController(f.store, svc, nil, nil)

	send(ctrl, f.alias, `{}`, map[string]string{"X-Token": "wrong"})

	calls := receivedCalls(t, f.store, f.alias)
	require.Len(t, calls, 2)

	var ids []int
	for _, call := range calls {
		assert.Equal(t, db.IntegrationCallUnauthorized, call.Outcome)
		assert.Equal(t, "Invalid verification token", call.Reason)
		require.NotNil(t, call.IntegrationID)
		ids = append(ids, *call.IntegrationID)
	}
	assert.ElementsMatch(t, []int{first.ID, second.ID}, ids)
	assert.Equal(t, 1, svc.calls, "the endpoint's auth is still checked once")
	assert.Empty(t, f.store.ran)
}

// The template lookup is stubbed to fail, which is the last step before the
// task pool: the call must be recorded with the reason the start failed.
func TestReceiveIntegration_RecordsFailedStart(t *testing.T) {
	ctrl, store, alias, authHeader := setupHmacSha512ReceiveIntegration(t)

	payload := `{"event":"deploy"}`
	send(ctrl, alias, payload, map[string]string{authHeader: hmacHashPayload("webhook-secret", []byte(payload), sha512.New)})

	calls := receivedCalls(t, store, alias)
	require.Len(t, calls, 1)
	assert.Equal(t, db.IntegrationCallError, calls[0].Outcome)
	assert.Equal(t, "Failed to retrieve the template", calls[0].Reason)
	assert.Nil(t, calls[0].TaskID)
}

// An integration whose matchers refuse the request is recorded as skipped.
func TestReceiveIntegration_RecordsSkippedCall(t *testing.T) {
	f := newReceiveFixture(t, db.IntegrationAuthNone, "", "skip-alias")
	group := f.addGroup(t, "group", nil)
	integration := f.addIntegration(t, group, "push only", map[string]string{"X-Event": "push"})

	ctrl := NewIntegrationController(f.store, &stubIntegrationService{}, nil, nil)

	send(ctrl, f.alias, `{}`, map[string]string{"X-Event": "ping"})

	calls := receivedCalls(t, f.store, f.alias)
	require.Len(t, calls, 1)
	assert.Equal(t, db.IntegrationCallSkipped, calls[0].Outcome)
	assert.Equal(t, "No matcher matched the request", calls[0].Reason)
	require.NotNil(t, calls[0].IntegrationID)
	assert.Equal(t, integration.ID, *calls[0].IntegrationID)
	assert.Empty(t, f.store.ran)
}

// A real alias that starts nothing must still show up in the history — that is
// the case a webhook author debugs. An unknown alias stays unrecorded.
func TestReceiveIntegration_RecordsAliasThatMatchedNothing(t *testing.T) {
	f := newReceiveFixture(t, db.IntegrationAuthNone, "", "empty-endpoint-alias")
	// A group without integrations starts nothing either.
	f.addGroup(t, "empty group", nil)

	ctrl := NewIntegrationController(f.store, &stubIntegrationService{}, nil, nil)

	w := send(ctrl, f.alias, `{}`, nil)
	assert.Equal(t, http.StatusNoContent, w.Code)

	w = send(ctrl, "alias-that-does-not-exist", `{}`, nil)
	assert.Equal(t, http.StatusNoContent, w.Code)

	calls, err := f.store.GetIntegrationCalls(f.project.ID, db.RetrieveQueryParams{}, "", nil, false)
	require.NoError(t, err)
	require.Len(t, calls, 1, "only the real alias is recorded")
	assert.Equal(t, db.IntegrationCallSkipped, calls[0].Outcome)
	assert.Equal(t, "The endpoint has no integrations", calls[0].Reason)
	assert.Equal(t, f.alias, calls[0].Alias)
	assert.Nil(t, calls[0].IntegrationID)
}

// An endpoint that starts nothing still checks its auth: a caller who fails
// it is recorded as refused, and its body is not kept.
func TestReceiveIntegration_RecordsRejectedCallOfAnEmptyEndpoint(t *testing.T) {
	f := newReceiveFixture(t, db.IntegrationAuthToken, "X-Token", "empty-token-alias")

	svc := &stubIntegrationService{key: &db.AccessKey{Type: db.AccessKeyString, String: "s3cret"}}
	ctrl := NewIntegrationController(f.store, svc, nil, nil)

	send(ctrl, f.alias, `{"secret":"payload"}`, map[string]string{"X-Token": "wrong"})

	calls := receivedCalls(t, f.store, f.alias)
	require.Len(t, calls, 1)
	assert.Equal(t, db.IntegrationCallUnauthorized, calls[0].Outcome)
	assert.Equal(t, "Invalid verification token", calls[0].Reason)
	assert.Nil(t, calls[0].IntegrationID)

	call, err := f.store.GetIntegrationCall(f.project.ID, calls[0].ID)
	require.NoError(t, err)
	assert.Nil(t, call.RequestBody)
}

// One alias can fan out to several integrations. A failure on one must not hide
// the rest from the history, nor stop them from running.
func TestReceiveIntegration_FailureOnOneIntegrationDoesNotHideTheOthers(t *testing.T) {
	f := newReceiveFixture(t, db.IntegrationAuthNone, "", "fan-out-alias")

	// The first group checks the request with its own secret, which cannot be
	// loaded; the second inherits the endpoint's auth.
	brokenGroup := f.addGroup(t, "broken", &db.IntegrationAuth{AuthMethod: db.IntegrationAuthToken, AuthHeader: "X-Token"})
	broken := f.addAlwaysIntegration(t, brokenGroup, "broken")
	healthy := f.addAlwaysIntegration(t, f.addGroup(t, "healthy", nil), "healthy")

	ctrl := NewIntegrationController(f.store, &stubIntegrationService{failMethod: db.IntegrationAuthToken}, nil, nil)

	w := send(ctrl, f.alias, `{}`, nil)

	assert.Equal(t, http.StatusNoContent, w.Code)

	calls, err := f.store.GetIntegrationCalls(f.project.ID, db.RetrieveQueryParams{}, "", nil, false)
	require.NoError(t, err)
	require.Len(t, calls, 2, "both integrations are recorded, not just the one that failed")

	byIntegration := map[int]db.IntegrationCall{}
	for _, call := range calls {
		require.NotNil(t, call.IntegrationID)
		byIntegration[*call.IntegrationID] = call
	}

	assert.Equal(t, db.IntegrationCallError, byIntegration[broken.ID].Outcome)
	assert.Equal(t, "Could not load the auth secret", byIntegration[broken.ID].Reason)

	// The healthy one got as far as its template, which the fixture makes fail.
	assert.Equal(t, []int{healthy.ID}, f.store.ran)
	assert.Equal(t, "Failed to retrieve the template", byIntegration[healthy.ID].Reason)
}

// The body is the part of a call someone debugging a webhook needs most — and
// it must reach the row of an alias that started nothing, too.
func TestReceiveIntegration_RecordsRequestBody(t *testing.T) {
	f := newReceiveFixture(t, db.IntegrationAuthNone, "", "body-alias")

	ctrl := NewIntegrationController(f.store, &stubIntegrationService{}, nil, nil)

	payload := `{"ref":"refs/heads/main","after":"abc123"}`
	send(ctrl, f.alias, payload, map[string]string{"X-Hub-Signature-256": "sha256=must-not-be-stored"})

	calls, err := f.store.GetIntegrationCalls(f.project.ID, db.RetrieveQueryParams{}, "", nil, false)
	require.NoError(t, err)
	require.Len(t, calls, 1)
	assert.Equal(t, len(payload), calls[0].RequestSize)

	call, err := f.store.GetIntegrationCall(f.project.ID, calls[0].ID)
	require.NoError(t, err)
	require.NotNil(t, call.RequestBody)
	assert.Equal(t, payload, *call.RequestBody)
	assert.NotContains(t, *call.RequestBody, "must-not-be-stored", "headers carry the secret and are not kept")
}

// receive posts payload to the integration alias with the given headers and
// returns the status and whether the integration ran (reached GetTemplate).
func receive(t *testing.T, ctrl *IntegrationController, store *templateProbeStore, alias string, payload []byte, headers map[string]string, basic *[2]string) (int, bool) {
	t.Helper()
	before := store.getTemplateCalls
	req := httptest.NewRequest(http.MethodPost, "/api/integrations/"+alias, bytes.NewReader(payload))
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	if basic != nil {
		req.SetBasicAuth(basic[0], basic[1])
	}
	req = mux.SetURLVars(req, map[string]string{"integration_alias": alias})
	w := httptest.NewRecorder()
	ctrl.ReceiveIntegration(w, req)
	return w.Code, store.getTemplateCalls > before
}

// A string key is a single secret, which is all the token and HMAC methods
// compare against; it must work exactly like the password of a
// login/password key.
func TestReceiveIntegration_StringKeyAsAuthSecret(t *testing.T) {
	payload := []byte(`{"event":"deploy"}`)
	stringKey := &db.AccessKey{Name: "hook secret", Type: db.AccessKeyString, String: "webhook-secret"}

	tests := []struct {
		name    string
		method  db.IntegrationAuthMethod
		header  string
		valid   map[string]string
		invalid map[string]string
	}{
		{
			name:   "token",
			method: db.IntegrationAuthToken, header: "X-Token",
			valid:   map[string]string{"X-Token": "webhook-secret"},
			invalid: map[string]string{"X-Token": "wrong"},
		},
		{
			name:   "hmac sha256",
			method: db.IntegrationAuthHmac, header: "X-Signature",
			valid:   map[string]string{"X-Signature": hmacHashPayload("webhook-secret", payload, sha256.New)},
			invalid: map[string]string{"X-Signature": "deadbeef"},
		},
		{
			name:   "hmac sha512",
			method: db.IntegrationAuthHmacSha512, header: "X-Signature",
			valid:   map[string]string{"X-Signature": hmacHashPayload("webhook-secret", payload, sha512.New)},
			invalid: map[string]string{"X-Signature": "deadbeef"},
		},
		{
			name:    "github",
			method:  db.IntegrationAuthGitHub,
			valid:   map[string]string{"X-Hub-Signature-256": "sha256=" + hmacHashPayload("webhook-secret", payload, sha256.New)},
			invalid: map[string]string{"X-Hub-Signature-256": "sha256=deadbeef"},
		},
		{
			name:    "bitbucket",
			method:  db.IntegrationAuthBitbucket,
			valid:   map[string]string{"x-hub-signature": "sha256=" + hmacHashPayload("webhook-secret", payload, sha256.New)},
			invalid: map[string]string{"x-hub-signature": "sha256=deadbeef"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl, store, alias := setupReceiveIntegration(t, tt.method, tt.header, &stubIntegrationService{key: stringKey})

			code, ran := receive(t, ctrl, store, alias, payload, tt.valid, nil)
			assert.Equal(t, http.StatusNoContent, code)
			assert.True(t, ran, "a request signed with the string key must run the integration")

			code, ran = receive(t, ctrl, store, alias, payload, tt.invalid, nil)
			assert.Equal(t, http.StatusNoContent, code)
			assert.False(t, ran, "a wrong secret must not run the integration")
		})
	}
}

// BasicAuth compares a login and a password; a string key has no login, so
// it can never authenticate such a request, whatever the client sends.
func TestReceiveIntegration_Basic_RejectsStringKey(t *testing.T) {
	payload := []byte(`{"event":"deploy"}`)
	stringKey := &db.AccessKey{Name: "hook secret", Type: db.AccessKeyString, String: "pw"}
	ctrl, store, alias := setupReceiveIntegration(t, db.IntegrationAuthBasic, "", &stubIntegrationService{key: stringKey})

	for _, creds := range []*[2]string{{"", "pw"}, {"pw", "pw"}, {"bob", "pw"}} {
		code, ran := receive(t, ctrl, store, alias, payload, nil, creds)
		assert.Equal(t, http.StatusNoContent, code)
		assert.False(t, ran, "basic auth with a string key must never run the integration (login %q)", creds[0])
	}

	// The same request with a login/password key is accepted.
	loginKey := &db.AccessKey{Name: "hook secret", Type: db.AccessKeyLoginPassword, LoginPassword: db.LoginPassword{Login: "bob", Password: "pw"}}
	ctrl, store, alias = setupReceiveIntegration(t, db.IntegrationAuthBasic, "", &stubIntegrationService{key: loginKey})
	_, ran := receive(t, ctrl, store, alias, payload, nil, &[2]string{"bob", "pw"})
	assert.True(t, ran)
}
