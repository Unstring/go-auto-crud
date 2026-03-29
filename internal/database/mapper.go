package database

import "strings"

// NameMapper handles table/column name mappings for legacy systems
type NameMapper struct {
	tableMap  map[string]string // realName -> mappedName
	columnMap map[string]string // "realTable.realCol" -> mappedCol
	reverseTable  map[string]string // mappedName -> realName
	reverseColumn map[string]string // "realTable.mappedCol" -> realCol
}

func NewNameMapper(mapping map[string]string) *NameMapper {
	m := &NameMapper{
		tableMap:      make(map[string]string),
		columnMap:     make(map[string]string),
		reverseTable:  make(map[string]string),
		reverseColumn: make(map[string]string),
	}
	for from, to := range mapping {
		if strings.Contains(from, ".") {
			// column mapping: "table.col=mappedTable.mappedCol"
			fromParts := strings.SplitN(from, ".", 2)
			toParts := strings.SplitN(to, ".", 2)
			if len(fromParts) == 2 && len(toParts) == 2 {
				key := fromParts[0] + "." + fromParts[1]
				m.columnMap[key] = toParts[1]
				m.reverseColumn[fromParts[0]+"."+toParts[1]] = fromParts[1]
			}
		} else {
			// table mapping: "realTable=mappedTable"
			m.tableMap[from] = to
			m.reverseTable[to] = from
		}
	}
	return m
}

func (m *NameMapper) GetTableName(realName string) string {
	if mapped, ok := m.tableMap[realName]; ok {
		return mapped
	}
	return realName
}

func (m *NameMapper) GetTableRealName(name string) string {
	if real, ok := m.reverseTable[name]; ok {
		return real
	}
	return name
}

func (m *NameMapper) GetColumnName(tableRealName, colRealName string) string {
	key := tableRealName + "." + colRealName
	if mapped, ok := m.columnMap[key]; ok {
		return mapped
	}
	return colRealName
}

func (m *NameMapper) GetColumnRealName(tableRealName, colName string) string {
	key := tableRealName + "." + colName
	if real, ok := m.reverseColumn[key]; ok {
		return real
	}
	return colName
}
