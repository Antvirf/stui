package model

import (
	"strings"

	"github.com/antvirf/stui/internal/config"
)

type columnKind uint8

const (
	columnKindNormal columnKind = iota
	columnKindDivided
	columnKindRatio
)

type columnSpec struct {
	kind             columnKind
	keyIndex         int
	componentIndexes []int
	componentTypes   []CellType
	fieldType        CellType
	invalidRatio     bool
}

// parsePlan maps a table's configured columns to the raw fields that need to be
// extracted from command output. Building it once avoids per-row maps and
// repeated column metadata work.
type parsePlan struct {
	rawKeys    []string
	keyIndexes map[string]int
	columns    []columnSpec
}

func newParsePlan(columns *[]config.ColumnConfig) *parsePlan {
	p := &parsePlan{
		keyIndexes: make(map[string]int, len(*columns)*2),
		columns:    make([]columnSpec, len(*columns)),
	}

	addKey := func(key string) int {
		if idx, ok := p.keyIndexes[key]; ok {
			return idx
		}
		idx := len(p.rawKeys)
		p.rawKeys = append(p.rawKeys, key)
		p.keyIndexes[key] = idx
		return idx
	}

	for j := range *columns {
		col := &(*columns)[j]

		if col.ComputedColumn && col.ComputationType == "ratio" {
			components := strings.Split(col.RawName, "//")
			if len(components) != 2 {
				p.columns[j] = columnSpec{kind: columnKindRatio, invalidRatio: true}
				continue
			}
			numeratorField := strings.TrimSpace(components[0])
			denominatorField := strings.TrimSpace(components[1])
			p.columns[j] = columnSpec{
				kind:             columnKindRatio,
				componentIndexes: []int{addKey(numeratorField), addKey(denominatorField)},
				componentTypes:   []CellType{GetFieldType(numeratorField), GetFieldType(denominatorField)},
			}
			continue
		}

		if col.DividedByColumn {
			components := strings.Split(col.RawName, "//")
			indexes := make([]int, len(components))
			for k, component := range components {
				indexes[k] = addKey(component)
			}
			p.columns[j] = columnSpec{
				kind:             columnKindDivided,
				componentIndexes: indexes,
			}
			continue
		}

		p.columns[j] = columnSpec{
			kind:      columnKindNormal,
			keyIndex:  addKey(col.DisplayName),
			fieldType: GetFieldType(col.DisplayName),
		}
	}

	return p
}

// buildTableDataFromRawRows converts raw, plan-aligned string rows into typed
// TableData rows.
func buildTableDataFromRawRows(rawRows [][]string, plan *parsePlan, columns *[]config.ColumnConfig, computeColumnWidths bool) *TableData {
	rows := make([][]CellValue, 0, len(rawRows))
	for _, rawRow := range rawRows {
		row := make([]CellValue, len(*columns))
		for j := range *columns {
			col := &(*columns)[j]
			spec := &plan.columns[j]

			switch spec.kind {
			case columnKindRatio:
				if spec.invalidRatio {
					row[j] = NewStringValue("ERROR: Invalid ratio format")
					continue
				}
				numeratorVal := parseTypedValue(rawRow[spec.componentIndexes[0]], spec.componentTypes[0])
				denominatorVal := parseTypedValue(rawRow[spec.componentIndexes[1]], spec.componentTypes[1])
				row[j] = NewRatioValue(numeratorVal, denominatorVal)

			case columnKindDivided:
				var sb strings.Builder
				for k, idx := range spec.componentIndexes {
					if k > 0 {
						sb.WriteString(" / ")
					}
					sb.WriteString(rawRow[idx])
				}
				row[j] = parseTypedValue(sb.String(), TypeString)

			default:
				row[j] = parseTypedValue(rawRow[spec.keyIndex], spec.fieldType)
			}

			if computeColumnWidths {
				displayLen := len(row[j].Display())
				col.Width = min(
					max(displayLen, col.Width),
					config.MaximumColumnWidth,
				)
			}
		}
		rows = append(rows, row)
	}

	return &TableData{
		Headers:             columns,
		Rows:                rows,
		RowsAsSingleStrings: convertRowsToRowsAsSingleStrings(rows, columns),
	}
}
