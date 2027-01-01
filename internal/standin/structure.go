package standin

func (d *Data) createBase(a Asked) any {
	base := Object{"id": d.newID("bas"), "workspaceId": a.path["workspaceId"], "name": a.Body["name"], "createdTime": moment, "source": "komence"}
	d.Bases = append(d.Bases, base)
	return base
}

func (d *Data) listBases(a Asked) any {
	return d.page(where(d.Bases, "workspaceId", a.path["workspaceId"]), a.Query.Get("cursor"))
}

func (d *Data) listTables(a Asked) any {
	page := d.page(where(d.Tables, "baseId", a.path["baseId"]), a.Query.Get("cursor"))
	if a.Query.Get("include") == "fields" {
		return page
	}
	summaries := []Object{}
	for _, table := range page["data"].([]Object) {
		summary := Object{}
		for key, value := range table {
			if key != "fields" {
				summary[key] = value
			}
		}
		summaries = append(summaries, summary)
	}
	page["data"] = summaries
	return page
}

func (d *Data) newField(asked any) Object {
	field := Object{"id": d.newID("fld"), "readOnly": false, "description": nil}
	for key, value := range asked.(map[string]any) {
		field[key] = value
	}
	if field["type"] == "select" || field["type"] == "multiSelect" {
		field["options"] = d.withChoices(field["options"])
	}
	return field
}

func (d *Data) withChoices(options any) Object {
	choices := []Object{}
	given, _ := options.(map[string]any)
	list, _ := given["choices"].([]any)
	for _, choice := range list {
		choices = append(choices, Object{"id": d.newID("opt"), "name": choice.(map[string]any)["name"]})
	}
	return Object{"choices": choices}
}

func (d *Data) createTable(a Asked) any {
	fields := []Object{}
	asked, _ := a.Body["fields"].([]any)
	for _, field := range asked {
		fields = append(fields, d.newField(field))
	}
	table := Object{"id": d.newID("tbl"), "baseId": a.path["baseId"], "name": a.Body["name"], "kind": "standard",
		"primaryFieldId": nil, "recordCount": 0, "createdTime": moment, "description": nil, "fields": fields}
	if len(fields) > 0 {
		table["primaryFieldId"] = fields[0]["id"]
	}
	d.Tables = append(d.Tables, table)
	return table
}

func (d *Data) listFields(a Asked) any {
	table, ok := one(d.Tables, a.path["tableId"]).(Object)
	if !ok {
		return one(d.Tables, a.path["tableId"])
	}
	return Object{"data": table["fields"]}
}

func (d *Data) createField(a Asked) any {
	table, ok := one(d.Tables, a.path["tableId"]).(Object)
	if !ok {
		return one(d.Tables, a.path["tableId"])
	}
	field := d.newField(a.Body)
	table["fields"] = append(table["fields"].([]Object), field)
	return field
}

func (d *Data) updateField(a Asked) any {
	var all []Object
	for _, table := range d.Tables {
		all = append(all, table["fields"].([]Object)...)
	}
	return change(all, a.path["fieldId"], a.Body)
}
