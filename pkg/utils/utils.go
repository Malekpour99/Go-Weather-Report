package utils

import (
	"reflect"
)

// BuildUpdateMap dynamically builds a map[string]any from any struct
// by including only non-nil pointer fields based on their JSON tags.
func BuildUpdateMap(input any) map[string]any {
	result := make(map[string]any)

	val := reflect.ValueOf(input)
	if val.Kind() == reflect.Ptr {
		val = val.Elem()
	}
	typ := val.Type()

	for i := 0; i < val.NumField(); i++ {
		field := val.Field(i)
		fieldType := typ.Field(i)
		jsonTag := fieldType.Tag.Get("json")

		// Only consider exported fields with JSON tags
		if jsonTag == "" || jsonTag == "-" {
			continue
		}

		// Only add non-nil pointer fields
		if field.Kind() == reflect.Ptr && !field.IsNil() {
			result[jsonTag] = field.Elem().Interface()
		}
	}

	return result
}
