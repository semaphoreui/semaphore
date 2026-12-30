package project

import (
	"encoding/json"
	"fmt"
	"reflect"
	"time"

	"github.com/semaphoreui/semaphore/db"
)

// surveyDefaultValueType keeps its values in untagged fields and defines the
// JSON shape itself (a string or a list of strings), so the backup goes
// through its JSON codec instead of walking its fields.
var surveyDefaultValueType = reflect.TypeOf(db.SurveyVarDefaultValue{})

func marshalValue(v reflect.Value) (any, error) {
	// Handle pointers
	if v.Kind() == reflect.Pointer {
		if v.IsNil() {
			return nil, nil
		}
		return marshalValue(v.Elem())
	}

	// time.Time has no exported fields, so walking it would write {}; its JSON
	// codec writes an RFC 3339 string instead.
	if v.Type() == surveyDefaultValueType || v.Type() == reflect.TypeFor[time.Time]() {
		raw, err := json.Marshal(v.Interface())
		if err != nil {
			return nil, err
		}
		var out any
		if err = json.Unmarshal(raw, &out); err != nil {
			return nil, err
		}
		return out, nil
	}

	// Handle structs
	if v.Kind() == reflect.Struct {
		typeOfV := v.Type()
		result := make(map[string]any)

		for i := 0; i < v.NumField(); i++ {
			fieldValue := v.Field(i)
			fieldType := typeOfV.Field(i)

			// Handle anonymous fields (embedded structs)
			if fieldType.Anonymous {
				embeddedValue, err := marshalValue(fieldValue)
				if err != nil {
					return nil, err
				}
				if embeddedMap, ok := embeddedValue.(map[string]any); ok {
					// Merge embedded struct fields into parent result map
					for k, v := range embeddedMap {
						result[k] = v
					}
				}
				continue
			}

			tag, legacy := backupTag(fieldType)
			if tag == "-" || legacy {
				continue // Skip fields with backup:"-" and legacy fields, which are only read
			}

			// Check if the field should be backed up
			if tag == "" {
				// Get the field name from the "db" tag
				tag = fieldType.Tag.Get("db")
				if tag == "" || tag == "-" {
					continue // Skip if "db" tag is empty or "-"
				}
			}

			// Recursively process the field value
			value, err := marshalValue(fieldValue)
			if err != nil {
				return nil, err
			}

			if value == nil {
				continue
			}

			result[tag] = value
		}
		return result, nil
	}

	// Handle slices and arrays
	if v.Kind() == reflect.Slice || v.Kind() == reflect.Array {
		if v.IsNil() {
			return make([]any, 0), nil
		}
		var result = make([]any, 0)
		for i := 0; i < v.Len(); i++ {
			elemValue, err := marshalValue(v.Index(i))
			if err != nil {
				return nil, err
			}
			result = append(result, elemValue)
		}
		return result, nil
	}

	// Handle maps
	if v.Kind() == reflect.Map {
		if v.IsNil() {
			return make(map[string]any), nil
		}
		result := make(map[string]any)
		for _, key := range v.MapKeys() {
			// Assuming the key is a string
			mapKey := fmt.Sprintf("%v", key.Interface())
			mapValue, err := marshalValue(v.MapIndex(key))
			if err != nil {
				return nil, err
			}
			result[mapKey] = mapValue
		}
		return result, nil
	}

	// Handle other types (int, string, etc.)
	return v.Interface(), nil
}

func setBasicType(data any, v reflect.Value) error {
	if !v.CanSet() {
		return fmt.Errorf("cannot set value")
	}

	switch v.Kind() {
	case reflect.Bool:
		b, ok := data.(bool)
		if !ok {
			return fmt.Errorf("expected bool for field, got %T", data)
		}
		v.SetBool(b)
	case reflect.String:
		s, ok := data.(string)
		if !ok {
			return fmt.Errorf("expected string for field, got %T", data)
		}
		v.SetString(s)
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		n, ok := toFloat64(data)
		if !ok {
			return fmt.Errorf("expected number for field, got %T", data)
		}
		v.SetInt(int64(n))
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		n, ok := toFloat64(data)
		if !ok {
			return fmt.Errorf("expected number for field, got %T", data)
		}
		v.SetUint(uint64(n))
	case reflect.Float32, reflect.Float64:
		n, ok := toFloat64(data)
		if !ok {
			return fmt.Errorf("expected number for field, got %T", data)
		}
		v.SetFloat(n)
	default:
		return fmt.Errorf("unsupported kind %v", v.Kind())
	}
	return nil
}

