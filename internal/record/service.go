package record

import (
	"database/sql"
	"fmt"
	"strings"

	"github.com/go-crud-api/internal/database"
)

// ── ReflectionCache ───────────────────────────────────────────────────────────

type ReflectionCache struct {
	db     *database.DB
	tables map[string]*database.Table
	names  []string
}

func NewReflectionCache(db *database.DB) (*ReflectionCache, error) {
	rc := &ReflectionCache{db: db, tables: make(map[string]*database.Table)}
	return rc, rc.loadTables()
}

func (rc *ReflectionCache) loadTables() error {
	tables, err := rc.db.Reflector().GetTables()
	if err != nil {
		return err
	}
	rc.names = make([]string, 0, len(tables))
	for _, t := range tables {
		full, err := rc.db.Reflector().ReflectTable(t.Name, t.RealName, t.Type)
		if err != nil {
			return err
		}
		rc.tables[t.Name] = full
		rc.names = append(rc.names, t.Name)
	}
	return nil
}

func (rc *ReflectionCache) HasTable(name string) bool        { _, ok := rc.tables[name]; return ok }
func (rc *ReflectionCache) GetTable(name string) *database.Table { return rc.tables[name] }
func (rc *ReflectionCache) GetTableNames() []string          { return rc.names }

func (rc *ReflectionCache) Refresh() error {
	rc.tables = make(map[string]*database.Table)
	rc.names = nil
	return rc.loadTables()
}

// ── ListDocument ──────────────────────────────────────────────────────────────

type ListDocument struct {
	Records []map[string]interface{} `json:"records"`
	Results int64                    `json:"results,omitempty"`
}

// ── Service ───────────────────────────────────────────────────────────────────

type Service struct {
	db         *database.DB
	reflection *ReflectionCache
}

func NewService(db *database.DB, reflection *ReflectionCache) *Service {
	return &Service{db: db, reflection: reflection}
}

func (s *Service) HasTable(name string) bool {
	return s.reflection.HasTable(name)
}

func (s *Service) HasPrimaryKey(name string) bool {
	t := s.reflection.GetTable(name)
	return t != nil && t.PK != nil
}

func (s *Service) GetType(name string) string {
	t := s.reflection.GetTable(name)
	if t == nil {
		return ""
	}
	return t.Type
}

func (s *Service) Ping() int64          { return s.db.Ping() }
func (s *Service) BeginTx() (*sql.Tx, error) { return s.db.BeginTx() }

// ── CRUD ──────────────────────────────────────────────────────────────────────

func (s *Service) Create(_ *sql.Tx, tableName string, record map[string]interface{}, _ map[string][]string) (interface{}, error) {
	table := s.reflection.GetTable(tableName)
	if table == nil {
		return nil, fmt.Errorf("table not found: %s", tableName)
	}
	return s.db.CreateSingle(table, sanitizeRecord(table, record, false, s.db.SoftDeleteColumn()))
}

func (s *Service) Read(tableName, id string, params map[string][]string) (map[string]interface{}, error) {
	table := s.reflection.GetTable(tableName)
	if table == nil {
		return nil, fmt.Errorf("table not found: %s", tableName)
	}
	colNames := getColumnNames(table, params, s.db.SoftDeleteEnabled(), s.db.SoftDeleteColumn())
	record, err := s.db.SelectSingle(table, colNames, id, database.NoCondition{})
	if err != nil || record == nil {
		return nil, err
	}
	records := []map[string]interface{}{record}
	if err := s.addJoins(table, records, params); err != nil {
		return nil, err
	}
	return records[0], nil
}

func (s *Service) Update(_ *sql.Tx, tableName, id string, record map[string]interface{}, _ map[string][]string) (int64, error) {
	table := s.reflection.GetTable(tableName)
	if table == nil {
		return 0, fmt.Errorf("table not found: %s", tableName)
	}
	return s.db.UpdateSingle(table, sanitizeRecord(table, record, true, s.db.SoftDeleteColumn()), id, database.NoCondition{})
}

func (s *Service) Delete(_ *sql.Tx, tableName, id string, _ map[string][]string) (int64, error) {
	table := s.reflection.GetTable(tableName)
	if table == nil {
		return 0, fmt.Errorf("table not found: %s", tableName)
	}
	// Soft delete: set is_active=0 instead of removing the row
	if s.db.SoftDeleteEnabled() {
		return s.db.SoftDeleteSingle(table, id, database.NoCondition{})
	}
	return s.db.DeleteSingle(table, id, database.NoCondition{})
}

func (s *Service) Increment(_ *sql.Tx, tableName, id string, record map[string]interface{}, _ map[string][]string) (int64, error) {
	table := s.reflection.GetTable(tableName)
	if table == nil {
		return 0, fmt.Errorf("table not found: %s", tableName)
	}
	return s.db.IncrementSingle(table, sanitizeRecord(table, record, true, s.db.SoftDeleteColumn()), id, database.NoCondition{})
}

