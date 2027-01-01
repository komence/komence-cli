// Code generated from contract/openapi.yaml 2.0.1 by tools/generate. DO NOT EDIT.

package api

import "encoding/json"

// ContractVersion is the contract this client was written from.
const ContractVersion = "2.0.1"

// WorkspaceID — comes from the contract.
type WorkspaceID = string

// BaseID — comes from the contract.
type BaseID = string

// TableID — comes from the contract.
type TableID = string

// FieldID — comes from the contract.
type FieldID = string

// RecordID — comes from the contract.
type RecordID = string

// VisualID — comes from the contract.
type VisualID = string

// UserID — comes from the contract.
type UserID = string

// Error — comes from the contract.
type Error struct {
	Error ErrorError `json:"error"`
}

// PageInfo — A page may hold fewer than `pageSize` items, even none, while `hasMore` is true (a filter can leave few matches in what one page reads): keep following `nextCursor`.
type PageInfo struct {
	NextCursor *string `json:"nextCursor"`
	HasMore    bool    `json:"hasMore"`
}

// Role — comes from the contract.
type Role = string

// The values of Role known today. New ones may come.
const (
	RoleOwner   = "owner"
	RoleCreator = "creator"
	RoleEditor  = "editor"
	RoleReader  = "reader"
)

// User — comes from the contract.
type User struct {
	ID       UserID       `json:"id"`
	Name     string       `json:"name"`
	Email    string       `json:"email"`
	Language UserLanguage `json:"language,omitempty"`
}

// Workspace — comes from the contract.
type Workspace struct {
	ID          WorkspaceID `json:"id"`
	Name        string      `json:"name"`
	Role        Role        `json:"role"`
	CreatedTime string      `json:"createdTime"`
	ReadOnly    bool        `json:"readOnly"`
}

// Member — comes from the contract.
type Member struct {
	User   MemberUser   `json:"user"`
	Role   Role         `json:"role"`
	Status MemberStatus `json:"status"`
}

// Base — comes from the contract.
type Base struct {
	ID          BaseID      `json:"id"`
	WorkspaceID WorkspaceID `json:"workspaceId"`
	Name        string      `json:"name"`
	CreatedTime string      `json:"createdTime"`
	Source      BaseSource  `json:"source"`
}

// FieldType — The type of a field sets the format of its values.
type FieldType = string

// The values of FieldType known today. New ones may come.
const (
	FieldTypeText        = "text"
	FieldTypeLongText    = "longText"
	FieldTypeNumber      = "number"
	FieldTypePercent     = "percent"
	FieldTypeDate        = "date"
	FieldTypeCheckbox    = "checkbox"
	FieldTypeURL         = "url"
	FieldTypeSelect      = "select"
	FieldTypeMultiSelect = "multiSelect"
	FieldTypeRelation    = "relation"
	FieldTypeLookup      = "lookup"
	FieldTypeAttachment  = "attachment"
	FieldTypeFormula     = "formula"
)

// TextValue — A value of a `text` field.
type TextValue = string

// TextValueInput — Up to 500 characters.
type TextValueInput = string

// LongTextValue — A value of a `longText` field, with its line breaks (`\n`).
type LongTextValue = string

// LongTextValueInput — Up to 15 000 characters, line breaks as `\n`.
type LongTextValueInput = string

// NumberValue — A value of a `number` field, as stored, with all its decimals.
type NumberValue = json.Number

// NumberValueInput — Any number from -1e21 to 1e21, whatever its decimals.
type NumberValueInput = json.Number

// PercentValue — A fraction: 0.425 is 42.5 %.
type PercentValue = json.Number

// PercentValueInput — A fraction from -1e19 to 1e19, whatever its decimals: 0.425 is 42.5 %.
type PercentValueInput = json.Number

// DateValue — `YYYY-MM-DD`, with no time and no time zone.
type DateValue = string

// CheckboxValue — Always present in a response.
type CheckboxValue = bool

// URLValue — A read can return an older value that is not a URL: check its scheme before you make a link of it.
type URLValue = string

// URLValueInput — An absolute URL in `http:` or `https:`, up to 500 characters.
type URLValueInput = string

// SelectValue — The name of the option.
type SelectValue = string

// SelectValueInput — The name of an option (case ignored) or its `opt_` id, which survives a rename.
type SelectValueInput = string

