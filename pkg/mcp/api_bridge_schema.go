package mcp

import (
	"reflect"
	"strings"

	"github.com/invopop/jsonschema"
)

const mcpInputSchemaMaxDepth = 6

// BuildMCPInputSchemaFromRequestType builds the json schema of tool arguments from the web api request model,
// it reads the "form" tags (for query string requests) or the "json" tags (for json body requests),
// and marks the fields which have "required" binding as required
func BuildMCPInputSchemaFromRequestType(requestType reflect.Type, useFormTag bool) *jsonschema.Schema {
	for requestType.Kind() == reflect.Pointer {
		requestType = requestType.Elem()
	}

	if requestType.Kind() != reflect.Struct {
		return &jsonschema.Schema{
			Type: "object",
		}
	}

	return buildObjectSchema(requestType, useFormTag, 0)
}

func buildObjectSchema(structType reflect.Type, useFormTag bool, depth int) *jsonschema.Schema {
	schema := &jsonschema.Schema{
		Type:       "object",
		Properties: jsonschema.NewProperties(),
	}

	appendStructFields(schema, structType, useFormTag, depth)

	return schema
}

func appendStructFields(schema *jsonschema.Schema, structType reflect.Type, useFormTag bool, depth int) {
	for i := 0; i < structType.NumField(); i++ {
		field := structType.Field(i)

		if !field.IsExported() && !field.Anonymous {
			continue
		}

		tagName := "json"

		if useFormTag {
			tagName = "form"
		}

		tag, hasTag := field.Tag.Lookup(tagName)

		if field.Anonymous && !hasTag {
			fieldType := field.Type

			for fieldType.Kind() == reflect.Pointer {
				fieldType = fieldType.Elem()
			}

			if fieldType.Kind() == reflect.Struct {
				appendStructFields(schema, fieldType, useFormTag, depth)
			}

			continue
		}

		if !hasTag || tag == "-" {
			continue
		}

		tagParts := strings.Split(tag, ",")
		name := tagParts[0]

		if name == "" {
			continue
		}

		asString := false

		for _, option := range tagParts[1:] {
			if option == "string" {
				asString = true
			}
		}

		fieldSchema := buildFieldSchema(field.Type, useFormTag, asString, depth+1)

		if binding := field.Tag.Get("binding"); binding != "" {
			fieldSchema.Description = "Validation: " + binding
		}

		schema.Properties.Set(name, fieldSchema)

		if isRequiredBinding(field.Tag.Get("binding")) {
			schema.Required = append(schema.Required, name)
		}
	}
}

func buildFieldSchema(fieldType reflect.Type, useFormTag bool, asString bool, depth int) *jsonschema.Schema {
	for fieldType.Kind() == reflect.Pointer {
		fieldType = fieldType.Elem()
	}

	if asString && fieldType.Kind() != reflect.Slice && fieldType.Kind() != reflect.Array {
		return &jsonschema.Schema{
			Type: "string",
		}
	}

	switch fieldType.Kind() {
	case reflect.Bool:
		return &jsonschema.Schema{Type: "boolean"}
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return &jsonschema.Schema{Type: "integer"}
	case reflect.Float32, reflect.Float64:
		return &jsonschema.Schema{Type: "number"}
	case reflect.String:
		return &jsonschema.Schema{Type: "string"}
	case reflect.Slice, reflect.Array:
		if useFormTag {
			return &jsonschema.Schema{
				Type:        "array",
				Description: "Items are joined by comma in the query",
				Items:       buildFieldSchema(fieldType.Elem(), useFormTag, false, depth+1),
			}
		}

		return &jsonschema.Schema{
			Type:  "array",
			Items: buildFieldSchema(fieldType.Elem(), useFormTag, false, depth+1),
		}
	case reflect.Map:
		return &jsonschema.Schema{Type: "object"}
	case reflect.Struct:
		if depth > mcpInputSchemaMaxDepth {
			return &jsonschema.Schema{Type: "object"}
		}

		return buildObjectSchema(fieldType, useFormTag, depth)
	default:
		return &jsonschema.Schema{}
	}
}

func isRequiredBinding(binding string) bool {
	for _, rule := range strings.Split(binding, ",") {
		if strings.TrimSpace(rule) == "required" {
			return true
		}
	}

	return false
}