func (s *Service) List(tableName string, params map[string][]string) (*ListDocument, error) {
	table := s.reflection.GetTable(tableName)
	if table == nil {
		return nil, fmt.Errorf("table not found: %s", tableName)
	}

	colNames := getColumnNames(table, params, s.db.SoftDeleteEnabled(), s.db.SoftDeleteColumn())
	cond := getCombinedConditions(table, params)
	ordering := getColumnOrdering(table, params)
	hasPage := len(params["page"]) > 0
	offset, limit := getPagination(params)

	var count int64 = -1
	if hasPage {
		var err error
		count, err = s.db.SelectCount(table, cond)
		if err != nil {
			return nil, err
		}
	}

	records, err := s.db.SelectAll(table, colNames, cond, ordering, offset, limit)
	if err != nil {
		return nil, err
	}
	if records == nil {
		records = []map[string]interface{}{}
	}

	if err := s.addJoins(table, records, params); err != nil {
		return nil, err
	}

	return &ListDocument{Records: records, Results: count}, nil
}

// ── Joins — one DB call per join level ───────────────────────────────────────
//
// The key insight: for each join relationship we collect ALL the FK/PK values
// from the current record set in one pass, then issue a single IN(...) query
// to fetch all related records at once. No per-record queries.

func (s *Service) addJoins(table *database.Table, records []map[string]interface{}, params map[string][]string) error {
	joins := params["join"]
	if len(joins) == 0 {
		return nil
	}
	for _, joinStr := range joins {
		t1 := table
		for _, t2Name := range strings.Split(joinStr, ",") {
			t2Name = strings.TrimSpace(t2Name)
			if !s.reflection.HasTable(t2Name) {
				continue
			}
			t2 := s.reflection.GetTable(t2Name)
			if err := s.joinTables(t1, t2, records, params); err != nil {
				return err
			}
			t1 = t2
		}
	}
	return nil
}

func (s *Service) joinTables(t1, t2 *database.Table, records []map[string]interface{}, params map[string][]string) error {
	colNames := getColumnNames(t2, params, s.db.SoftDeleteEnabled(), s.db.SoftDeleteColumn())

	if fks := t1.GetFKsTo(t2.Name); len(fks) > 0 {
		return s.joinBelongsTo(t1, t2, fks, colNames, records)
	}
	if fks := t2.GetFKsTo(t1.Name); len(fks) > 0 {
		return s.joinHasMany(t1, t2, fks, colNames, records)
	}
	if t3 := s.findHABTM(t1, t2); t3 != nil {
		return s.joinHABTM(t1, t2, t3, colNames, records)
	}
	return nil
}

// joinBelongsTo: t1.fk → t2.pk
// One query: SELECT * FROM t2 WHERE pk IN (all unique fk values across all records)
func (s *Service) joinBelongsTo(t1, t2 *database.Table, fks []*database.Column, colNames []string, records []map[string]interface{}) error {
	for _, fk := range fks {
		// Collect all unique FK values in one pass
		seen := map[string]bool{}
		for _, rec := range records {
			if v, ok := rec[fk.Name]; ok && v != nil {
				seen[fmt.Sprintf("%v", v)] = true
			}
		}
		if len(seen) == 0 {
			continue
		}
		ids := make([]string, 0, len(seen))
		for id := range seen {
			ids = append(ids, id)
		}

		// Single IN query for all related records
		related, err := s.db.SelectMultiple(t2, colNames, ids, database.NoCondition{})
		if err != nil {
			return err
		}

		// Index by PK for O(1) lookup
		byPK := make(map[string]map[string]interface{}, len(related))
		if t2.PK != nil {
			for _, r := range related {
				byPK[fmt.Sprintf("%v", r[t2.PK.Name])] = r
			}
		}

		// Replace FK scalar with the related object
		for i, rec := range records {
			if v, ok := rec[fk.Name]; ok && v != nil {
				if rel, ok := byPK[fmt.Sprintf("%v", v)]; ok {
					records[i][fk.Name] = rel
				}
			}
		}
	}
	return nil
}

