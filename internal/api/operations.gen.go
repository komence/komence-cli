// Code generated from contract/openapi.yaml 2.0.1 by tools/generate. DO NOT EDIT.

package api

import (
	"context"
	"encoding/json"
)

// GetMe — Get the user the token acts for.
func (c *Client) GetMe(ctx context.Context) (Answer[Me], error) {
	return call[Me](ctx, c, request{method: "GET", path: path("/me"), isWrite: false})
}

// ListWorkspacesOptions are the values of the query and the headers. A zero one is not sent.
type ListWorkspacesOptions struct {
	PageSize int
	Cursor   string
}

func (o ListWorkspacesOptions) values() options {
	sent := options{}
	sent.number("pageSize", o.PageSize)
	sent.text("cursor", o.Cursor)
	return sent
}

// ListWorkspaces — List the workspaces of the user.
func (c *Client) ListWorkspaces(ctx context.Context, options ListWorkspacesOptions) (Answer[WorkspacePage], error) {
	return call[WorkspacePage](ctx, c, request{method: "GET", path: path("/workspaces"), options: options.values(), isWrite: false})
}

// GetWorkspace — Get a workspace.
func (c *Client) GetWorkspace(ctx context.Context, workspaceID string) (Answer[Workspace], error) {
	return call[Workspace](ctx, c, request{method: "GET", path: path("/workspaces/%s", workspaceID), isWrite: false})
}

// ListWorkspaceMembersOptions are the values of the query and the headers. A zero one is not sent.
type ListWorkspaceMembersOptions struct {
	PageSize int
	Cursor   string
}

func (o ListWorkspaceMembersOptions) values() options {
	sent := options{}
	sent.number("pageSize", o.PageSize)
	sent.text("cursor", o.Cursor)
	return sent
}

// ListWorkspaceMembers — List the members of a workspace.
func (c *Client) ListWorkspaceMembers(ctx context.Context, workspaceID string, options ListWorkspaceMembersOptions) (Answer[MemberPage], error) {
	return call[MemberPage](ctx, c, request{method: "GET", path: path("/workspaces/%s/members", workspaceID), options: options.values(), isWrite: false})
}

// ListBasesOptions are the values of the query and the headers. A zero one is not sent.
type ListBasesOptions struct {
	PageSize int
	Cursor   string
}

func (o ListBasesOptions) values() options {
	sent := options{}
	sent.number("pageSize", o.PageSize)
	sent.text("cursor", o.Cursor)
	return sent
}

// ListBases — List the bases of a workspace.
func (c *Client) ListBases(ctx context.Context, workspaceID string, options ListBasesOptions) (Answer[BasePage], error) {
	return call[BasePage](ctx, c, request{method: "GET", path: path("/workspaces/%s/bases", workspaceID), options: options.values(), isWrite: false})
}

// CreateBaseOptions are the values of the query and the headers. A zero one is not sent.
type CreateBaseOptions struct {
	IdempotencyKey string
}

func (o CreateBaseOptions) values() options {
	sent := options{}
	sent.header("Idempotency-Key", o.IdempotencyKey)
	return sent
}

// CreateBase — Create an empty base.
func (c *Client) CreateBase(ctx context.Context, workspaceID string, body CreateBaseRequest, options CreateBaseOptions) (Answer[Base], error) {
	return call[Base](ctx, c, request{method: "POST", path: path("/workspaces/%s/bases", workspaceID), options: options.values(), body: body, isWrite: true})
}

// GetBase — Get a base.
func (c *Client) GetBase(ctx context.Context, baseID string) (Answer[Base], error) {
	return call[Base](ctx, c, request{method: "GET", path: path("/bases/%s", baseID), isWrite: false})
}

// UpdateBaseOptions are the values of the query and the headers. A zero one is not sent.
type UpdateBaseOptions struct {
	IdempotencyKey string
}

func (o UpdateBaseOptions) values() options {
	sent := options{}
	sent.header("Idempotency-Key", o.IdempotencyKey)
	return sent
}

// UpdateBase — Rename a base.
func (c *Client) UpdateBase(ctx context.Context, baseID string, body UpdateBaseRequest, options UpdateBaseOptions) (Answer[Base], error) {
	return call[Base](ctx, c, request{method: "PATCH", path: path("/bases/%s", baseID), options: options.values(), body: body, isWrite: true})
}

// ListTablesOptions are the values of the query and the headers. A zero one is not sent.
type ListTablesOptions struct {
	PageSize int
	Cursor   string
	Include  string
}

func (o ListTablesOptions) values() options {
	sent := options{}
	sent.number("pageSize", o.PageSize)
	sent.text("cursor", o.Cursor)
	sent.text("include", o.Include)
	return sent
}

// ListTables — List the tables of a base.
func (c *Client) ListTables(ctx context.Context, baseID string, options ListTablesOptions) (Answer[TablePage], error) {
	return call[TablePage](ctx, c, request{method: "GET", path: path("/bases/%s/tables", baseID), options: options.values(), isWrite: false})
}

// CreateTableOptions are the values of the query and the headers. A zero one is not sent.
type CreateTableOptions struct {
	IdempotencyKey string
}

