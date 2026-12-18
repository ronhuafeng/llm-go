package protocolgen

import (
	"maps"
	"reflect"
	"slices"
	"strings"
)

// A union of open tagged objects can be dispatched by their common tag.
// Alternatives sharing a tag remain an anyOf: constraints from one alternative
// must not reject a value accepted by another. Lower only the rendering plan;
// the checked-in source schemas and their provenance stay unchanged.
func lowerTaggedChoices(plan ProtocolTypePlan) ProtocolTypePlan {
	plan.Types = slices.Clone(plan.Types)
	for i, typ := range plan.Types {
		if typ.Schema == nil {
			continue
		}
		root := *typ.Schema
		root.Definitions = maps.Clone(root.Definitions)
		for name, schema := range typ.Schema.Definitions {
			if lowered := lowerTaggedChoice(schema, typ.Schema.Definitions); lowered != nil {
				root.Definitions[name] = lowered
			}
		}
		plan.Types[i].Schema = &root
	}
	return plan
}

func lowerTaggedChoice(schema *Schema, defs map[string]*Schema) *Schema {
	if schema == nil || len(schema.AnyOf) < 2 || len(schema.OneOf) != 0 ||
		!openChoiceObject(schema) || len(schema.Properties) != 0 || len(schema.Required) != 0 {
		return nil
	}
	type bucket struct {
		original *Schema
		branches []*Schema
	}
	groups := map[string]*bucket{}
	var order []string
	var shared *Schema
	var discriminator string
	for i, arm := range schema.AnyOf {
		if arm != nil && arm.Ref != "" {
			name, ok := strings.CutPrefix(arm.Ref, "#/definitions/")
			if !ok {
				return nil
			}
			arm = defs[name]
		}
		if !isTaggedUnionDefinitionSchema(arm) || !openChoiceObject(arm) || len(arm.AnyOf) != 0 {
			return nil
		}
		if i == 0 {
			shared = arm
		} else if !sameChoiceProperties(shared, arm) {
			return nil
		}
		seen := make(map[string]bool, len(arm.OneOf))
		for _, variant := range arm.OneOf {
			tag, value, err := variantDiscriminator(variant)
			if err != nil || seen[value] || !slices.Contains(variant.Required, tag) || (discriminator != "" && tag != discriminator) {
				return nil
			}
			discriminator = tag
			seen[value] = true
			group := groups[value]
			if group == nil {
				groups[value] = &bucket{original: variant}
				order = append(order, value)
				continue
			}
			if len(group.branches) == 0 {
				group.branches = expandChoiceObject(group.original)
			}
			expanded := expandChoiceObject(variant)
			if len(group.branches) == 0 || len(expanded) == 0 {
				return nil
			}
			group.branches = append(group.branches, expanded...)
		}
	}
	out := *schema
	out.AnyOf = nil
	out.Type = shared.Type
	out.Properties = shared.Properties
	out.Required = shared.Required
	for _, key := range order {
		group := groups[key]
		if len(group.branches) == 0 {
			out.OneOf = append(out.OneOf, group.original)
			continue
		}
		first := group.branches[0]
		variant := &Schema{Type: first.Type, Properties: map[string]*Schema{}, Title: group.original.Title}
		for name, property := range first.Properties {
			required := slices.Contains(first.Required, name)
			same := true
			for _, branch := range group.branches[1:] {
				if slices.Contains(branch.Required, name) != required || !sameChoiceSchema(property, branch.Properties[name]) {
					same = false
					break
				}
			}
			if same {
				variant.Properties[name] = property
				if required {
					variant.Required = append(variant.Required, name)
				}
			}
		}
		slices.Sort(variant.Required)
		for _, branch := range group.branches {
			remainder := &Schema{Type: branch.Type, Properties: maps.Clone(branch.Properties)}
			for name := range variant.Properties {
				delete(remainder.Properties, name)
			}
			for _, name := range branch.Required {
				if _, common := variant.Properties[name]; !common {
					remainder.Required = append(remainder.Required, name)
				}
			}
			if len(remainder.Properties) == 0 {
				return nil
			}
			variant.AnyOf = append(variant.AnyOf, remainder)
		}
		out.OneOf = append(out.OneOf, variant)
	}
	return &out
}

func openChoiceObject(schema *Schema) bool {
	return schema != nil && (len(schema.Type.Values) == 0 || schema.Type.Only("object")) &&
		schema.Bool == nil && schema.Ref == "" && !schema.AdditionalProperties.Present &&
		len(schema.AllOf) == 0 && len(schema.Definitions) == 0 && len(schema.Enum) == 0 &&
		len(schema.Const) == 0 && schema.Items == nil && len(unmodeledKeywords(schema)) == 0
}

func sameChoiceProperties(left, right *Schema) bool {
	if len(left.Properties) != len(right.Properties) || !slices.Equal(left.Required, right.Required) {
		return false
	}
	for n, v := range left.Properties {
		if !sameChoiceSchema(v, right.Properties[n]) {
			return false
		}
	}
	return true
}

func sameChoiceSchema(left, right *Schema) bool {
	return reflect.DeepEqual(cloneSchemaWithoutDocumentation(left), cloneSchemaWithoutDocumentation(right))
}

func expandChoiceObject(variant *Schema) []*Schema {
	if !openChoiceObject(variant) || len(variant.OneOf) != 0 {
		return nil
	}
	if len(variant.AnyOf) == 0 {
		return []*Schema{variant}
	}
	var out []*Schema
	for _, arm := range variant.AnyOf {
		if !openChoiceObject(arm) || len(arm.OneOf) != 0 || len(arm.AnyOf) != 0 {
			return nil
		}
		branch := *variant
		branch.AnyOf = nil
		branch.Properties = maps.Clone(variant.Properties)
		for name, property := range arm.Properties {
			if prior := branch.Properties[name]; prior != nil && !sameChoiceSchema(prior, property) {
				return nil
			}
			branch.Properties[name] = property
		}
		branch.Required = append(slices.Clone(variant.Required), arm.Required...)
		slices.Sort(branch.Required)
		branch.Required = slices.Compact(branch.Required)
		out = append(out, &branch)
	}
	return out
}
