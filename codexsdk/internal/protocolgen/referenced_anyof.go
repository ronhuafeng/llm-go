package protocolgen

import (
	"bytes"
	"sort"
	"strings"
)

// Distribute an anyOf of locally referenced tagged records by discriminator.
// Distinct discriminator values are exclusive. Overlapping values retain an
// anyOf of complete open record constraints; they must never become an
// intersection of the fields' Go types. The source documents stay unchanged.
func normalizeReferencedTaggedAnyOf(root *Schema) *Schema {
	if root == nil {
		return nil
	}
	copy := *root
	if root.Definitions != nil {
		copy.Definitions = make(map[string]*Schema, len(root.Definitions))
	}
	for name, definition := range root.Definitions {
		copy.Definitions[name] = distributeTaggedAnyOf(definition, root.Definitions)
	}
	return distributeTaggedAnyOf(&copy, root.Definitions)
}

func distributeTaggedAnyOf(schema *Schema, definitions map[string]*Schema) *Schema {
	if schema == nil || len(schema.AnyOf) == 0 || !distributableRecord(schema) || len(schema.Type.Values) != 0 || len(schema.Properties) != 0 || len(schema.Required) != 0 || schema.OneOf != nil {
		return schema
	}
	var alternatives []*Schema
	for _, branch := range schema.AnyOf {
		if isBareLocalDefinitionRef(branch) {
			branch = definitions[strings.TrimPrefix(branch.Ref, "#/definitions/")]
		}
		if !isTaggedUnionDefinitionSchema(branch) || !distributableRecord(branch) || branch.AnyOf != nil {
			return schema
		}
		seen := map[string]bool{}
		for _, variant := range branch.OneOf {
			key, value, err := variantDiscriminator(variant)
			if err != nil || seen[key+"\x00"+value] {
				return schema
			}
			seen[key+"\x00"+value] = true
			flat := combineOpenRecord(branch, variant)
			if flat == nil {
				return schema
			}
			if flat.AnyOf == nil {
				alternatives = append(alternatives, flat)
				continue
			}
			for _, product := range flat.AnyOf {
				if product == nil || product.AnyOf != nil {
					return schema
				}
				outer := *flat
				outer.AnyOf = nil
				merged := combineOpenRecord(&outer, product)
				if merged == nil {
					return schema
				}
				alternatives = append(alternatives, merged)
			}
		}
	}
	groups := map[string][]*Schema{}
	discriminator := ""
	for _, alternative := range alternatives {
		key, value, err := variantDiscriminator(alternative)
		if err != nil || discriminator != "" && discriminator != key {
			return schema
		}
		discriminator = key
		groups[value] = append(groups[value], alternative)
	}
	var values []string
	for value := range groups {
		values = append(values, value)
	}
	sort.Strings(values)
	result := *schema
	result.AnyOf = nil
	for _, value := range values {
		group := groups[value]
		if len(group) == 1 {
			result.OneOf = append(result.OneOf, group[0])
			continue
		}
		common := &Schema{Type: SchemaTypeSet{Values: []string{"object"}}, Properties: map[string]*Schema{}}
		for name, field := range group[0].Properties {
			identical := true
			for _, alternative := range group[1:] {
				if !sameAnyOfField(field, alternative.Properties[name]) || group[0].RequiredSet()[name] != alternative.RequiredSet()[name] {
					identical = false
					break
				}
			}
			if identical {
				common.Properties[name] = field
				if group[0].RequiredSet()[name] {
					common.Required = append(common.Required, name)
				}
			}
		}
		sort.Strings(common.Required)
		for _, alternative := range group {
			branch := *alternative
			branch.Properties = map[string]*Schema{}
			branch.Required = nil
			for name, field := range alternative.Properties {
				if common.Properties[name] == nil {
					branch.Properties[name] = field
				}
			}
			for _, name := range alternative.Required {
				if common.Properties[name] == nil {
					branch.Required = append(branch.Required, name)
				}
			}
			common.AnyOf = append(common.AnyOf, &branch)
		}
		result.OneOf = append(result.OneOf, common)
	}
	return &result
}

func sameAnyOfField(a, b *Schema) bool {
	if a == nil || b == nil {
		return a == b
	}
	x, err := generatedSchemaShape(a)
	if err != nil {
		return false
	}
	y, err := generatedSchemaShape(b)
	return err == nil && bytes.Equal(x, y)
}

func combineOpenRecord(outer, inner *Schema) *Schema {
	if !distributableRecord(outer) || !distributableRecord(inner) || !inner.Type.Only("object") || inner.OneOf != nil {
		return nil
	}
	result := *inner
	result.Properties = map[string]*Schema{}
	result.Required = append([]string(nil), inner.Required...)
	for name, field := range outer.Properties {
		result.Properties[name] = field
	}
	for name, field := range inner.Properties {
		if previous := result.Properties[name]; previous != nil && !sameAnyOfField(previous, field) {
			return nil
		}
		result.Properties[name] = field
	}
	for _, name := range outer.Required {
		if !inner.RequiredSet()[name] {
			result.Required = append(result.Required, name)
		}
	}
	sort.Strings(result.Required)
	return &result
}

// Reject every constraint that the distribution does not explicitly preserve.
func distributableRecord(s *Schema) bool {
	if s == nil || s.Bool != nil || s.Ref != "" || len(s.Const) != 0 || s.Enum != nil || s.Items != nil || s.Format != "" || s.Minimum != nil || s.MinItems != nil || s.MinLength != nil || s.AdditionalProperties.Present || s.AllOf != nil || len(s.UnknownKeywords) != 0 {
		return false
	}
	if s.Type.Values != nil && !s.Type.Only("object") {
		return false
	}
	for _, name := range s.Required {
		if s.Properties[name] == nil {
			return false
		}
	}
	return true
}