// MultiSelectValue — The names of the options.
type MultiSelectValue = []SelectValue

// MultiSelectValueInput — Option names (case ignored) or `opt_` ids.
type MultiSelectValueInput = []SelectValueInput

// RelationValue — The ids of the linked records.
type RelationValue = []RecordID

// RelationValueInput — Ids of records of the linked table, 5 000 at most.
type RelationValueInput = []RecordID

// LookupValue — The values read through the relation, each in the format of its source field.
type LookupValue = []json.RawMessage

// Attachment — comes from the contract.
type Attachment struct {
	URL         string `json:"url"`
	Filename    string `json:"filename"`
	Size        int    `json:"size"`
	ExpiresTime string `json:"expiresTime"`
}

// AttachmentValue — The files of the field.
type AttachmentValue = []Attachment

// FormulaValue — A result kept as text or as a number, in some older tables only.
type FormulaValue = json.RawMessage

// FieldValue — A value in a response, in the format of the type of its field (see `FieldType`).
type FieldValue = json.RawMessage

// FieldValueInput — A value in a request, in the format of the type of its field (see `FieldType`), or `null` to empty the field.
type FieldValueInput = json.RawMessage

// Field — comes from the contract.
type Field struct {
	ID          FieldID      `json:"id"`
	Name        string       `json:"name"`
	Type        FieldType    `json:"type"`
	Options     FieldOptions `json:"options,omitempty"`
	ReadOnly    bool         `json:"readOnly"`
	Description *string      `json:"description"`
}

// FieldCreate — A field to create; `options` depend on `type` (required for relation and lookup).
type FieldCreate = json.RawMessage

// TableFieldCreate — A field that can be created with its table: any type of `FieldCreate` except `lookup`, whose relation must exist first.
type TableFieldCreate = json.RawMessage

// RecordFieldsInput — Field name (case ignored), or `fld_` id whatever `fieldKey` says, → value in the write format of its type.
type RecordFieldsInput = map[string]FieldValueInput

// Record — comes from the contract.
type Record struct {
	ID          RecordID              `json:"id"`
	CreatedTime string                `json:"createdTime"`
	UpdatedTime string                `json:"updatedTime"`
	Fields      map[string]FieldValue `json:"fields"`
}

// Filter — A condition or a group (`and` / `or`), 2 levels and 20 conditions at most, checked before evaluation.
type Filter = json.RawMessage

// Sort — Either `field` or `timestamp` (`createdTime`, `updatedTime`).
type Sort struct {
	Field     string `json:"field,omitempty"`
	Timestamp string `json:"timestamp,omitempty"`
	Direction string `json:"direction,omitempty"`
}

// View — comes from the contract.
type View struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	IsDefault bool   `json:"isDefault"`
}

// Visual — comes from the contract.
type Visual struct {
	ID      VisualID   `json:"id"`
	BaseID  BaseID     `json:"baseId"`
	Name    string     `json:"name"`
	Type    VisualType `json:"type"`
	TableID *TableID   `json:"tableId"`
	Views   []View     `json:"views"`
	URL     string     `json:"url"`
}

// TableSummary — comes from the contract.
type TableSummary struct {
	ID             TableID          `json:"id"`
	BaseID         BaseID           `json:"baseId"`
	Name           string           `json:"name"`
	Kind           TableSummaryKind `json:"kind"`
	PrimaryFieldID *FieldID         `json:"primaryFieldId"`
	RecordCount    *int             `json:"recordCount"`
	CreatedTime    string           `json:"createdTime"`
	Description    *string          `json:"description"`
}

// Table — comes from the contract.
type Table struct {
	ID             TableID   `json:"id"`
	BaseID         BaseID    `json:"baseId"`
	Name           string    `json:"name"`
	Kind           TableKind `json:"kind"`
	PrimaryFieldID *FieldID  `json:"primaryFieldId"`
	RecordCount    *int      `json:"recordCount"`
	CreatedTime    string    `json:"createdTime"`
	Description    *string   `json:"description"`
	Fields         []Field   `json:"fields"`
}

// WorkspacePage — comes from the contract.
type WorkspacePage struct {
	NextCursor *string     `json:"nextCursor"`
	HasMore    bool        `json:"hasMore"`
	Data       []Workspace `json:"data"`
}

