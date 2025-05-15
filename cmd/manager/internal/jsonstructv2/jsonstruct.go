package jsontostructv2

import (
	"encoding/json"
	"fmt"
	"math"
	"reflect"
	"regexp"
	"sort"
	"strings"
)

// Generator holds the configuration and state for generating Go structs from JSON
type Generator struct {
	PackageName   string
	ExportedOnly  bool
	TypePrefix    string
	rootTypeName  string
	types         map[string]string
	usedTypeNames map[string]bool
}

// NewGenerator creates a new Generator with default settings
func NewGenerator(rootTypeName, packageName string) *Generator {
	if packageName == "" {
		packageName = "generated"
	}

	if rootTypeName == "" {
		rootTypeName = "Root"
	}

	return &Generator{
		PackageName:   packageName,
		ExportedOnly:  true,
		TypePrefix:    "",
		rootTypeName:  rootTypeName,
		types:         make(map[string]string),
		usedTypeNames: make(map[string]bool),
	}
}

// ConvertToStructs converts a JSON string to Go struct definitions
func (g *Generator) ConvertToStructs(jsonInput string) (string, error) {
	var data any

	err := json.Unmarshal([]byte(jsonInput), &data)
	if err != nil {
		return "", fmt.Errorf("error unmarshaling JSON: %w", err)
	}

	// Clear any previous state
	g.types = make(map[string]string)
	g.usedTypeNames = make(map[string]bool)

	// Process the root structure
	rootType := g.generateStruct(g.rootTypeName, data)
	if rootType == "any" {
		rootType = "struct{}"
	}
	// g.types[g.rootTypeName] = rootType

	// Compose the full output
	output := fmt.Sprintf("package %s\n\n", g.PackageName)

	var types []string
	for typeName := range g.types {
		types = append(types, typeName)
	}
	sort.Strings(types)

	// Add all the type definitions, sorted
	for _, typeName := range types {
		typeBody := g.types[typeName]
		output += fmt.Sprintf("type %s = %s\n\n", typeName, typeBody)
	}

	output += fmt.Sprintf("type %s %s\n\n", g.rootTypeName, rootType)

	return output, nil
}

// generateStruct creates a Go struct definition from an any value
func (g *Generator) generateStruct(typeName string, data any) string {
	g.usedTypeNames[typeName] = true

	switch v := data.(type) {
	case map[string]any:
		return g.handleObject(typeName, v)
	case []any:
		return g.handleArray(typeName, v)
	default:
		return g.getPrimitiveType(v, false)
	}
}

// handleObject processes a JSON object into a Go struct
func (g *Generator) handleObject(typeName string, obj map[string]any) string {
	var fields []string

	for key, value := range obj {
		omitemptySuffix := strings.HasSuffix(key, "!?")
		isOptional := strings.HasSuffix(key, "?") && !omitemptySuffix
		omitempty := isOptional || omitemptySuffix
		key = strings.TrimSuffix(key, "!?")
		key = strings.TrimSuffix(key, "?")
		key = strings.TrimPrefix(key, ">")
		jsonTagSegments := []string{key}
		if omitempty {
			jsonTagSegments = append(jsonTagSegments, "omitempty")
		}
		jsonTag := fmt.Sprintf("`json:\"%s\" yaml:\"%s\"`", strings.Join(jsonTagSegments, ","), strings.Join(jsonTagSegments, ","))

		fieldName := jsonExportName(key)
		var fieldType string

		switch v := value.(type) {
		case map[string]any:
			nestedTypeName := g.generateTypeName(typeName, fieldName)
			if len(v) == 0 {
				g.types[nestedTypeName] = "any"
			}
			if _, exists := g.types[nestedTypeName]; !exists {
				nestedType := g.handleObject(nestedTypeName, v)
				g.types[nestedTypeName] = nestedType
			}
			fieldType = nestedTypeName
			if isOptional && len(v) != 0 {
				fieldType = "*" + nestedTypeName
			}
		case []any:
			fieldType = g.handleArray(typeName+"_"+fieldName, v)
		default:
			fieldType = g.getPrimitiveType(v, isOptional)
		}

		fields = append(fields, fmt.Sprintf("\t%s %s %s", fieldName, fieldType, jsonTag))

		sort.Strings(fields)
	}

	return fmt.Sprintf("struct {\n%s\n}", strings.Join(fields, "\n"))
}

// handleArray processes a JSON array into a Go slice type
func (g *Generator) handleArray(typeName string, arr []any) string {
	if len(arr) == 0 {
		return "[]any"
	}

	// Check the type of the first item to determine how to process the array
	firstItem := arr[0]

	switch firstItem.(type) {
	case map[string]any:
		// This is an array of objects, we'll merge all properties
		sliceTypeName := g.generateTypeName(typeName, "Item")

		if _, exists := g.types[sliceTypeName]; !exists {
			// Create a merged object with all properties from all array items
			mergedObject := g.mergeArrayObjects(arr)
			nestedType := g.handleObject(sliceTypeName, mergedObject)
			g.types[sliceTypeName] = nestedType
		}
		return "[]" + sliceTypeName

	case []any:
		// This is a nested array
		nestedArrays := make([]any, 0)

		// Collect all nested arrays to merge their items
		for _, item := range arr {
			if nestedArr, ok := item.([]any); ok {
				nestedArrays = append(nestedArrays, nestedArr...)
			}
		}

		// If we have nested arrays, process them
		if len(nestedArrays) > 0 {
			return "[]" + g.handleArray(typeName+"Nested", nestedArrays)
		}
		return "[][]any"

	default:
		// For primitive types, check all items to determine if they're of the same type
		return "[]" + g.determinePrimitiveArrayType(arr)
	}
}

