package project

import (
	"encoding/json"
	"reflect"
	"testing"
	"time"

	"github.com/semaphoreui/semaphore/db"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func Test_MarshalValue_NilPointer_ReturnsNil(t *testing.T) {
	var ptr *int
	result, err := marshalValue(reflect.ValueOf(ptr))
	assert.NoError(t, err)
	assert.Nil(t, result)
}

func Test_MarshalValue_StructWithFields_ReturnsMap(t *testing.T) {
	type TestStruct struct {
		Field1 string `backup:"field1"`
		Field2 int    `backup:"field2"`
	}
	testStruct := TestStruct{Field1: "value1", Field2: 42}
	result, err := marshalValue(reflect.ValueOf(testStruct))
	assert.NoError(t, err)
	expected := map[string]any{"field1": "value1", "field2": 42}
	assert.Equal(t, expected, result)
}

func Test_MarshalValue_Slice_ReturnsSlice(t *testing.T) {
	slice := []int{1, 2, 3}
	result, err := marshalValue(reflect.ValueOf(slice))
	assert.NoError(t, err)
	expected := []any{1, 2, 3}
	assert.Equal(t, expected, result)
}

func Test_MarshalValue_Runner_ExcludesSecrets(t *testing.T) {
	regToken := "reg-secret"
	runner := db.Runner{
		ID:                    7,
		Name:                  "runner-1",
		Token:                 "super-secret-token",
		RegistrationTokenHash: &regToken,
		Webhook:               "https://example.com/hook",
	}

	result, err := marshalValue(reflect.ValueOf(runner))
	assert.NoError(t, err)

	m, ok := result.(map[string]any)
	assert.True(t, ok)

	// Authentication secrets must never be present in a project backup.
	assert.NotContains(t, m, "token")
	assert.NotContains(t, m, "registration_token")
	assert.NotContains(t, m, "registration_token_expires_at")

	// Non-secret fields are still exported.
	assert.Equal(t, "runner-1", m["name"])
	assert.Equal(t, "https://example.com/hook", m["webhook"])
}

func Test_UnmarshalValueWithBackupTags_StructWithFields_SetsFields(t *testing.T) {
	type TestStruct struct {
		//Field1     string               `backup:"field1"`
		//Field2     int                  `backup:"field2"`
		TaskParams db.MapStringAnyField `backup:"task_params"`
	}
	data := map[string]any{
		//"field1": "value1",
		//"field2": 42,
		"task_params": map[string]any{
			"allow_debug": true,
			"skip_tags":   []string{"123"},
		},
	}
	var testStruct TestStruct
	err := unmarshalValueWithBackupTags(data, reflect.ValueOf(&testStruct).Elem())
	assert.NoError(t, err)
	//assert.Equal(t, "value1", testStruct.Field1)
	//assert.Equal(t, 42, testStruct.Field2)
}
func Test_UnmarshalValueWithBackupTags_Slice_SetsElements(t *testing.T) {
	data := []any{1, 2, 3}
	var slice []int
	err := unmarshalValueWithBackupTags(data, reflect.ValueOf(&slice).Elem())
	assert.NoError(t, err)
	expected := []int{1, 2, 3}
	assert.Equal(t, expected, slice)
}

func Test_UnmarshalValueWithBackupTags_Map_SetsEntries(t *testing.T) {
	data := map[string]any{"key1": "value1", "key2": "value2"}
	var m map[string]string
	err := unmarshalValueWithBackupTags(data, reflect.ValueOf(&m).Elem())
	assert.NoError(t, err)
	expected := map[string]string{"key1": "value1", "key2": "value2"}
	assert.Equal(t, expected, m)
}
func Test_SetBasicType_InvalidType_ReturnsError(t *testing.T) {
	var v reflect.Value
	err := setBasicType("string", v)
	assert.Error(t, err)
}

func Test_ToFloat64_ValidInt_ReturnsFloat64(t *testing.T) {
	result, ok := toFloat64(42)
	assert.True(t, ok)
	assert.Equal(t, 42.0, result)
}

func Test_ToFloat64_InvalidType_ReturnsFalse(t *testing.T) {
	_, ok := toFloat64("string")
	assert.False(t, ok)
}

// A survey variable's default value keeps its shape (a string, a list for a
// select variable) through a backup, for templates and workflows alike.
func TestBackupMarshal_SurveyDefaultValue(t *testing.T) {
	type holder struct {
		Vars []db.SurveyVar `backup:"survey_vars"`
	}

	var selectDefault db.SurveyVarDefaultValue
	require.NoError(t, json.Unmarshal([]byte(`["a","b"]`), &selectDefault))

	in := holder{Vars: []db.SurveyVar{
		{Name: "tag", Title: "Tag", DefaultValue: &db.SurveyVarDefaultValue{Values: []string{"v1"}}},
		{Name: "subnets", Title: "Subnets", Type: db.SurveyVarSelect, DefaultValue: &selectDefault},
		{Name: "none", Title: "None"},
	}}

	data, err := marshalValue(reflect.ValueOf(in))
	require.NoError(t, err)
	vars := data.(map[string]any)["survey_vars"].([]any)
	assert.Equal(t, "v1", vars[0].(map[string]any)["default_value"])
	assert.Equal(t, []any{"a", "b"}, vars[1].(map[string]any)["default_value"])
	assert.NotContains(t, vars[2].(map[string]any), "default_value")

	// Through JSON text, as a backup file is.
	raw, err := json.Marshal(data)
	require.NoError(t, err)
	var decoded any
	require.NoError(t, json.Unmarshal(raw, &decoded))

	var out holder
	require.NoError(t, unmarshalValueWithBackupTags(decoded, reflect.ValueOf(&out).Elem()))
	require.Len(t, out.Vars, 3)
	assert.Equal(t, []string{"v1"}, out.Vars[0].DefaultValue.Values)
	assert.False(t, out.Vars[0].DefaultValue.IsArray())
	assert.Equal(t, []string{"a", "b"}, out.Vars[1].DefaultValue.Values)
	assert.True(t, out.Vars[1].DefaultValue.IsArray())
	assert.Nil(t, out.Vars[2].DefaultValue)
}

// The time of a "run at" schedule survives a backup and a restore.
func TestBackupMarshal_ScheduleRunAt(t *testing.T) {
	runAt := time.Date(2026, 12, 24, 1, 31, 49, 0, time.UTC)
	in := BackupSchedule{Schedule: db.Schedule{
		Name:   "once",
		Type:   db.ScheduleTypeRunAt,
		Active: true,
		RunAt:  &runAt,
	}}

	data, err := marshalValue(reflect.ValueOf(in))
	require.NoError(t, err)
	assert.Equal(t, "2026-12-24T01:31:49Z", data.(map[string]any)["run_at"])

	// Through JSON text, as a backup file is.
	raw, err := json.Marshal(data)
	require.NoError(t, err)
	var decoded any
	require.NoError(t, json.Unmarshal(raw, &decoded))

	var out BackupSchedule
	require.NoError(t, unmarshalValueWithBackupTags(decoded, reflect.ValueOf(&out).Elem()))
	require.NotNil(t, out.RunAt)
	assert.True(t, runAt.Equal(*out.RunAt))
}

// A backup written before times were kept has "run_at": {} and still restores.
func TestBackupMarshal_ScheduleRunAtEmptyObject(t *testing.T) {
	var decoded any
	require.NoError(t, json.Unmarshal([]byte(`{"name":"once","type":"run_at","run_at":{}}`), &decoded))

	var out BackupSchedule
	require.NoError(t, unmarshalValueWithBackupTags(decoded, reflect.ValueOf(&out).Elem()))
	assert.Equal(t, "once", out.Name)
	require.NotNil(t, out.RunAt)
	assert.True(t, out.RunAt.IsZero())
}