func toFloat64(data any) (float64, bool) {
	switch n := data.(type) {
	case float64:
		return n, true
	case float32:
		return float64(n), true
	case int:
		return float64(n), true
	case int64:
		return float64(n), true
	case int32:
		return float64(n), true
	case int16:
		return float64(n), true
	case int8:
		return float64(n), true
	case uint:
		return float64(n), true
	case uint64:
		return float64(n), true
	case uint32:
		return float64(n), true
	case uint16:
		return float64(n), true
	case uint8:
		return float64(n), true
	default:
		return 0, false
	}
}

func unmarshalValueWithBackupTags(data any, v reflect.Value) error {
	// Handle pointers
	if v.Kind() == reflect.Pointer {
		// Initialize pointer if it's nil
		if v.IsNil() {
			v.Set(reflect.New(v.Type().Elem()))
		}
		return unmarshalValueWithBackupTags(data, v.Elem())
	}

	if v.Type() == reflect.TypeFor[time.Time]() {
		// Older backups wrote every time as {}; read it as before, a zero time.
		if m, ok := data.(map[string]any); ok && len(m) == 0 {
			return nil
		}
	}

	if v.Type() == surveyDefaultValueType || v.Type() == reflect.TypeFor[time.Time]() {
		raw, err := json.Marshal(data)
		if err != nil {
			return err
		}
		if !v.CanAddr() {
			return fmt.Errorf("cannot set %v", v.Type())
		}
		return v.Addr().Interface().(json.Unmarshaler).UnmarshalJSON(raw)
	}

	// Handle structs
	if v.Kind() == reflect.Struct {
		// Data should be a map
		m, ok := data.(map[string]any)
		if !ok {
			return fmt.Errorf("expected object for struct, got %T", data)
		}
		return unmarshalStructWithBackupTags(m, v)
	}

	// Handle slices and arrays
	if v.Kind() == reflect.Slice {
		dataSlice, ok := data.([]any)
		if !ok {
			return fmt.Errorf("expected array for slice, got %T", data)
		}
		slice := reflect.MakeSlice(v.Type(), len(dataSlice), len(dataSlice))
		for i := 0; i < len(dataSlice); i++ {
			elem := slice.Index(i)
			if err := unmarshalValueWithBackupTags(dataSlice[i], elem); err != nil {
				return err
			}
		}
		v.Set(slice)
		return nil
	}

	if v.Type() == reflect.TypeOf(db.MapStringAnyField{}) {
		// Data should be a map
		m, ok := data.(map[string]any)
		if !ok {
			return fmt.Errorf("expected object for map[string]interface{}, got %T", data)
		}
		v.Set(reflect.ValueOf(db.MapStringAnyField(m)))
		return nil
	}

	// Handle maps
	if v.Kind() == reflect.Map {
		dataMap, ok := data.(map[string]any)
		if !ok {
			return fmt.Errorf("expected object for map, got %T", data)
		}
		mapType := v.Type()
		mapValue := reflect.MakeMap(mapType)
		for key, value := range dataMap {
			keyVal := reflect.ValueOf(key).Convert(mapType.Key())
			valVal := reflect.New(mapType.Elem()).Elem()
			if err := unmarshalValueWithBackupTags(value, valVal); err != nil {
				return err
			}
			mapValue.SetMapIndex(keyVal, valVal)
		}
		v.Set(mapValue)
		return nil
	}

	// Handle basic types
	return setBasicType(data, v)
}

func unmarshalStructWithBackupTags(data map[string]any, v reflect.Value) error {
	t := v.Type()

	for i := 0; i < v.NumField(); i++ {
		fieldType := t.Field(i)
		fieldValue := v.Field(i)

		// Handle anonymous fields (embedded structs)
		if fieldType.Anonymous {
			// Pass the entire data map to the embedded struct
			if err := unmarshalStructWithBackupTags(data, fieldValue); err != nil {
				return err
			}
			continue
		}

		// Skip fields with backup:"-"; a legacy field is read like any other.
		tag, _ := backupTag(fieldType)

		if tag == "-" {
			continue
		}

		// Determine the JSON key to use
		var jsonKey string
		if tag != "" {
			jsonKey = tag
		} else {
			dbTag := fieldType.Tag.Get("db")
			if dbTag != "" && dbTag != "-" {
				jsonKey = dbTag
			} else {
				continue // Skip if no backup or db tag
			}
		}

		// Check if the key exists in the data
		if value, ok := data[jsonKey]; ok {
			if !fieldValue.CanSet() {
				continue // Skip fields that cannot be set
			}
			if value == nil {
				continue
			}
			if err := unmarshalValueWithBackupTags(value, fieldValue); err != nil {
				return err
			}
		}
	}

	return nil
}