// joinHasMany: t2.fk → t1.pk
// One query: SELECT * FROM t2 WHERE fk IN (all unique pk values across all records)
func (s *Service) joinHasMany(t1, t2 *database.Table, fks []*database.Column, colNames []string, records []map[string]interface{}) error {
	if t1.PK == nil {
		return nil
	}

	// Collect all unique PK values in one pass
	seen := map[string]bool{}
	for _, rec := range records {
		if v, ok := rec[t1.PK.Name]; ok && v != nil {
			seen[fmt.Sprintf("%v", v)] = true
		}
	}
	if len(seen) == 0 {
		return nil
	}
	ids := make([]string, 0, len(seen))
	for id := range seen {
		ids = append(ids, id)
	}

	for _, fk := range fks {
		// Single IN query for all related records
		fkCond := database.ColumnCondition{Column: fk, Operator: "in", Value: strings.Join(ids, ",")}
		related, err := s.db.SelectAll(t2, colNames, fkCond, nil, 0, -1)
		if err != nil {
			return err
		}

		// Group by FK value
		grouped := make(map[string][]map[string]interface{}, len(seen))
		for _, r := range related {
			key := fmt.Sprintf("%v", r[fk.Name])
			grouped[key] = append(grouped[key], r)
		}

		for i, rec := range records {
			if v, ok := rec[t1.PK.Name]; ok {
				key := fmt.Sprintf("%v", v)
				if group, ok := grouped[key]; ok {
					records[i][t2.Name] = group
				} else {
					records[i][t2.Name] = []map[string]interface{}{}
				}
			}
		}
	}
	return nil
}

// joinHABTM: t1 ←→ t3 ←→ t2
// Two queries total: one for the junction table, one for t2 records.
func (s *Service) joinHABTM(t1, t2, t3 *database.Table, colNames []string, records []map[string]interface{}) error {
	if t1.PK == nil || t2.PK == nil {
		return nil
	}
	fk1s := t3.GetFKsTo(t1.Name)
	fk2s := t3.GetFKsTo(t2.Name)
	if len(fk1s) == 0 || len(fk2s) == 0 {
		return nil
	}
	fk1, fk2 := fk1s[0], fk2s[0]

	// Collect all t1 PK values
	seen := map[string]bool{}
	for _, rec := range records {
		if v, ok := rec[t1.PK.Name]; ok && v != nil {
			seen[fmt.Sprintf("%v", v)] = true
		}
	}
	if len(seen) == 0 {
		return nil
	}
	t1IDs := make([]string, 0, len(seen))
	for id := range seen {
		t1IDs = append(t1IDs, id)
	}

	// Query 1: junction table — single IN query
	juncCond := database.ColumnCondition{Column: fk1, Operator: "in", Value: strings.Join(t1IDs, ",")}
	juncRows, err := s.db.SelectAll(t3, []string{fk1.Name, fk2.Name}, juncCond, nil, 0, -1)
	if err != nil {
		return err
	}

	// Collect unique t2 IDs from junction
	t2Seen := map[string]bool{}
	for _, jr := range juncRows {
		if v, ok := jr[fk2.Name]; ok && v != nil {
			t2Seen[fmt.Sprintf("%v", v)] = true
		}
	}
	if len(t2Seen) == 0 {
		for i, rec := range records {
			if _, ok := rec[t1.PK.Name]; ok {
				records[i][t2.Name] = []map[string]interface{}{}
			}
		}
		return nil
	}
	t2IDs := make([]string, 0, len(t2Seen))
	for id := range t2Seen {
		t2IDs = append(t2IDs, id)
	}

	// Query 2: t2 records — single IN query
	t2Records, err := s.db.SelectMultiple(t2, colNames, t2IDs, database.NoCondition{})
	if err != nil {
		return err
	}
	t2ByPK := make(map[string]map[string]interface{}, len(t2Records))
	for _, r := range t2Records {
		t2ByPK[fmt.Sprintf("%v", r[t2.PK.Name])] = r
	}

	// Build t1PK → []t2Records mapping
	mapping := make(map[string][]map[string]interface{}, len(seen))
	for _, jr := range juncRows {
		t1Key := fmt.Sprintf("%v", jr[fk1.Name])
		t2Key := fmt.Sprintf("%v", jr[fk2.Name])
		if t2Rec, ok := t2ByPK[t2Key]; ok {
			mapping[t1Key] = append(mapping[t1Key], t2Rec)
		}
	}

	for i, rec := range records {
		if v, ok := rec[t1.PK.Name]; ok {
			key := fmt.Sprintf("%v", v)
			if group, ok := mapping[key]; ok {
				records[i][t2.Name] = group
			} else {
				records[i][t2.Name] = []map[string]interface{}{}
			}
		}
	}
	return nil
}

func (s *Service) findHABTM(t1, t2 *database.Table) *database.Table {
	for _, name := range s.reflection.GetTableNames() {
		t3 := s.reflection.GetTable(name)
		if len(t3.GetFKsTo(t1.Name)) > 0 && len(t3.GetFKsTo(t2.Name)) > 0 {
			return t3
		}
	}
	return nil
}

// ── helpers ───────────────────────────────────────────────────────────────────