// mergeArrayObjects combines all properties from all objects in an array
func (g *Generator) mergeArrayObjects(arr []any) map[string]any {
	mergedObject := make(map[string]any)
	propertyTypes := make(map[string]string)

	// Add property occurrence counter and track total valid objects
	propertyOccurrences := make(map[string]int)
	totalObjects := 0

	// Iterate through all objects in the array
	for _, item := range arr {
		if obj, ok := item.(map[string]any); ok {
			totalObjects++

			// For each property in the current object
			for key, value := range obj {
				// Increment the property occurrence counter
				propertyOccurrences[key]++

				existingValue, exists := mergedObject[key]

				if !exists {
					// New property, just add it
					mergedObject[key] = value
					propertyTypes[key] = g.getPrimitiveType(value, false)
				} else {
					// Property already exists, check for type compatibility
					currentType := g.getPrimitiveType(value, false)
					existingType := propertyTypes[key]

					if currentType != existingType {
						// If types are different, use "any" as the type
						mergedObject[key] = nil // Using nil will result in "any" type
						propertyTypes[key] = "any"
					} else if currentType == "any" || existingType == "any" {
						// If either is already "any", keep it as "any"
						mergedObject[key] = nil
						propertyTypes[key] = "any"
					} else if reflect.TypeOf(existingValue) != reflect.TypeOf(value) {
						// Different concrete types but same Go type, use the existing value
						// This happens with numeric types that might be parsed as different Go types
						mergedObject[key] = nil
						propertyTypes[key] = "any"
					}
					// If types are the same, keep the existing property
				}
			}
		}
	}

	// Mark properties that don't appear in all objects as optional
	if totalObjects > 0 {
		newMergedObject := make(map[string]any)

		for key, value := range mergedObject {
			// Check if the property appears in all objects
			if propertyOccurrences[key] < totalObjects {
				// Only add the "?" suffix if it doesn't already have one
				if !strings.HasSuffix(key, "?") && !strings.HasSuffix(key, "!?") {
					newMergedObject[key+"?"] = value
				} else {
					newMergedObject[key] = value
				}
			} else {
				// Property appears in all objects, keep as is
				newMergedObject[key] = value
			}
		}

		return newMergedObject
	}

	return mergedObject
}

// determinePrimitiveArrayType checks all items in an array to determine the most appropriate type
func (g *Generator) determinePrimitiveArrayType(arr []any) string {
	if len(arr) == 0 {
		return "any"
	}

	// Start with the type of the first item
	firstType := g.getPrimitiveType(arr[0], false)

	// If it's already "any", no need to check further
	if firstType == "any" {
		return "any"
	}

	// Check if all items have the same type
	for _, item := range arr {
		itemType := g.getPrimitiveType(item, false)
		if itemType != firstType {
			return "any" // If any type is different, use "any"
		}
	}

	return firstType
}

// getPrimitiveType maps a JSON primitive to its Go type
func (g *Generator) getPrimitiveType(v any, isOptional bool) string {
	if v == nil {
		return "any"
	}

	switch v := v.(type) {
	case bool:
		if isOptional {
			return "*bool"
		}
		return "bool"
	case float64:
		floatKind := "float64"
		if math.Mod(v, 1) == 0 {
			floatKind = "int"
		}
		if isOptional {
			return "*" + floatKind
		}
		return floatKind
	case string:
		if isOptional {
			return "*string"
		}
		return "string"
	default:
		return "any"
	}
}

// formatFieldName ensures the field name follows Go conventions
func (g *Generator) formatFieldName(name string) string {
	// Replace non-alphanumeric characters with underscore
	reg := regexp.MustCompile("[^a-zA-Z0-9]+")
	name = reg.ReplaceAllString(name, "_")

	// Ensure it starts with a letter
	if regexp.MustCompile("^[0-9]").MatchString(name) {
		name = "F_" + name
	}

	// Split by underscore and capitalize each part
	parts := strings.Split(name, "_")
	for i, part := range parts {
		if part != "" {
			parts[i] = strings.ToUpper(part[:1]) + part[1:]
		}
	}

	return strings.Join(parts, "")
}

// generateTypeName creates a unique type name for nested structures
func (g *Generator) generateTypeName(parent, field string) string {
	baseName := parent + field

	// If the type name is already used, add a suffix
	if _, exists := g.usedTypeNames[baseName]; exists {
		suffix := 2
		for {
			newName := fmt.Sprintf("%s%d", baseName, suffix)
			if _, exists := g.usedTypeNames[newName]; !exists {
				g.usedTypeNames[newName] = true
				return newName
			}
			suffix++
		}
	}

	return baseName
}