func (o CreateTableOptions) values() options {
	sent := options{}
	sent.header("Idempotency-Key", o.IdempotencyKey)
	return sent
}

// CreateTable — Create a table.
func (c *Client) CreateTable(ctx context.Context, baseID string, body CreateTableRequest, options CreateTableOptions) (Answer[Table], error) {
	return call[Table](ctx, c, request{method: "POST", path: path("/bases/%s/tables", baseID), options: options.values(), body: body, isWrite: true})
}

// GetTable — Get a table with its fields.
func (c *Client) GetTable(ctx context.Context, tableID string) (Answer[Table], error) {
	return call[Table](ctx, c, request{method: "GET", path: path("/tables/%s", tableID), isWrite: false})
}

// UpdateTableOptions are the values of the query and the headers. A zero one is not sent.
type UpdateTableOptions struct {
	IdempotencyKey string
}

func (o UpdateTableOptions) values() options {
	sent := options{}
	sent.header("Idempotency-Key", o.IdempotencyKey)
	return sent
}

// UpdateTable — Rename a table.
func (c *Client) UpdateTable(ctx context.Context, tableID string, body UpdateTableRequest, options UpdateTableOptions) (Answer[Table], error) {
	return call[Table](ctx, c, request{method: "PATCH", path: path("/tables/%s", tableID), options: options.values(), body: body, isWrite: true})
}

// ListFields — List the fields of a table, in display order.
func (c *Client) ListFields(ctx context.Context, tableID string) (Answer[FieldList], error) {
	return call[FieldList](ctx, c, request{method: "GET", path: path("/tables/%s/fields", tableID), isWrite: false})
}

// CreateFieldOptions are the values of the query and the headers. A zero one is not sent.
type CreateFieldOptions struct {
	IdempotencyKey string
}

func (o CreateFieldOptions) values() options {
	sent := options{}
	sent.header("Idempotency-Key", o.IdempotencyKey)
	return sent
}

// CreateField — Create a field.
func (c *Client) CreateField(ctx context.Context, tableID string, body FieldCreate, options CreateFieldOptions) (Answer[Field], error) {
	return call[Field](ctx, c, request{method: "POST", path: path("/tables/%s/fields", tableID), options: options.values(), body: body, isWrite: true})
}

// UpdateFieldOptions are the values of the query and the headers. A zero one is not sent.
type UpdateFieldOptions struct {
	IdempotencyKey string
}

func (o UpdateFieldOptions) values() options {
	sent := options{}
	sent.header("Idempotency-Key", o.IdempotencyKey)
	return sent
}

// UpdateField — Rename a field or change its options.
func (c *Client) UpdateField(ctx context.Context, fieldID string, body UpdateFieldRequest, options UpdateFieldOptions) (Answer[Field], error) {
	return call[Field](ctx, c, request{method: "PATCH", path: path("/fields/%s", fieldID), options: options.values(), body: body, isWrite: true})
}

// ListRecordsOptions are the values of the query and the headers. A zero one is not sent.
type ListRecordsOptions struct {
	PageSize int
	Cursor   string
	FieldKey string
	Fields   []string
	Filter   json.RawMessage
	Sort     json.RawMessage
}

func (o ListRecordsOptions) values() options {
	sent := options{}
	sent.number("pageSize", o.PageSize)
	sent.text("cursor", o.Cursor)
	sent.text("fieldKey", o.FieldKey)
	sent.repeated("fields", o.Fields)
	sent.json("filter", o.Filter)
	sent.json("sort", o.Sort)
	return sent
}

// ListRecords — List records (filter, sort, fields, pagination).
func (c *Client) ListRecords(ctx context.Context, tableID string, options ListRecordsOptions) (Answer[RecordPage], error) {
	return call[RecordPage](ctx, c, request{method: "GET", path: path("/tables/%s/records", tableID), options: options.values(), isWrite: false})
}

// CreateRecordsOptions are the values of the query and the headers. A zero one is not sent.
type CreateRecordsOptions struct {
	IdempotencyKey string
	FieldKey       string
}

func (o CreateRecordsOptions) values() options {
	sent := options{}
	sent.header("Idempotency-Key", o.IdempotencyKey)
	sent.text("fieldKey", o.FieldKey)
	return sent
}

// CreateRecords — Create 1 to 10 records (atomic).
func (c *Client) CreateRecords(ctx context.Context, tableID string, body CreateRecordsRequest, options CreateRecordsOptions) (Answer[RecordList], error) {
	return call[RecordList](ctx, c, request{method: "POST", path: path("/tables/%s/records", tableID), options: options.values(), body: body, isWrite: true})
}

// UpdateRecordsOptions are the values of the query and the headers. A zero one is not sent.
type UpdateRecordsOptions struct {
	IdempotencyKey string
	FieldKey       string
}

func (o UpdateRecordsOptions) values() options {
	sent := options{}
	sent.header("Idempotency-Key", o.IdempotencyKey)
	sent.text("fieldKey", o.FieldKey)
	return sent
}

