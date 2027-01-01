package cli

import (
	"encoding/json"
	"fmt"

	"github.com/komence/komence-cli/internal/api"
)

var listFlags = []string{"all", "limit", "cursor"}

func structureCommands() []command {
	write := []string{"idempotency-key"}
	return []command{
		{path: "workspaces list", summary: "List your workspaces", takes: listFlags, run: (*app).listWorkspaces},
		{path: "workspaces get", arguments: "<workspace-id>", summary: "Show a workspace", run: (*app).getWorkspace},
		{path: "bases list", summary: "List the bases of a workspace", needs: []string{"workspace"}, takes: listFlags, run: (*app).listBases},
		{path: "bases get", arguments: "<base-id>", summary: "Show a base", run: (*app).getBase},
		{path: "bases create", summary: "Create a base", needs: []string{"workspace", "name"}, takes: write, run: (*app).createBase},
		{path: "bases update", arguments: "<base-id>", summary: "Rename a base", needs: []string{"name"}, takes: write, run: (*app).updateBase},
		{path: "tables list", summary: "List the tables of a base", needs: []string{"base"}, takes: listFlags, run: (*app).listTables},
		{path: "tables get", arguments: "<table-id>", summary: "Show a table and its fields", run: (*app).getTable},
		{path: "tables create", summary: "Create a table, with its fields", needs: []string{"base", "name"},
			takes: []string{"field", "file", "idempotency-key"}, run: (*app).createTable,
			detail: "The first field names the records. Give simple fields with --field \"<name>:<type>\", or all of\nthem in a JSON file, an array as the API describes it, for those that have options:\n\n  komence tables create --base bas_… --name Apps --field Name:text --field Users:number"},
		{path: "tables update", arguments: "<table-id>", summary: "Rename a table", needs: []string{"name"}, takes: write, run: (*app).updateTable},
	}
}

func optional[T any](value *T) string {
	if value == nil {
		return ""
	}
	return fmt.Sprint(*value)
}

func yesOrNo(value bool) string {
	if value {
		return "yes"
	}
	return "no"
}

var workspaceColumns = []column[api.Workspace]{
	{"ID", func(w api.Workspace) string { return w.ID }},
	{"NAME", func(w api.Workspace) string { return w.Name }},
	{"ROLE", func(w api.Workspace) string { return w.Role }},
	{"READ ONLY", func(w api.Workspace) string { return yesOrNo(w.ReadOnly) }},
}

var baseColumns = []column[api.Base]{
	{"ID", func(b api.Base) string { return b.ID }},
	{"NAME", func(b api.Base) string { return b.Name }},
	{"SOURCE", func(b api.Base) string { return b.Source }},
	{"CREATED", func(b api.Base) string { return b.CreatedTime }},
}

var tableColumns = []column[api.TableSummary]{
	{"ID", func(t api.TableSummary) string { return t.ID }},
	{"NAME", func(t api.TableSummary) string { return t.Name }},
	{"KIND", func(t api.TableSummary) string { return t.Kind }},
	{"RECORDS", func(t api.TableSummary) string { return optional(t.RecordCount) }},
	{"CREATED", func(t api.TableSummary) string { return t.CreatedTime }},
}

func (a *app) listWorkspaces([]string) error {
	client, err := a.client()
	if err != nil {
		return err
	}
	return printPages(a, func(size int, cursor string) (json.RawMessage, error) {
		return rawOf(client.ListWorkspaces(a.ctx, api.ListWorkspacesOptions{PageSize: size, Cursor: cursor}))
	}, workspaceColumns)
}

func (a *app) getWorkspace(arguments []string) error {
	client, err := a.client()
	if err != nil {
		return err
	}
	found, err := client.GetWorkspace(a.ctx, arguments[0])
	if err != nil {
		return err
	}
	return printOne(a, found.Raw, workspaceColumns)
}

func (a *app) listBases([]string) error {
	client, err := a.client()
	if err != nil {
		return err
	}
	return printPages(a, func(size int, cursor string) (json.RawMessage, error) {
		return rawOf(client.ListBases(a.ctx, a.flags.workspace, api.ListBasesOptions{PageSize: size, Cursor: cursor}))
	}, baseColumns)
}

func (a *app) getBase(arguments []string) error {
	client, err := a.client()
	if err != nil {
		return err
	}
	found, err := client.GetBase(a.ctx, arguments[0])
	if err != nil {
		return err
	}
	return printOne(a, found.Raw, baseColumns)
}

func (a *app) createBase([]string) error {
	client, err := a.writer()
	if err != nil {
		return err
	}
	made, err := client.CreateBase(a.ctx, a.flags.workspace, api.CreateBaseRequest{Name: a.flags.name}, api.CreateBaseOptions{IdempotencyKey: a.flags.key})
	if err != nil {
		return err
	}
	return printOne(a, made.Raw, baseColumns)
}

func (a *app) updateBase(arguments []string) error {
	client, err := a.writer()
	if err != nil {
		return err
	}
	changed, err := client.UpdateBase(a.ctx, arguments[0], api.UpdateBaseRequest{Name: a.flags.name}, api.UpdateBaseOptions{IdempotencyKey: a.flags.key})
	if err != nil {
		return err
	}
	return printOne(a, changed.Raw, baseColumns)
}
