package standin

import (
	"fmt"
	"slices"
	"strconv"

	"github.com/komence/komence-cli/internal/openapi"
)

// Object is one object of the API, as it is written in an answer.
type Object = map[string]any

const moment = "2026-12-01T09:30:00.000Z"

// Data is the content of the stand-in: one person, two workspaces, one base, one table.
type Data struct {
	Person     Object
	Workspaces []Object
	Bases      []Object
	Tables     []Object
	// Records are those of every table: the CLI is tested on one.
	Records []Object
	// PageSize is how many objects a page holds, whatever is asked.
	PageSize int
	made     int
}

type refusal struct{ code, message string }

func newData() *Data {
	workspace := func(id, name, role string) Object {
		return Object{"id": id, "name": name, "role": role, "createdTime": moment, "readOnly": false}
	}
	field := Object{"id": "fld_name", "name": "Nom", "type": "text", "readOnly": false, "description": nil}
	count := Object{"id": "fld_users", "name": "Utilisateurs", "type": "number", "readOnly": false, "description": nil, "options": Object{"precision": 0}}
	return &Data{
		PageSize: 100,
		Person: Object{"id": "usr_1", "name": "Camille Martin", "email": "camille-at-example", "language": "fr",
			"token": Object{"scope": "readWrite", "workspaces": "all", "expiresTime": nil, "version": "v2"}},
		Workspaces: []Object{workspace("wks_1", "Alpha", "owner"), workspace("wks_2", "Bêta", "reader")},
		Bases:      []Object{{"id": "bas_1", "workspaceId": "wks_1", "name": "Applications", "createdTime": moment, "source": "komence"}},
		Tables: []Object{{"id": "tbl_1", "baseId": "bas_1", "name": "Logiciels", "kind": "standard", "primaryFieldId": "fld_name",
			"recordCount": 0, "createdTime": moment, "description": nil, "fields": []Object{field, count}}},
	}
}

func (d *Data) newID(prefix string) string {
	d.made++
	return prefix + "_new" + strconv.Itoa(d.made)
}

type doing = func(Asked) any

func (d *Data) structure() map[string]doing {
	return map[string]doing{
		"getMe":          func(Asked) any { return d.Person },
		"listWorkspaces": func(a Asked) any { return d.page(d.Workspaces, a.Query.Get("cursor")) },
		"getWorkspace":   func(a Asked) any { return one(d.Workspaces, a.path["workspaceId"]) },
		"listBases":      d.listBases,
		"getBase":        func(a Asked) any { return one(d.Bases, a.path["baseId"]) },
		"createBase":     d.createBase,
		"updateBase":     func(a Asked) any { return change(d.Bases, a.path["baseId"], a.Body) },
		"listTables":     d.listTables,
		"getTable":       func(a Asked) any { return one(d.Tables, a.path["tableId"]) },
		"createTable":    d.createTable,
		"updateTable":    func(a Asked) any { return change(d.Tables, a.path["tableId"], a.Body) },
		"listFields":     d.listFields,
		"createField":    d.createField,
		"updateField":    d.updateField,
	}
}

func (d *Data) records() map[string]doing {
	return map[string]doing{
		"listRecords":   d.listRecords,
		"queryRecords":  d.queryRecords,
		"getRecord":     func(a Asked) any { return one(d.Records, a.path["recordId"]) },
		"createRecords": d.createRecords,
		"updateRecords": d.updateRecords,
		"updateRecord":  d.updateRecord,
		"deleteRecords": d.deleteRecords,
		"deleteRecord":  d.deleteRecord,
	}
}

// answer does an operation. What it does not know, it says: a new command needs a new line above.
func (d *Data) answer(op openapi.Operation, asked Asked) (int, any) {
	do, ok := d.structure()[op.ID]
	if !ok {
		do, ok = d.records()[op.ID]
	}
	if !ok {
		panic("the stand-in does not know " + op.ID)
	}
	content := do(asked)
	if refused, isRefusal := content.(refusal); isRefusal {
		return map[string]int{"NOT_FOUND": 404, "VALIDATION_ERROR": 400}[refused.code], refused
	}
	status, _ := strconv.Atoi(op.Success)
	return status, content
}

func index(list []Object, id any) int {
	return slices.IndexFunc(list, func(o Object) bool { return o["id"] == id })
}

func one(list []Object, id any) any {
	if i := index(list, id); i >= 0 {
		return list[i]
	}
	return refusal{"NOT_FOUND", fmt.Sprintf("%v does not exist or is not visible.", id)}
}

func where(list []Object, key, value string) []Object {
	kept := []Object{}
	for _, object := range list {
		if object[key] == value {
			kept = append(kept, object)
		}
	}
	return kept
}

func change(list []Object, id string, body map[string]any) any {
	found, ok := one(list, id).(Object)
	if !ok {
		return one(list, id)
	}
	for key, value := range body {
		found[key] = value
	}
	return found
}

// page cuts a list; its cursor is the place of the next one, opaque to the CLI.
func (d *Data) page(list []Object, cursor string) Object {
	from, _ := strconv.Atoi(cursor)
	to := min(from+d.PageSize, len(list))
	page := Object{"data": append([]Object{}, list[from:to]...), "hasMore": to < len(list), "nextCursor": nil}
	if to < len(list) {
		page["nextCursor"] = strconv.Itoa(to)
	}
	return page
}
