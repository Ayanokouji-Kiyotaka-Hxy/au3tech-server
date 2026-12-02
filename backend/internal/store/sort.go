package store

import "strings"

// 排序方向
const (
	SortOrderAsc  = "asc"
	SortOrderDesc = "desc"
)

// normalizeSortOrder 归一化排序方向：
// 兼容 asc/ascending、desc/descending，非法值按升序处理。
func normalizeSortOrder(order string) string {
	switch strings.ToLower(strings.TrimSpace(order)) {
	case SortOrderDesc, "descending":
		return SortOrderDesc
	case SortOrderAsc, "ascending":
		return SortOrderAsc
	default:
		return SortOrderAsc
	}
}

// resolveOrderBy 生成 ORDER BY 子句。
//
// allowed 为「前端字段名 -> SQL 排序表达式」白名单，非法字段不会进入 SQL；
// tieBreaker 为同值记录的次级排序键（保证分页结果顺序稳定）；
// fallback 为未命中白名单（未传 sortBy）时使用的默认排序。
func resolveOrderBy(sortBy, sortOrder string, allowed map[string]string, tieBreaker, fallback string) string {
	expr, ok := allowed[strings.TrimSpace(sortBy)]
	if !ok || expr == "" {
		return fallback
	}

	dir := "ASC"
	if normalizeSortOrder(sortOrder) == SortOrderDesc {
		dir = "DESC"
	}

	clause := expr + " " + dir
	if tieBreaker != "" {
		clause += ", " + tieBreaker + " " + dir
	}
	return clause
}
