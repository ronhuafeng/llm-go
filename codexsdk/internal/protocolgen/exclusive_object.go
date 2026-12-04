package protocolgen

import (
	"bytes"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
)

// exclusiveObject describes an anyOf of open records intersected with a oneOf
// of required singleton keys. Exactly one key selects exactly one complete
// branch. Shared fields must have identical types; boolean const constraints
// on shared fields are checked only for the selected branch.
type exclusiveObject struct {
	Properties map[string]*Schema
	Required   []string
	Keys       []string
	Constants  map[string]map[string]bool
}

func exclusiveObjectShape(schema *Schema) *exclusiveObject {
	if schema == nil || len(schema.AnyOf) < 2 || len(schema.OneOf) != len(schema.AnyOf) {
		return nil
	}
	outer := *schema
	outer.AnyOf, outer.OneOf, outer.Definitions = nil, nil, nil
	if !outer.IsUnconstrained() {
		return nil
	}
	result := &exclusiveObject{Properties: map[string]*Schema{}, Constants: map[string]map[string]bool{}}
	keys := map[string]bool{}
	for _, choice := range schema.OneOf {
		if choice == nil || len(choice.Required) != 1 {
			return nil
		}
		clean := *choice
		clean.Required = nil
		if !clean.IsUnconstrained() || keys[choice.Required[0]] {
			return nil
		}
		keys[choice.Required[0]] = true
		result.Keys = append(result.Keys, choice.Required[0])
	}
	seen := map[string]bool{}
	counts := map[string]int{}
	for _, branch := range schema.AnyOf {
		if branch != nil && branch.Ref != "" {
			clean := *branch
			clean.Ref = ""
			if !clean.IsUnconstrained() || !strings.HasPrefix(branch.Ref, "#/definitions/") {
				return nil
			}
			branch = schema.Definitions[strings.TrimPrefix(branch.Ref, "#/definitions/")]
		}
		if branch == nil || !branch.Type.Only("object") || len(branch.Properties) == 0 {
			return nil
		}
		clean := *branch
		clean.Type = SchemaTypeSet{}
		clean.Properties = nil
		clean.Required = nil
		if !clean.IsUnconstrained() {
			return nil
		}
		required := branch.RequiredSet()
		key := ""
		for name := range keys {
			if required[name] {
				if key != "" {
					return nil
				}
				key = name
			}
		}
		if key == "" || seen[key] {
			return nil
		}
		seen[key] = true
		result.Constants[key] = map[string]bool{}
		for name := range required {
			if branch.Properties[name] == nil {
				return nil
			}
		}
		for name, property := range branch.Properties {
			if property == nil || !required[name] || (keys[name] && name != key) {
				return nil
			}
			normalized := *property
			if len(property.Const) != 0 {
				var value bool
				if keys[name] || !property.Type.Only("boolean") || (string(property.Const) != "true" && string(property.Const) != "false") || json.Unmarshal(property.Const, &value) != nil {
					return nil
				}
				normalized.Const = nil
				normalized.UnknownKeywords = nil
				c := normalized
				c.Type = SchemaTypeSet{}
				if !c.IsUnconstrained() || !sameStrings(property.UnknownKeywords, []string{"const"}) {
					return nil
				}
				result.Constants[key][name] = value
			}
			if old := result.Properties[name]; old != nil {
				a, errA := generatedSchemaShape(old)
				b, errB := generatedSchemaShape(&normalized)
				if errA != nil || errB != nil || !bytes.Equal(a, b) {
					return nil
				}
			} else {
				result.Properties[name] = &normalized
			}
			counts[name]++
		}
	}
	for name, count := range counts {
		if keys[name] {
			if count != 1 {
				return nil
			}
		} else {
			if count != len(schema.AnyOf) {
				return nil
			}
			result.Required = append(result.Required, name)
		}
	}
	sort.Strings(result.Required)
	return result
}

func planExclusiveObjectFields(typ *TypePlan, shape *exclusiveObject) error {
	typ.ExclusiveObject = shape
	var names []string
	for name := range shape.Properties {
		names = append(names, name)
	}
	sort.Strings(names)
	required := map[string]bool{}
	for _, name := range shape.Required {
		required[name] = true
	}
	for _, name := range names {
		field, err := planField(CoverageField{Field: name, Path: schemaPropertyPath(typ.SchemaPath, name), Required: required[name], Schema: typ.SchemaPath, Stability: typ.Stability, Status: "supported-generated", Type: typ.TypeName}, shape.Properties[name])
		if err != nil {
			return err
		}
		if field.Kind == FieldPlanConstrainedDeferred || field.Kind == FieldPlanUnionDeferred {
			return unsupportedGeneratedSchema(field.Path, "exclusive object field has unrepresented constraints")
		}
		// A nil slice means omitted, while a non-nil empty slice means present [].
		// This also preserves existing content-item struct construction.
		if !field.Required && strings.HasPrefix(field.GoType, "*[]") {
			field.GoType = strings.TrimPrefix(field.GoType, "*")
		}
		typ.Fields = append(typ.Fields, field)
	}
	return nil
}

func writeExclusiveObjectValidation(out *bytes.Buffer, typ TypePlan, target, prefix, errorReturn string) {
	shape := typ.ExclusiveObject
	if shape == nil {
		return
	}
	out.WriteString("matches := 0\n")
	for _, key := range shape.Keys {
		fmt.Fprintf(out, "if %s.%s != nil { matches++ }\n", target, fieldGoName(key))
	}
	fmt.Fprintf(out, "if matches != 1 { return %sfmt.Errorf(%q) }\n", errorReturn, prefix+typ.TypeName+": expected exactly one of "+strings.Join(shape.Keys, ", "))
	for _, key := range shape.Keys {
		var names []string
		for name := range shape.Constants[key] {
			names = append(names, name)
		}
		sort.Strings(names)
		for _, name := range names {
			fmt.Fprintf(out, "if %s.%s != nil && %s.%s != %t { return %sfmt.Errorf(%q) }\n", target, fieldGoName(key), target, fieldGoName(name), shape.Constants[key][name], errorReturn, prefix+typ.TypeName+"."+name+": invalid constant for "+key)
		}
	}
}
