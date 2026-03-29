package database

import (
	"fmt"
	"strings"
)

// Condition types
type Condition interface {
	isCondition()
}

type NoCondition struct{}
type AndCondition struct{ Conditions []Condition }
type OrCondition struct{ Conditions []Condition }
type NotCondition struct{ Cond Condition }
type ColumnCondition struct {
	Column   *Column
	Operator string
	Value    string
}

func (NoCondition) isCondition()     {}
func (AndCondition) isCondition()    {}
func (OrCondition) isCondition()     {}
func (NotCondition) isCondition()    {}
func (ColumnCondition) isCondition() {}

func AndOf(conditions []Condition) Condition {
	var filtered []Condition
	for _, c := range conditions {
		if _, ok := c.(NoCondition); !ok {
			filtered = append(filtered, c)
		}
	}
	if len(filtered) == 0 {
		return NoCondition{}
	}
	if len(filtered) == 1 {
		return filtered[0]
	}
	return AndCondition{Conditions: filtered}
}

func OrOf(conditions []Condition) Condition {
	var filtered []Condition
	for _, c := range conditions {
		if _, ok := c.(NoCondition); !ok {
			filtered = append(filtered, c)
		}
	}
	if len(filtered) == 0 {
		return NoCondition{}
	}
	if len(filtered) == 1 {
		return filtered[0]
	}
	return OrCondition{Conditions: filtered}
}

// ConditionFromString parses "column,operator,value" filter string
func ConditionFromString(table *Table, filter string) Condition {
	parts := strings.SplitN(filter, ",", 3)
	if len(parts) < 2 {
		return NoCondition{}
	}
	colName := parts[0]
	operator := parts[1]
	value := ""
	if len(parts) == 3 {
		value = parts[2]
	}

	col := table.GetColumn(colName)
	if col == nil {
		return NoCondition{}
	}

	// Handle negation
	negate := false
	if strings.HasPrefix(operator, "n") && operator != "neq" {
		// check if it's a valid negation
		inner := operator[1:]
		validOps := map[string]bool{"cs": true, "sw": true, "ew": true, "eq": true, "lt": true, "le": true, "ge": true, "gt": true, "bt": true, "in": true, "is": true}
		if validOps[inner] {
			negate = true
			operator = inner
		}
	} else if operator == "neq" {
		negate = true
		operator = "eq"
	}

	var cond Condition
	if strings.HasPrefix(operator, "s") {
		cond = ColumnCondition{Column: col, Operator: operator, Value: value}
	} else {
		cond = ColumnCondition{Column: col, Operator: operator, Value: value}
	}

	if negate {
		return NotCondition{Cond: cond}
	}
	return cond
}

// ConditionsBuilder builds SQL WHERE clauses
type ConditionsBuilder struct {
	driver       string
	geometrySRID int
}

func NewConditionsBuilder(driver string, geometrySRID int) *ConditionsBuilder {
	return &ConditionsBuilder{driver: driver, geometrySRID: geometrySRID}
}

func (cb *ConditionsBuilder) GetWhereClause(cond Condition, args *[]interface{}) string {
	if _, ok := cond.(NoCondition); ok {
		return ""
	}
	return " WHERE " + cb.buildSQL(cond, args)
}

func (cb *ConditionsBuilder) buildSQL(cond Condition, args *[]interface{}) string {
	switch c := cond.(type) {
	case AndCondition:
		parts := make([]string, len(c.Conditions))
		for i, sub := range c.Conditions {
			parts[i] = cb.buildSQL(sub, args)
		}
		return "(" + strings.Join(parts, " AND ") + ")"
	case OrCondition:
		parts := make([]string, len(c.Conditions))
		for i, sub := range c.Conditions {
			parts[i] = cb.buildSQL(sub, args)
		}
		return "(" + strings.Join(parts, " OR ") + ")"
	case NotCondition:
		return "(NOT " + cb.buildSQL(c.Cond, args) + ")"
	case ColumnCondition:
		return cb.buildColumnCondition(c, args)
	}
	return "TRUE"
}

