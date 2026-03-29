package database

import "strings"

// TypeConverter converts database-specific types to JDBC-style types
type TypeConverter struct {
	driver string
}

func NewTypeConverter(driver string) *TypeConverter {
	return &TypeConverter{driver: driver}
}

var toJdbcSimplified = map[string]string{
	"char":                    "varchar",
	"longvarchar":             "clob",
	"nchar":                   "varchar",
	"nvarchar":                "varchar",
	"longnvarchar":            "clob",
	"binary":                  "varbinary",
	"longvarbinary":           "blob",
	"tinyint":                 "integer",
	"smallint":                "integer",
	"real":                    "float",
	"numeric":                 "decimal",
	"nclob":                   "clob",
	"time_with_timezone":      "time",
	"timestamp_with_timezone": "timestamp",
}

var toJdbcMySQL = map[string]string{
	"tinyint(1)":    "boolean",
	"bit(1)":        "boolean",
	"tinyblob":      "blob",
	"mediumblob":    "blob",
	"longblob":      "blob",
	"tinytext":      "clob",
	"mediumtext":    "clob",
	"longtext":      "clob",
	"text":          "clob",
	"mediumint":     "integer",
	"int":           "integer",
	"polygon":       "geometry",
	"point":         "geometry",
	"linestring":    "geometry",
	"multipoint":    "geometry",
	"multilinestring": "geometry",
	"multipolygon":  "geometry",
	"datetime":      "timestamp",
	"year":          "integer",
	"enum":          "varchar",
	"set":           "varchar",
	"json":          "clob",
}

var toJdbcPgSQL = map[string]string{
	"bigserial":                "bigint",
	"bit varying":              "bit",
	"box":                      "geometry",
	"bytea":                    "blob",
	"bpchar":                   "char",
	"character varying":        "varchar",
	"character":                "char",
	"cidr":                     "varchar",
	"circle":                   "geometry",
	"double precision":         "double",
	"inet":                     "integer",
	"json":                     "clob",
	"jsonb":                    "clob",
	"line":                     "geometry",
	"lseg":                     "geometry",
	"macaddr":                  "varchar",
	"money":                    "decimal",
	"path":                     "geometry",
	"point":                    "geometry",
	"polygon":                  "geometry",
	"real":                     "float",
	"serial":                   "integer",
	"text":                     "clob",
	"time without time zone":   "time",
	"time with time zone":      "time_with_timezone",
	"timestamp without time zone": "timestamp",
	"timestamp with time zone": "timestamp_with_timezone",
	"uuid":                     "char",
	"xml":                      "clob",
}

var toJdbcSQLite = map[string]string{
	"tinytext":         "clob",
	"text":             "clob",
	"mediumtext":       "clob",
	"longtext":         "clob",
	"mediumint":        "integer",
	"int":              "integer",
	"bigint":           "bigint",
	"int2":             "smallint",
	"int4":             "integer",
	"int8":             "bigint",
	"double precision": "double",
	"datetime":         "timestamp",
}

var validJdbcTypes = map[string]bool{
	"bigint": true, "binary": true, "bit": true, "blob": true,
	"boolean": true, "char": true, "clob": true, "date": true,
	"decimal": true, "double": true, "float": true, "integer": true,
	"longnvarchar": true, "longvarbinary": true, "longvarchar": true,
	"nchar": true, "nclob": true, "numeric": true, "nvarchar": true,
	"real": true, "smallint": true, "time": true, "time_with_timezone": true,
	"timestamp": true, "timestamp_with_timezone": true, "tinyint": true,
	"varbinary": true, "varchar": true, "geometry": true,
}

func (tc *TypeConverter) ToJDBC(dataType, size string) string {
	jdbcType := strings.ToLower(dataType)

	// Check driver-specific with size
	driverMap := tc.getDriverMap()
	if mapped, ok := driverMap[jdbcType+"("+size+")"]; ok {
		jdbcType = mapped
	} else if mapped, ok := driverMap[jdbcType]; ok {
		jdbcType = mapped
	}

	// Check simplified
	if mapped, ok := toJdbcSimplified[jdbcType]; ok {
		jdbcType = mapped
	}

	if !validJdbcTypes[jdbcType] {
		jdbcType = "clob"
	}
	return jdbcType
}

func (tc *TypeConverter) getDriverMap() map[string]string {
	switch tc.driver {
	case "mysql":
		return toJdbcMySQL
	case "pgsql", "postgres":
		return toJdbcPgSQL
	case "sqlite":
		return toJdbcSQLite
	}
	return map[string]string{}
}
