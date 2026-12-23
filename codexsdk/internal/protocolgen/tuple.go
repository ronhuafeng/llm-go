package protocolgen

import (
	"bytes"
	"fmt"
)

// Draft-07 positional items are representable as a typed record only when
// both bounds require exactly the declared positions. Other array shapes must
// continue to fail closed rather than silently accepting or truncating a tail.
func isFixedTupleSchema(schema *Schema) bool {
	if schema == nil || !schema.Type.Only("array") || len(schema.TupleItems) == 0 || schema.MinItems == nil || schema.MaxItems == nil || *schema.MinItems != uint64(len(schema.TupleItems)) || *schema.MaxItems != uint64(len(schema.TupleItems)) {
		return false
	}
	copy := *schema
	copy.TupleItems = nil
	copy.MinItems = nil
	copy.MaxItems = nil
	copy.UnknownKeywords = nil
	for _, key := range schema.UnknownKeywords {
		if key != "minItems" && key != "maxItems" {
			copy.UnknownKeywords = append(copy.UnknownKeywords, key)
		}
	}
	return copy.Enum == nil && copy.AnyOf == nil && copy.OneOf == nil && !hasNonTypeShape(&copy) && len(unmodeledKeywords(&copy)) == 0
}

func planTupleFields(typ TypePlan, schema *Schema, resolver generatedDefinitionNameResolver) ([]FieldPlan, error) {
	var fields []FieldPlan
	for index, item := range schema.TupleItems {
		field, err := planField(CoverageField{Field: fmt.Sprintf("item%d", index), Path: fmt.Sprintf("%s/items/%d", typ.SchemaPath, index), Schema: schemaDocumentPath(typ.SchemaPath), Required: true, Type: typ.TypeName + "Array", Stability: typ.Stability}, item)
		if err != nil {
			return nil, err
		}
		if field.GoType == "" || field.Kind == FieldPlanStringEnum {
			return nil, fmt.Errorf("tuple position %d is not representable: %s", index, field.Reason)
		}
		fields = append(fields, resolver.ResolveField(field))
	}
	return fields, nil
}

func writeTupleType(out *bytes.Buffer, variant ScalarUnionVariantPlan) {
	name := variant.GoType
	fmt.Fprintf(out, "// %s preserves the fixed wire positions in its Item fields.\ntype %s struct {\n", name, name)
	for _, field := range variant.TupleFields {
		fmt.Fprintf(out, "%s %s\n", fieldGoName(field.FieldName), generatedGoType(field.GoType))
	}
	out.WriteString("}\n")
	fmt.Fprintf(out, "func (value %s) MarshalJSON() ([]byte, error) {\n", name)
	out.WriteString("data, err := json.Marshal([]any{")
	for _, field := range variant.TupleFields {
		fmt.Fprintf(out, "value.%s,", fieldGoName(field.FieldName))
	}
	out.WriteString("})\nif err != nil { return nil, err }\n")
	fmt.Fprintf(out, "var checked %s\nif err := checked.unmarshalJSON(data, wireDecodeClosed); err != nil { return nil, err }\nreturn data, nil\n}\n", name)
	fmt.Fprintf(out, "func (value *%s) UnmarshalJSON(data []byte) error { return value.unmarshalJSON(data, wireDecodeClosed) }\n", name)
	fmt.Fprintf(out, "func (value *%s) unmarshalJSON(data []byte, mode wireDecodeMode) error {\n", name)
	out.WriteString("raw, err := ParseJSONValue(data)\nif err != nil { return err }\nitems, ok := raw.AsArray()\n")
	fmt.Fprintf(out, "if !ok || len(items) != %d { return fmt.Errorf(%q) }\nfields := map[string]JSONValue{\n", len(variant.TupleFields), "decode "+name+": expected fixed-length tuple")
	for index, field := range variant.TupleFields {
		fmt.Fprintf(out, "%q: items[%d],\n", field.FieldName, index)
	}
	fmt.Fprintf(out, "}\nvar decoded %s\n", name)
	for _, field := range variant.TupleFields {
		writeNamedFieldDecoder(out, TypePlan{TypeName: name}, field, "decoded")
	}
	out.WriteString("*value = decoded\nreturn nil\n}\n\n")
}
