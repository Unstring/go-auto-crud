package controller

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sort"
	"strings"

	"github.com/go-crud-api/internal/database"
	"github.com/go-crud-api/internal/record"
)

// OpenAPIController generates a full OpenAPI 3.0 spec from the reflected schema,
// matching the output style of PHP-CRUD-API.
type OpenAPIController struct {
	reflection *record.ReflectionCache
	responder  *Responder
	baseInfo   map[string]interface{}
	basePath   string
}

func NewOpenAPIController(reflection *record.ReflectionCache, responder *Responder, openAPIBase, basePath string) *OpenAPIController {
	base := map[string]interface{}{}
	json.Unmarshal([]byte(openAPIBase), &base)
	return &OpenAPIController{
		reflection: reflection,
		responder:  responder,
		baseInfo:   base,
		basePath:   strings.TrimRight(basePath, "/"),
	}
}

func (oc *OpenAPIController) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		oc.responder.Error(w, ErrOperationNotSupported, r.Method)
		return
	}
	oc.responder.Success(w, oc.build())
}

// ── spec builder ──────────────────────────────────────────────────────────────

func (oc *OpenAPIController) build() map[string]interface{} {
	// ── info ──────────────────────────────────────────────────────────────────
	info := map[string]interface{}{
		"title":   "Go-CRUD-API",
		"version": "1.0.0",
	}
	if bi, ok := oc.baseInfo["info"].(map[string]interface{}); ok {
		for k, v := range bi {
			info[k] = v
		}
	}

	// ── components ────────────────────────────────────────────────────────────
	schemas := map[string]interface{}{}
	// Standard error schema
	schemas["error"] = map[string]interface{}{
		"type": "object",
		"properties": map[string]interface{}{
			"code":    map[string]interface{}{"type": "integer", "format": "int32"},
			"message": map[string]interface{}{"type": "string"},
		},
	}

	// Per-table schemas
	tableNames := oc.reflection.GetTableNames()
	sort.Strings(tableNames)

	for _, name := range tableNames {
		table := oc.reflection.GetTable(name)
		if table == nil {
			continue
		}
		schemas[name] = oc.tableSchema(table, false)
		schemas[name+"-input"] = oc.tableSchema(table, true) // write schema (no PK, no readOnly)
		schemas[name+"-list"] = map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"records": map[string]interface{}{
					"type":  "array",
					"items": map[string]interface{}{"$ref": "#/components/schemas/" + name},
				},
				"results": map[string]interface{}{
					"type":        "integer",
					"format":      "int64",
					"description": "Total record count (only present when ?page= is used)",
				},
			},
			"required": []string{"records"},
		}
	}

	components := map[string]interface{}{
		"schemas": schemas,
		"responses": map[string]interface{}{
			"error": map[string]interface{}{
				"description": "Error response",
				"content": map[string]interface{}{
					"application/json": map[string]interface{}{
						"schema": map[string]interface{}{"$ref": "#/components/schemas/error"},
					},
				},
			},
		},
	}

	// ── paths ─────────────────────────────────────────────────────────────────
	paths := map[string]interface{}{}
	for _, name := range tableNames {
		table := oc.reflection.GetTable(name)
		if table == nil {
			continue
		}
		isView := table.Type == "view"
		hasPK := table.PK != nil

		listPath := oc.basePath + "/records/" + name
		itemPath := oc.basePath + "/records/" + name + "/{id}"

		// ── collection endpoint (/records/{table}) ────────────────────────────
		collectionOps := map[string]interface{}{}

		// GET list
		collectionOps["get"] = oc.listOp(name, table)

		// POST create (tables only)
		if !isView && hasPK {
			collectionOps["post"] = oc.createOp(name)
		}

		paths[listPath] = collectionOps

		// ── item endpoint (/records/{table}/{id}) ─────────────────────────────
		if hasPK {
			itemOps := map[string]interface{}{}
			itemOps["get"] = oc.readOp(name, table)
			if !isView {
				itemOps["put"] = oc.updateOp(name)
				itemOps["delete"] = oc.deleteOp(name)
				itemOps["patch"] = oc.incrementOp(name)
			}
			paths[itemPath] = itemOps
		}
	}

	return map[string]interface{}{
		"openapi":    "3.0.0",
		"info":       info,
		"paths":      paths,
		"components": components,
	}
}

// ── schema builders ───────────────────────────────────────────────────────────

// tableSchema builds a JSON Schema object for a table.
// When input=true it omits the PK (auto-generated) and marks it as a write schema.
func (oc *OpenAPIController) tableSchema(table *database.Table, input bool) map[string]interface{} {
	properties := map[string]interface{}{}
	var required []string

	colNames := table.ColumnNames()
	sort.Strings(colNames)

	for _, colName := range colNames {
		col := table.GetColumn(colName)
		if col == nil {
			continue
		}
		// Input schema: skip PK (it's auto-generated)
		if input && col.IsPK {
			continue
		}

		prop := columnSchema(col)

		// Mark FK columns with a description
		if col.FK != "" {
			prop["description"] = fmt.Sprintf("Foreign key → %s", col.FK)
			prop["x-fk"] = col.FK
		}

		// PK is readOnly in the read schema
		if !input && col.IsPK {
			prop["readOnly"] = true
		}

		properties[colName] = prop

		// Required = not nullable and not PK (PK is auto on create)
		if !col.Nullable && !col.IsPK && input {
			required = append(required, colName)
		}
	}

	schema := map[string]interface{}{
		"type":       "object",
		"properties": properties,
	}
	if len(required) > 0 {
		sort.Strings(required)
		schema["required"] = required
	}
	return schema
}

