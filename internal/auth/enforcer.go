package auth

import (
	"strings"
)

// AccessRequest describes what a user wants to do.
type AccessRequest struct {
	UserID    int
	Roles     []string
	Table     string
	Column    string // empty = table-level check
	Operation string // create | read | update | delete | list | increment
}

// Decision is the result of an access check.
type Decision struct {
	Allowed      bool
	RowCondition string // SQL WHERE fragment to inject (empty = no restriction)
}

// Enforcer evaluates RBAC + ABAC + ACL permissions.
// Deny always beats allow. ACL (user-specific) beats role permissions.
// Wildcard '*' matches any resource or operation.
type Enforcer struct {
	perms   []Permission
	public  map[string][]string // resource → allowed operations
}

func NewEnforcer(perms []Permission, public map[string][]string) *Enforcer {
	return &Enforcer{perms: perms, public: public}
}

// Check evaluates whether the request is allowed and returns any row condition.
func (e *Enforcer) Check(req AccessRequest) Decision {
	// 1. Public resource check — bypass auth entirely
	if e.isPublic(req.Table, req.Operation) {
		return Decision{Allowed: true}
	}
	if req.Column != "" && e.isPublic(req.Table+"."+req.Column, req.Operation) {
		return Decision{Allowed: true}
	}

	// 2. Collect matching permissions (sorted by priority desc, ACL first)
	resource := req.Table
	if req.Column != "" {
		resource = req.Table + "." + req.Column
	}

	var rowCond string
	allowed := false
	denied := false

	for _, p := range e.perms {
		if !e.matchesResource(p, resource, req.Table) {
			continue
		}
		if !e.matchesOperation(p.Operations, req.Operation) {
			continue
		}

		if p.Effect == "deny" {
			denied = true
			break // deny wins immediately
		}
		if p.Effect == "allow" {
			allowed = true
			// Collect row condition from the most specific matching permission
			if p.ResourceType == "row" && p.ConditionSQL != "" && rowCond == "" {
				rowCond = p.ConditionSQL
			}
		}
	}

	if denied {
		return Decision{Allowed: false}
	}
	return Decision{Allowed: allowed, RowCondition: rowCond}
}

// CheckColumn checks column-level access.
func (e *Enforcer) CheckColumn(table, column, operation string) bool {
	// If no column-level permission exists, inherit table-level
	resource := table + "." + column
	for _, p := range e.perms {
		if p.ResourceType != "column" {
			continue
		}
		if !e.matchesResource(p, resource, table) {
			continue
		}
		if !e.matchesOperation(p.Operations, operation) {
			continue
		}
		if p.Effect == "deny" {
			return false
		}
	}
	return true // no column restriction = allowed
}

// AllowedColumns returns the subset of columns the user can access.
// nil = all columns allowed.
func (e *Enforcer) AllowedColumns(table string, allColumns []string, operation string) []string {
	// Check if any column-level deny rules exist for this table
	hasDeny := false
	for _, p := range e.perms {
		if p.ResourceType == "column" && strings.HasPrefix(p.Resource, table+".") && p.Effect == "deny" {
			hasDeny = true
			break
		}
	}
	if !hasDeny {
		return nil // no restrictions
	}

	var allowed []string
	for _, col := range allColumns {
		if e.CheckColumn(table, col, operation) {
			allowed = append(allowed, col)
		}
	}
	return allowed
}

// ResolveRowCondition returns the SQL condition to inject for row-level access.
// Returns empty string if no row restriction applies.
func (e *Enforcer) ResolveRowCondition(table string) string {
	for _, p := range e.perms {
		if p.ResourceType == "row" && e.matchesResource(p, table, table) && p.ConditionSQL != "" {
			return p.ConditionSQL
		}
	}
	return ""
}

func (e *Enforcer) isPublic(resource, operation string) bool {
	ops, ok := e.public[resource]
	if !ok {
		ops = e.public["*"]
	}
	for _, op := range ops {
		if op == "*" || strings.EqualFold(op, operation) {
			return true
		}
	}
	return false
}

func (e *Enforcer) matchesResource(p Permission, resource, table string) bool {
	r := p.Resource
	if r == "*" {
		return true
	}
	// Exact match
	if strings.EqualFold(r, resource) {
		return true
	}
	// Table wildcard: "products.*" matches "products.price"
	if strings.HasSuffix(r, ".*") {
		prefix := r[:len(r)-2]
		if strings.EqualFold(prefix, table) {
			return true
		}
	}
	return false
}

func (e *Enforcer) matchesOperation(ops []string, operation string) bool {
	for _, op := range ops {
		if op == "*" || strings.EqualFold(op, operation) {
			return true
		}
	}
	return false
}