// sanitizeRecord removes unknown columns, optionally the PK, and always the soft-delete column.
func sanitizeRecord(table *database.Table, record map[string]interface{}, removePK bool, sdCol string) map[string]interface{} {
	result := make(map[string]interface{})
	for k, v := range record {
		if !table.HasColumn(k) {
			continue
		}
		if removePK && table.PK != nil && k == table.PK.Name {
			continue
		}
		// Never let callers set the soft-delete column directly
		if sdCol != "" && k == sdCol {
			continue
		}
		result[k] = v
	}
	return result
}

// getColumnNames returns column names based on include/exclude params,
// always excluding the soft-delete column from the logical list.
func getColumnNames(table *database.Table, params map[string][]string, softDelete bool, sdCol string) []string {
	all := table.ColumnNames()

	// Remove soft-delete column from the visible set
	if softDelete && sdCol != "" {
		filtered := all[:0:len(all)]
		for _, c := range all {
			if c != sdCol {
				filtered = append(filtered, c)
			}
		}
		all = filtered
	}

	if inc, ok := params["include"]; ok && len(inc) > 0 {
		incMap := map[string]bool{}
		for _, c := range strings.Split(inc[0], ",") {
			c = strings.TrimSpace(c)
			if strings.Contains(c, ".") {
				parts := strings.SplitN(c, ".", 2)
				if parts[0] == table.Name || parts[0] == "*" {
					incMap[parts[1]] = true
				}
			} else {
				incMap[c] = true
			}
		}
		var result []string
		for _, col := range all {
			if incMap[col] || incMap["*"] {
				result = append(result, col)
			}
		}
		return result
	}

	if exc, ok := params["exclude"]; ok && len(exc) > 0 {
		excMap := map[string]bool{}
		for _, c := range strings.Split(exc[0], ",") {
			c = strings.TrimSpace(c)
			if strings.Contains(c, ".") {
				parts := strings.SplitN(c, ".", 2)
				if parts[0] == table.Name || parts[0] == "*" {
					excMap[parts[1]] = true
				}
			} else {
				excMap[c] = true
			}
		}
		var result []string
		for _, col := range all {
			if !excMap[col] {
				result = append(result, col)
			}
		}
		return result
	}

	return all
}

func getCombinedConditions(table *database.Table, params map[string][]string) database.Condition {
	var andConds []database.Condition
	groups := map[string][]database.Condition{}

	for key, vals := range params {
		if !strings.HasPrefix(key, "filter") {
			continue
		}
		suffix := key[6:]
		for _, val := range vals {
			cond := database.ConditionFromString(table, val)
			if _, ok := cond.(database.NoCondition); !ok {
				groups[suffix] = append(groups[suffix], cond)
			}
		}
	}

	if conds, ok := groups[""]; ok {
		andConds = append(andConds, database.AndOf(conds))
	}

	var orConds []database.Condition
	for suffix, conds := range groups {
		if suffix != "" {
			orConds = append(orConds, database.AndOf(conds))
		}
	}
	if len(orConds) > 0 {
		andConds = append(andConds, database.OrOf(orConds))
	}

	return database.AndOf(andConds)
}

func getColumnOrdering(table *database.Table, params map[string][]string) [][]string {
	var ordering [][]string
	for _, order := range params["order"] {
		parts := strings.SplitN(order, ",", 2)
		colName := strings.TrimSpace(parts[0])
		if !table.HasColumn(colName) {
			continue
		}
		dir := "ASC"
		if len(parts) > 1 && strings.ToUpper(strings.TrimSpace(parts[1])) == "DESC" {
			dir = "DESC"
		}
		ordering = append(ordering, []string{colName, dir})
	}
	if len(ordering) == 0 && table.PK != nil {
		ordering = [][]string{{table.PK.Name, "ASC"}}
	}
	return ordering
}

func getPagination(params map[string][]string) (int64, int64) {
	const defaultPageSize = 20
	var offset, limit int64 = 0, -1

	if pages := params["page"]; len(pages) > 0 {
		parts := strings.SplitN(pages[0], ",", 2)
		var pageNum, pageSize int64 = 1, defaultPageSize
		fmt.Sscanf(parts[0], "%d", &pageNum)
		if len(parts) > 1 {
			fmt.Sscanf(parts[1], "%d", &pageSize)
		}
		if pageNum < 1 {
			pageNum = 1
		}
		offset = (pageNum - 1) * pageSize
		limit = pageSize
	}

	if sizes := params["size"]; len(sizes) > 0 {
		var sz int64
		fmt.Sscanf(sizes[0], "%d", &sz)
		if sz >= 0 {
			if limit >= 0 && sz < limit {
				limit = sz
			} else if limit < 0 {
				limit = sz
			}
		}
	}

	return offset, limit
}