// MemberPage — comes from the contract.
type MemberPage struct {
	NextCursor *string  `json:"nextCursor"`
	HasMore    bool     `json:"hasMore"`
	Data       []Member `json:"data"`
}

// BasePage — comes from the contract.
type BasePage struct {
	NextCursor *string `json:"nextCursor"`
	HasMore    bool    `json:"hasMore"`
	Data       []Base  `json:"data"`
}

// VisualPage — comes from the contract.
type VisualPage struct {
	NextCursor *string  `json:"nextCursor"`
	HasMore    bool     `json:"hasMore"`
	Data       []Visual `json:"data"`
}

// RecordPage — comes from the contract.
type RecordPage struct {
	NextCursor *string  `json:"nextCursor"`
	HasMore    bool     `json:"hasMore"`
	Data       []Record `json:"data"`
}

// TablePage — comes from the contract.
type TablePage struct {
	NextCursor *string           `json:"nextCursor"`
	HasMore    bool              `json:"hasMore"`
	Data       []json.RawMessage `json:"data"`
}

// CreateBaseRequest — comes from the contract.
type CreateBaseRequest struct {
	Name string `json:"name"`
}

// UpdateBaseRequest — comes from the contract.
type UpdateBaseRequest struct {
	Name string `json:"name"`
}

// CreateTableRequest — comes from the contract.
type CreateTableRequest struct {
	Name   string             `json:"name"`
	Fields []TableFieldCreate `json:"fields,omitempty"`
}

// UpdateTableRequest — comes from the contract.
type UpdateTableRequest struct {
	Name string `json:"name"`
}

// UpdateFieldRequest — comes from the contract.
type UpdateFieldRequest struct {
	Name    string            `json:"name,omitempty"`
	Options FieldOptionsInput `json:"options,omitempty"`
}

// CreateRecordsRequest — comes from the contract.
type CreateRecordsRequest struct {
	Records  []CreateRecordsRequestRecordsItem `json:"records"`
	Typecast *Typecast                         `json:"typecast,omitempty"`
}

// UpdateRecordsRequest — comes from the contract.
type UpdateRecordsRequest struct {
	Records  []UpdateRecordsRequestRecordsItem `json:"records"`
	Upsert   *UpdateRecordsRequestUpsert       `json:"upsert,omitempty"`
	Typecast *Typecast                         `json:"typecast,omitempty"`
}

// RecordQuery — comes from the contract.
type RecordQuery struct {
	Filter   Filter   `json:"filter,omitempty"`
	Sort     []Sort   `json:"sort,omitempty"`
	Fields   []string `json:"fields,omitempty"`
	FieldKey string   `json:"fieldKey,omitempty"`
	PageSize *int     `json:"pageSize,omitempty"`
	Cursor   string   `json:"cursor,omitempty"`
}

// UpdateRecordRequest — comes from the contract.
type UpdateRecordRequest struct {
	Fields   RecordFieldsInput `json:"fields"`
	Typecast *Typecast         `json:"typecast,omitempty"`
}

// Typecast — Convert values written as text: numbers in English or French format ("42", "42.5", "42,5", "1 200"; a single comma or point is the decimal mark: "1,200" is 1.2); percents as "42 %" or "42%" (→ 0.42); checkbox from true/false, oui/non, vrai/faux, 1/0 (case ignored); dates from any ISO 8601 date or instant (its day in Europe/Paris); multiSelect from a comma-separated string; an unknown select option is created at the end of the list (an `editor` may).
type Typecast = bool

// RecordList — comes from the contract.
type RecordList struct {
	Data []Record `json:"data"`
}

// UpdateRecordsResponse — comes from the contract.
type UpdateRecordsResponse struct {
	Data           []Record   `json:"data"`
	CreatedRecords []RecordID `json:"createdRecords,omitempty"`
	UpdatedRecords []RecordID `json:"updatedRecords,omitempty"`
}

// FieldList — comes from the contract.
type FieldList struct {
	Data []Field `json:"data"`
}

// DeletedRecord — comes from the contract.
type DeletedRecord struct {
	ID      RecordID `json:"id"`
	Deleted bool     `json:"deleted"`
}

// DeletedRecordList — comes from the contract.
type DeletedRecordList struct {
	Data []DeletedRecord `json:"data"`
}