// UpdateRecords — Update 1 to 10 records, or upsert them (atomic).
func (c *Client) UpdateRecords(ctx context.Context, tableID string, body UpdateRecordsRequest, options UpdateRecordsOptions) (Answer[UpdateRecordsResponse], error) {
	return call[UpdateRecordsResponse](ctx, c, request{method: "PATCH", path: path("/tables/%s/records", tableID), options: options.values(), body: body, isWrite: true})
}

// DeleteRecordsOptions are the values of the query and the headers. A zero one is not sent.
type DeleteRecordsOptions struct {
	IdempotencyKey string
	IDs            []RecordID
}

func (o DeleteRecordsOptions) values() options {
	sent := options{}
	sent.header("Idempotency-Key", o.IdempotencyKey)
	sent.joined("ids", o.IDs)
	return sent
}

// DeleteRecords — Delete 1 to 10 records (atomic).
func (c *Client) DeleteRecords(ctx context.Context, tableID string, options DeleteRecordsOptions) (Answer[DeletedRecordList], error) {
	return call[DeletedRecordList](ctx, c, request{method: "DELETE", path: path("/tables/%s/records", tableID), options: options.values(), isWrite: true})
}

// QueryRecords — List records, parameters in the body.
func (c *Client) QueryRecords(ctx context.Context, tableID string, body RecordQuery) (Answer[RecordPage], error) {
	return call[RecordPage](ctx, c, request{method: "POST", path: path("/tables/%s/records/query", tableID), body: body, isWrite: false})
}

// GetRecordOptions are the values of the query and the headers. A zero one is not sent.
type GetRecordOptions struct {
	FieldKey string
}

func (o GetRecordOptions) values() options {
	sent := options{}
	sent.text("fieldKey", o.FieldKey)
	return sent
}

// GetRecord — Get a record.
func (c *Client) GetRecord(ctx context.Context, recordID string, options GetRecordOptions) (Answer[Record], error) {
	return call[Record](ctx, c, request{method: "GET", path: path("/records/%s", recordID), options: options.values(), isWrite: false})
}

// UpdateRecordOptions are the values of the query and the headers. A zero one is not sent.
type UpdateRecordOptions struct {
	IdempotencyKey string
	FieldKey       string
}

func (o UpdateRecordOptions) values() options {
	sent := options{}
	sent.header("Idempotency-Key", o.IdempotencyKey)
	sent.text("fieldKey", o.FieldKey)
	return sent
}

// UpdateRecord — Update a record.
func (c *Client) UpdateRecord(ctx context.Context, recordID string, body UpdateRecordRequest, options UpdateRecordOptions) (Answer[Record], error) {
	return call[Record](ctx, c, request{method: "PATCH", path: path("/records/%s", recordID), options: options.values(), body: body, isWrite: true})
}

// DeleteRecordOptions are the values of the query and the headers. A zero one is not sent.
type DeleteRecordOptions struct {
	IdempotencyKey string
}

func (o DeleteRecordOptions) values() options {
	sent := options{}
	sent.header("Idempotency-Key", o.IdempotencyKey)
	return sent
}

// DeleteRecord — Delete a record.
func (c *Client) DeleteRecord(ctx context.Context, recordID string, options DeleteRecordOptions) (Answer[DeletedRecord], error) {
	return call[DeletedRecord](ctx, c, request{method: "DELETE", path: path("/records/%s", recordID), options: options.values(), isWrite: true})
}

// ListVisualsOptions are the values of the query and the headers. A zero one is not sent.
type ListVisualsOptions struct {
	PageSize int
	Cursor   string
}

func (o ListVisualsOptions) values() options {
	sent := options{}
	sent.number("pageSize", o.PageSize)
	sent.text("cursor", o.Cursor)
	return sent
}

// ListVisuals — List the visuals of a base the user can see.
func (c *Client) ListVisuals(ctx context.Context, baseID string, options ListVisualsOptions) (Answer[VisualPage], error) {
	return call[VisualPage](ctx, c, request{method: "GET", path: path("/bases/%s/visuals", baseID), options: options.values(), isWrite: false})
}

// GetVisual — Get a visual (type, table, views).
func (c *Client) GetVisual(ctx context.Context, visualID string) (Answer[Visual], error) {
	return call[Visual](ctx, c, request{method: "GET", path: path("/visuals/%s", visualID), isWrite: false})
}

// ListDeletedRecordsOptions are the values of the query and the headers. A zero one is not sent.
type ListDeletedRecordsOptions struct {
	Since    string
	PageSize int
	Cursor   string
}

func (o ListDeletedRecordsOptions) values() options {
	sent := options{}
	sent.text("since", o.Since)
	sent.number("pageSize", o.PageSize)
	sent.text("cursor", o.Cursor)
	return sent
}

// ListDeletedRecords — List records deleted since a time (incremental sync).
func (c *Client) ListDeletedRecords(ctx context.Context, tableID string, options ListDeletedRecordsOptions) (Answer[DeletedRecordPage], error) {
	return call[DeletedRecordPage](ctx, c, request{method: "GET", path: path("/tables/%s/records/deleted", tableID), options: options.values(), isWrite: false})
}