// columnSchema converts a reflected column to an OpenAPI property schema.
func columnSchema(col *database.Column) map[string]interface{} {
	prop := map[string]interface{}{}

	switch col.Type {
	case "integer", "smallint", "tinyint":
		prop["type"] = "integer"
		prop["format"] = "int32"
	case "bigint":
		prop["type"] = "integer"
		prop["format"] = "int64"
	case "float", "real":
		prop["type"] = "number"
		prop["format"] = "float"
	case "double":
		prop["type"] = "number"
		prop["format"] = "double"
	case "decimal", "numeric":
		prop["type"] = "number"
		if col.Precision > 0 {
			prop["x-precision"] = col.Precision
		}
		if col.Scale > 0 {
			prop["x-scale"] = col.Scale
		}
	case "boolean":
		prop["type"] = "boolean"
	case "date":
		prop["type"] = "string"
		prop["format"] = "date"
	case "time", "time_with_timezone":
		prop["type"] = "string"
		prop["format"] = "time"
	case "timestamp", "timestamp_with_timezone":
		prop["type"] = "string"
		prop["format"] = "date-time"
	case "blob", "varbinary", "binary":
		prop["type"] = "string"
		prop["format"] = "byte" // base64
	case "geometry":
		prop["type"] = "string"
		prop["description"] = "WKT geometry string"
		prop["x-geometry"] = true
	case "varchar":
		prop["type"] = "string"
		if col.Length > 0 {
			prop["maxLength"] = col.Length
		}
	case "char":
		prop["type"] = "string"
		if col.Length > 0 {
			prop["maxLength"] = col.Length
			prop["minLength"] = col.Length
		}
	default: // clob, text, etc.
		prop["type"] = "string"
	}

	if col.Nullable {
		prop["nullable"] = true
	}

	return prop
}

// ── operation builders ────────────────────────────────────────────────────────

func (oc *OpenAPIController) listOp(name string, table *database.Table) map[string]interface{} {
	return map[string]interface{}{
		"operationId": "list-" + name,
		"summary":     "List " + name + " records",
		"tags":        []string{name},
		"parameters":  listQueryParams(table),
		"responses": map[string]interface{}{
			"200": map[string]interface{}{
				"description": "List of " + name,
				"content": jsonContent(map[string]interface{}{
					"$ref": "#/components/schemas/" + name + "-list",
				}),
			},
			"404": errorRef("Table not found"),
		},
	}
}

func (oc *OpenAPIController) readOp(name string, table *database.Table) map[string]interface{} {
	return map[string]interface{}{
		"operationId": "read-" + name,
		"summary":     "Read a " + name + " record",
		"tags":        []string{name},
		"parameters":  append(idParam(table), readQueryParams(table)...),
		"responses": map[string]interface{}{
			"200": map[string]interface{}{
				"description": name + " record",
				"content": jsonContent(map[string]interface{}{
					"$ref": "#/components/schemas/" + name,
				}),
			},
			"404": errorRef("Record not found"),
		},
	}
}

func (oc *OpenAPIController) createOp(name string) map[string]interface{} {
	return map[string]interface{}{
		"operationId": "create-" + name,
		"summary":     "Create a " + name + " record",
		"tags":        []string{name},
		"requestBody": map[string]interface{}{
			"required": true,
			"description": "Single record or array of records for batch insert",
			"content": map[string]interface{}{
				"application/json": map[string]interface{}{
					"schema": map[string]interface{}{
						"oneOf": []interface{}{
							map[string]interface{}{"$ref": "#/components/schemas/" + name + "-input"},
							map[string]interface{}{
								"type":  "array",
								"items": map[string]interface{}{"$ref": "#/components/schemas/" + name + "-input"},
							},
						},
					},
				},
			},
		},
		"responses": map[string]interface{}{
			"200": map[string]interface{}{
				"description": "Primary key of created record, or array of keys for batch",
				"content": jsonContent(map[string]interface{}{
					"oneOf": []interface{}{
						map[string]interface{}{"type": "integer"},
						map[string]interface{}{"type": "string"},
						map[string]interface{}{"type": "array", "items": map[string]interface{}{"type": "integer"}},
					},
				}),
			},
			"422": errorRef("Validation error"),
		},
	}
}

