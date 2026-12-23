package protocolgen

import (
	"bytes"
	"fmt"
	"strings"
)

func writeUniqueItemsValidation(out *bytes.Buffer, field FieldPlan, target, path, errorPrefix string) {
	if !field.UniqueItems {
		return
	}
	// Planning admits string arrays only, so Go equality is JSON equality.
	items := target
	guard := ""
	if isNullableGoType(field.GoType) {
		guard = target + ".Value != nil"
		if strings.HasPrefix(field.GoType, "*") {
			guard = target + " != nil && " + guard
		}
		items = "*" + target + ".Value"
	} else if strings.HasPrefix(field.GoType, "*") {
		guard = target + " != nil"
		items = "*" + target
	}
	if guard != "" {
		fmt.Fprintf(out, "if %s {\n", guard)
	}
	out.WriteString("{\nseen := map[string]bool{}\n")
	fmt.Fprintf(out, "for _, item := range %s {\nif seen[item] { return %sfmt.Errorf(%q) }\nseen[item] = true\n}\n}\n", items, errorPrefix, path+": duplicate array item")
	if guard != "" {
		out.WriteString("}\n")
	}
}