// DeletedRecordEntry — comes from the contract.
type DeletedRecordEntry struct {
	ID          RecordID `json:"id"`
	DeletedTime string   `json:"deletedTime"`
}

// DeletedRecordPage — comes from the contract.
type DeletedRecordPage struct {
	NextCursor *string              `json:"nextCursor"`
	HasMore    bool                 `json:"hasMore"`
	Data       []DeletedRecordEntry `json:"data"`
}

// Choice — comes from the contract.
type Choice struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Color string `json:"color,omitempty"`
}

// ChoiceInput — In `PATCH /fields/{fieldId}`: `{ id }` alone keeps the option as it is; `{ id, name }` renames it; `{ name }` matches an existing option by name (case ignored), or creates one.
type ChoiceInput struct {
	ID    string `json:"id,omitempty"`
	Name  string `json:"name,omitempty"`
	Color string `json:"color,omitempty"`
}

// NumberOptions — comes from the contract.
type NumberOptions struct {
	Precision *int   `json:"precision,omitempty"`
	Unit      string `json:"unit,omitempty"`
}

// NumberOptionsInput — comes from the contract.
type NumberOptionsInput struct {
	Precision *int   `json:"precision,omitempty"`
	Unit      string `json:"unit,omitempty"`
}

// PercentOptions — comes from the contract.
type PercentOptions struct {
	Precision *int `json:"precision,omitempty"`
}

// PercentOptionsInput — comes from the contract.
type PercentOptionsInput struct {
	Precision *int `json:"precision,omitempty"`
}

// SelectOptions — comes from the contract.
type SelectOptions struct {
	Choices []Choice `json:"choices"`
}

// SelectOptionsInput — comes from the contract.
type SelectOptionsInput struct {
	Choices []ChoiceInput `json:"choices"`
}

// RelationOptions — comes from the contract.
type RelationOptions struct {
	LinkedTableID  TableID `json:"linkedTableId,omitempty"`
	ReverseFieldID FieldID `json:"reverseFieldId,omitempty"`
	Multiple       *bool   `json:"multiple,omitempty"`
}

// RelationOptionsInput — What `PATCH` takes back from a relation.
type RelationOptionsInput struct {
	LinkedTableID  TableID `json:"linkedTableId,omitempty"`
	ReverseFieldID FieldID `json:"reverseFieldId,omitempty"`
	Multiple       *bool   `json:"multiple,omitempty"`
}

// LookupOptions — comes from the contract.
type LookupOptions struct {
	RelationFieldID FieldID `json:"relationFieldId,omitempty"`
	SourceFieldID   FieldID `json:"sourceFieldId,omitempty"`
}

// LookupOptionsInput — What `PATCH` takes back from a lookup.
type LookupOptionsInput struct {
	RelationFieldID FieldID `json:"relationFieldId,omitempty"`
	SourceFieldID   FieldID `json:"sourceFieldId,omitempty"`
}

// CheckboxOptions — comes from the contract.
type CheckboxOptions struct {
	CheckedLabel   string `json:"checkedLabel,omitempty"`
	UncheckedLabel string `json:"uncheckedLabel,omitempty"`
}

// CheckboxOptionsInput — comes from the contract.
type CheckboxOptionsInput struct {
	CheckedLabel   string `json:"checkedLabel,omitempty"`
	UncheckedLabel string `json:"uncheckedLabel,omitempty"`
}

// FieldOptions — Depends on `type`: number NumberOptions, percent PercentOptions, select/multiSelect SelectOptions, relation RelationOptions, lookup LookupOptions, checkbox CheckboxOptions; none for the others.
type FieldOptions = json.RawMessage

// FieldOptionsInput — Depends on `type`: number NumberOptionsInput, percent PercentOptionsInput, select/multiSelect SelectOptionsInput, relation RelationOptionsInput, lookup LookupOptionsInput, checkbox CheckboxOptionsInput; none for the others.
type FieldOptionsInput = json.RawMessage