func (oc *OpenAPIController) updateOp(name string) map[string]interface{} {
	return map[string]interface{}{
		"operationId": "update-" + name,
		"summary":     "Update a " + name + " record",
		"tags":        []string{name},
		"parameters":  idParam(nil),
		"requestBody": map[string]interface{}{
			"required":    true,
			"description": "Fields to update (partial). For batch: comma-separated IDs and array body.",
			"content": map[string]interface{}{
				"application/json": map[string]interface{}{
					"schema": map[string]interface{}{
						"oneOf": []interface{}{
							map[string]interface{}{"$ref": "#/components/schemas/" + name + "-input"},
							map[string]interface{}{
								"type":  "array",
								"items": map[string]interface{}{"$ref": "#/components/schemas/" + name + "-input"},
							},
						},
					},
				},
			},
		},
		"responses": map[string]interface{}{
			"200": map[string]interface{}{
				"description": "Number of rows updated",
				"content":     jsonContent(map[string]interface{}{"type": "integer"}),
			},
			"404": errorRef("Record not found"),
		},
	}
}

func (oc *OpenAPIController) deleteOp(name string) map[string]interface{} {
	return map[string]interface{}{
		"operationId": "delete-" + name,
		"summary":     "Delete a " + name + " record",
		"tags":        []string{name},
		"parameters":  idParam(nil),
		"responses": map[string]interface{}{
			"200": map[string]interface{}{
				"description": "Number of rows deleted",
				"content":     jsonContent(map[string]interface{}{"type": "integer"}),
			},
			"404": errorRef("Record not found"),
		},
	}
}

func (oc *OpenAPIController) incrementOp(name string) map[string]interface{} {
	return map[string]interface{}{
		"operationId": "increment-" + name,
		"summary":     "Atomically increment " + name + " fields (PATCH)",
		"tags":        []string{name},
		"parameters":  idParam(nil),
		"requestBody": map[string]interface{}{
			"required":    true,
			"description": "Fields and amounts to increment (numeric columns only)",
			"content": map[string]interface{}{
				"application/json": map[string]interface{}{
					"schema": map[string]interface{}{"$ref": "#/components/schemas/" + name + "-input"},
				},
			},
		},
		"responses": map[string]interface{}{
			"200": map[string]interface{}{
				"description": "Number of rows updated",
				"content":     jsonContent(map[string]interface{}{"type": "integer"}),
			},
			"404": errorRef("Record not found"),
		},
	}
}

// ── parameter builders ────────────────────────────────────────────────────────

// idParam returns the {id} path parameter.
// When table is provided, the schema type is derived from the PK column type.
func idParam(table *database.Table) []map[string]interface{} {
	schema := map[string]interface{}{"type": "string"}
	desc := "Primary key value. Use comma-separated values for batch operations."
	if table != nil && table.PK != nil {
		s := columnSchema(table.PK)
		if t, ok := s["type"].(string); ok {
			schema["type"] = t
		}
		if f, ok := s["format"].(string); ok {
			schema["format"] = f
		}
	}
	return []map[string]interface{}{{
		"name":        "id",
		"in":          "path",
		"required":    true,
		"description": desc,
		"schema":      schema,
	}}
}

// listQueryParams returns all query parameters for a list operation.
func listQueryParams(table *database.Table) []map[string]interface{} {
	params := []map[string]interface{}{
		qp("filter", "string", "Filter: column,operator,value  (e.g. name,eq,Alice). Operators: cs sw ew eq lt le ge gt bt in is (prefix n to negate)"),
		qp("include", "string", "Comma-separated columns to include (e.g. id,name or table.*)"),
		qp("exclude", "string", "Comma-separated columns to exclude"),
		qp("order", "string", "Sort: column[,asc|desc]  (repeat for multi-column)"),
		qp("size", "integer", "Limit number of returned records"),
		qp("page", "string", "Pagination: page[,pageSize]  (e.g. 1 or 1,20). Returns 'results' count."),
		qp("join", "string", "Join related tables: table[,table2]  (repeat for multiple joins)"),
	}

	// Add per-column filter examples as x-extensions (informational)
	if table != nil {
		colNames := table.ColumnNames()
		sort.Strings(colNames)
		var examples []string
		for _, c := range colNames {
			examples = append(examples, c+",eq,value")
		}
		if len(examples) > 0 {
			params[0]["x-filter-examples"] = examples[:min(3, len(examples))]
		}
	}

	return params
}

// readQueryParams returns query parameters for a single-record read.
func readQueryParams(_ *database.Table) []map[string]interface{} {
	return []map[string]interface{}{
		qp("include", "string", "Comma-separated columns to include"),
		qp("exclude", "string", "Comma-separated columns to exclude"),
		qp("join", "string", "Join related tables"),
	}
}

func qp(name, typ, desc string) map[string]interface{} {
	return map[string]interface{}{
		"name":        name,
		"in":          "query",
		"description": desc,
		"schema":      map[string]interface{}{"type": typ},
	}
}

// ── response helpers ──────────────────────────────────────────────────────────

func jsonContent(schema map[string]interface{}) map[string]interface{} {
	return map[string]interface{}{
		"application/json": map[string]interface{}{
			"schema": schema,
		},
	}
}

func errorRef(desc string) map[string]interface{} {
	return map[string]interface{}{
		"description": desc,
		"content": map[string]interface{}{
			"application/json": map[string]interface{}{
				"schema": map[string]interface{}{"$ref": "#/components/schemas/error"},
			},
		},
	}
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