func (cb *ConditionsBuilder) quoteIdent(name string) string {
	if cb.driver == "mysql" {
		return "`" + name + "`"
	}
	return `"` + name + `"`
}

func (cb *ConditionsBuilder) buildColumnCondition(c ColumnCondition, args *[]interface{}) string {
	col := cb.quoteIdent(c.Column.RealName)
	op := c.Operator
	val := c.Value

	// Spatial operators
	if strings.HasPrefix(op, "s") && len(op) == 3 {
		return cb.buildSpatialCondition(cb.quoteIdent(c.Column.RealName), op, val, args)
	}

	switch op {
	case "cs":
		*args = append(*args, "%"+escapeLike(val)+"%")
		return col + " LIKE " + cb.placeholder(len(*args))
	case "sw":
		*args = append(*args, escapeLike(val)+"%")
		return col + " LIKE " + cb.placeholder(len(*args))
	case "ew":
		*args = append(*args, "%"+escapeLike(val))
		return col + " LIKE " + cb.placeholder(len(*args))
	case "eq":
		*args = append(*args, val)
		return col + " = " + cb.placeholder(len(*args))
	case "lt":
		*args = append(*args, val)
		return col + " < " + cb.placeholder(len(*args))
	case "le":
		*args = append(*args, val)
		return col + " <= " + cb.placeholder(len(*args))
	case "ge":
		*args = append(*args, val)
		return col + " >= " + cb.placeholder(len(*args))
	case "gt":
		*args = append(*args, val)
		return col + " > " + cb.placeholder(len(*args))
	case "bt":
		parts := strings.SplitN(val, ",", 2)
		if len(parts) == 2 {
			*args = append(*args, parts[0], parts[1])
			n := len(*args)
			return fmt.Sprintf("(%s >= %s AND %s <= %s)", col, cb.placeholder(n-1), col, cb.placeholder(n))
		}
		return "FALSE"
	case "in":
		parts := strings.Split(val, ",")
		if len(parts) == 0 {
			return "FALSE"
		}
		placeholders := make([]string, len(parts))
		for i, p := range parts {
			*args = append(*args, p)
			placeholders[i] = cb.placeholder(len(*args))
		}
		return col + " IN (" + strings.Join(placeholders, ",") + ")"
	case "is":
		return col + " IS NULL"
	}
	return "TRUE"
}

func (cb *ConditionsBuilder) buildSpatialCondition(col, op, val string, args *[]interface{}) string {	fnMap := map[string]string{
		"sco": "ST_Contains", "scr": "ST_Crosses", "sdi": "ST_Disjoint",
		"seq": "ST_Equals", "sin": "ST_Intersects", "sov": "ST_Overlaps",
		"sto": "ST_Touches", "swi": "ST_Within", "sic": "ST_IsClosed",
		"sis": "ST_IsSimple", "siv": "ST_IsValid",
	}
	noArgOps := map[string]bool{"sic": true, "sis": true, "siv": true}

	fn, ok := fnMap[op]
	if !ok {
		return "TRUE"
	}

	srid := cb.geometrySRID
	hasArg := !noArgOps[op]

	if hasArg {
		*args = append(*args, val)
		switch cb.driver {
		case "mysql":
			return fmt.Sprintf("%s(%s, ST_GeomFromText(%s,%d))=TRUE", fn, col, cb.placeholder(len(*args)), srid)
		case "pgsql", "postgres":
			return fmt.Sprintf("%s(%s, ST_GeomFromText(%s,%d))=TRUE", fn, col, cb.placeholder(len(*args)), srid)
		}
	}
	return fmt.Sprintf("%s(%s)=TRUE", fn, col)
}

func (cb *ConditionsBuilder) placeholder(n int) string {
	if cb.driver == "pgsql" || cb.driver == "postgres" {
		return fmt.Sprintf("$%d", n)
	}
	return "?"
}

func escapeLike(s string) string {
	s = strings.ReplaceAll(s, "%", "\\%")
	s = strings.ReplaceAll(s, "_", "\\_")
	return s
}