// FilterCondition — A field (name or `fld_` id) and exactly one operator.
type FilterCondition struct {
	Field          string            `json:"field"`
	Is             json.RawMessage   `json:"is,omitempty"`
	IsNot          json.RawMessage   `json:"isNot,omitempty"`
	Contains       string            `json:"contains,omitempty"`
	DoesNotContain string            `json:"doesNotContain,omitempty"`
	Lt             json.RawMessage   `json:"lt,omitempty"`
	Lte            json.RawMessage   `json:"lte,omitempty"`
	Gt             json.RawMessage   `json:"gt,omitempty"`
	Gte            json.RawMessage   `json:"gte,omitempty"`
	IsAnyOf        []json.RawMessage `json:"isAnyOf,omitempty"`
	IsNoneOf       []json.RawMessage `json:"isNoneOf,omitempty"`
	HasAnyOf       []json.RawMessage `json:"hasAnyOf,omitempty"`
	HasAllOf       []json.RawMessage `json:"hasAllOf,omitempty"`
	HasNoneOf      []json.RawMessage `json:"hasNoneOf,omitempty"`
	IsEmpty        json.RawMessage   `json:"isEmpty,omitempty"`
	IsNotEmpty     json.RawMessage   `json:"isNotEmpty,omitempty"`
}

// TimestampCondition — A record timestamp and exactly one operator.
type TimestampCondition struct {
	Timestamp string `json:"timestamp"`
	Is        string `json:"is,omitempty"`
	Lt        string `json:"lt,omitempty"`
	Lte       string `json:"lte,omitempty"`
	Gt        string `json:"gt,omitempty"`
	Gte       string `json:"gte,omitempty"`
}

// RelationCreateOptions — comes from the contract.
type RelationCreateOptions struct {
	LinkedTableID TableID `json:"linkedTableId"`
	Multiple      *bool   `json:"multiple,omitempty"`
}

// LookupCreateOptions — comes from the contract.
type LookupCreateOptions struct {
	RelationFieldID FieldID `json:"relationFieldId"`
	SourceFieldID   FieldID `json:"sourceFieldId"`
}

// TokenInfo — The same four values for a personal token and for a connected tool.
type TokenInfo struct {
	Scope       TokenInfoScope   `json:"scope"`
	Workspaces  json.RawMessage  `json:"workspaces"`
	ExpiresTime *string          `json:"expiresTime"`
	Version     TokenInfoVersion `json:"version"`
}

// Me — comes from the contract.
type Me struct {
	ID       UserID     `json:"id"`
	Name     string     `json:"name"`
	Email    string     `json:"email"`
	Language MeLanguage `json:"language,omitempty"`
	Token    TokenInfo  `json:"token"`
}

// ErrorError — comes from the contract.
type ErrorError struct {
	Code      ErrorErrorCode  `json:"code"`
	Message   string          `json:"message"`
	Field     string          `json:"field,omitempty"`
	Limit     ErrorErrorLimit `json:"limit,omitempty"`
	RequestID string          `json:"requestId"`
	FieldID   FieldID         `json:"fieldId,omitempty"`
}

// UserLanguage — The language the person uses Komence in.
type UserLanguage = string

// The values of UserLanguage known today. New ones may come.
const (
	UserLanguageFr = "fr"
	UserLanguageEn = "en"
)

// MemberUser — For a `reader` or an `editor`, active members only and without `email`; from `creator` up, `email` and the people invited (`status: invited`, `user` reduced to `{ email }` when they have no account).
type MemberUser struct {
	ID    UserID `json:"id,omitempty"`
	Name  string `json:"name,omitempty"`
	Email string `json:"email,omitempty"`
}

// MemberStatus — `active` for a person who joined, `invited` for one who has not answered yet.
type MemberStatus = string

// The values of MemberStatus known today. New ones may come.
const (
	MemberStatusActive  = "active"
	MemberStatusInvited = "invited"
)

// BaseSource — `airtable`: a base synced live from Airtable, with no Komence tables.
type BaseSource = string

// The values of BaseSource known today. New ones may come.
const (
	BaseSourceKomence  = "komence"
	BaseSourceAirtable = "airtable"
)

// VisualType — The kind of visual.
type VisualType = string

// The values of VisualType known today. New ones may come.
const (
	VisualTypeBlocks  = "blocks"
	VisualTypeFlow    = "flow"
	VisualTypeRoadmap = "roadmap"
)

// TableSummaryKind — A `flow` table has the relations Source, Cible, Intermédiaire and Éléments échangés; its first field is computed (« Source > Cible »), read only.
type TableSummaryKind = string

// The values of TableSummaryKind known today. New ones may come.
const (
	TableSummaryKindStandard = "standard"
	TableSummaryKindFlow     = "flow"
)

