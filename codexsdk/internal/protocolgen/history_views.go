package protocolgen

import (
	"slices"
	"sort"
)

// History replies have two source-defined representations. The existing Go
// facade represents inline history; an explicit extended facade carries
// deferred images and saved turn metadata over the same RPC method.
func historyViews(types []TypePlan) ([]TypePlan, map[string]string) {
	extended := map[string]string{}
	views := slices.Clone(types)
	for i := range types {
		typ := &views[i]
		for j, f := range typ.Fields {
			element := legacyHistoryElement(typ.TypeName, f)
			if element == "" {
				continue
			}
			full := *typ
			full.TypeName += "Extended"
			views = append(views, full)
			extended[typ.TypeName] = full.TypeName
			views[i].Fields = slices.Clone(full.Fields)
			views[i].Fields[j].GoType = "[]protocolv2." + element
			break
		}
	}

	if len(extended) != 0 && !slices.ContainsFunc(views, func(t TypePlan) bool { return t.TypeName == "ThreadItemEntry" }) {
		for _, typ := range types {
			if typ.TypeName != "ThreadListEntry" {
				continue
			}
			stable := typ
			stable.TypeName = "ThreadItemEntry"
			stable.Fields = slices.Clone(typ.Fields)
			for i := range stable.Fields {
				if stable.Fields[i].FieldName == "item" && generatedGoType(stable.Fields[i].GoType) == "ThreadListItem" {
					stable.Fields[i].GoType = "protocolv2.ThreadItem"
					views = append(views, stable)
					break
				}
			}
			break
		}
	}
	if len(extended) != 0 {
		sort.SliceStable(views, func(i, j int) bool { return views[i].TypeName < views[j].TypeName })
	}
	return views, extended
}

func legacyHistoryElement(name string, field FieldPlan) string {
	if field.FieldName != "data" || field.Kind != FieldPlanArrayRef || !field.Required || field.WireAllowsNull {
		return ""
	}
	element := generatedGoType(field.GoType)
	switch {
	case name == "ThreadTurnsListResponse" && element == "[]ThreadListTurn":
		return "Turn"
	case (name == "ThreadItemsListResponse" || name == "ThreadItemsReadResponse") && element == "[]ThreadListEntry":
		return "ThreadItemEntry"
	}
	return ""
}

func addHistoryViewRoles(roots []TypePlan, extended map[string]string) []TypePlan {
	for _, root := range roots {
		if name, ok := extended[root.TypeName]; ok {
			root.TypeName = name
			roots = append(roots, root)
		}
	}
	if len(extended) != 0 {
		sort.Slice(roots, func(i, j int) bool { return roots[i].TypeName < roots[j].TypeName })
	}
	return roots
}