// TableKind — A `flow` table has the relations Source, Cible, Intermédiaire and Éléments échangés; its first field is computed (« Source > Cible »), read only.
type TableKind = string

// The values of TableKind known today. New ones may come.
const (
	TableKindStandard = "standard"
	TableKindFlow     = "flow"
)

// CreateRecordsRequestRecordsItem — comes from the contract.
type CreateRecordsRequestRecordsItem struct {
	Fields RecordFieldsInput `json:"fields"`
}

// UpdateRecordsRequestRecordsItem — comes from the contract.
type UpdateRecordsRequestRecordsItem struct {
	ID     RecordID          `json:"id,omitempty"`
	Fields RecordFieldsInput `json:"fields"`
}

// UpdateRecordsRequestUpsert — Records without `id` are matched on these fields (name or `fld_` id; text, longText, number, percent, date, url or select), compared like the filter `is` (case ignored for text; a select value may be its `opt_` id): updated if one record matches, created if none.
type UpdateRecordsRequestUpsert struct {
	MatchOn []string `json:"matchOn"`
}

// TokenInfoScope — Treat an unknown scope as `readOnly`.
type TokenInfoScope = string

// The values of TokenInfoScope known today. New ones may come.
const (
	TokenInfoScopeReadWrite = "readWrite"
	TokenInfoScopeReadOnly  = "readOnly"
)

// TokenInfoVersion — `v1` for a personal token created before v2, `v2` for every other access.
type TokenInfoVersion = string

// The values of TokenInfoVersion known today. New ones may come.
const (
	TokenInfoVersionV1 = "v1"
	TokenInfoVersionV2 = "v2"
)

// MeLanguage — The language the person uses Komence in.
type MeLanguage = string

// The values of MeLanguage known today. New ones may come.
const (
	MeLanguageFr = "fr"
	MeLanguageEn = "en"
)

// ErrorErrorCode — 400 VALIDATION_ERROR · 401 AUTHENTICATION_REQUIRED (missing, unknown, expired or revoked token: one answer) · 403 FORBIDDEN, WORKSPACE_READ_ONLY · 404 NOT_FOUND (unknown or invisible: same answer; also an unknown path) · 409 NAME_TAKEN, CONFLICT (only an `Idempotency-Key` replayed with another request or still in progress: no concurrency check in v2.0, the last write wins) · 422 PLAN_LIMIT_REACHED, UNPROCESSABLE · 429 RATE_LIMITED · 500 INTERNAL_ERROR (never caused by input) · 503 MAINTENANCE.
type ErrorErrorCode = string

// The values of ErrorErrorCode known today. New ones may come.
const (
	ErrorErrorCodeValidationError        = "VALIDATION_ERROR"
	ErrorErrorCodeAuthenticationRequired = "AUTHENTICATION_REQUIRED"
	ErrorErrorCodeForbidden              = "FORBIDDEN"
	ErrorErrorCodeWorkspaceReadOnly      = "WORKSPACE_READ_ONLY"
	ErrorErrorCodeNotFound               = "NOT_FOUND"
	ErrorErrorCodeNameTaken              = "NAME_TAKEN"
	ErrorErrorCodeConflict               = "CONFLICT"
	ErrorErrorCodePlanLimitReached       = "PLAN_LIMIT_REACHED"
	ErrorErrorCodeUnprocessable          = "UNPROCESSABLE"
	ErrorErrorCodeRateLimited            = "RATE_LIMITED"
	ErrorErrorCodeInternalError          = "INTERNAL_ERROR"
	ErrorErrorCodeMaintenance            = "MAINTENANCE"
)

// ErrorErrorLimit — PLAN_LIMIT_REACHED: the plan limit hit (bases, tables, visuals, records).
type ErrorErrorLimit = string

// The values of ErrorErrorLimit known today. New ones may come.
const (
	ErrorErrorLimitBases          = "bases"
	ErrorErrorLimitTables         = "tables"
	ErrorErrorLimitVisuals        = "visuals"
	ErrorErrorLimitRecords        = "records"
	ErrorErrorLimitToken          = "token"
	ErrorErrorLimitAccount        = "account"
	ErrorErrorLimitWorkspace      = "workspace"
	ErrorErrorLimitAuthentication = "authentication"
)
