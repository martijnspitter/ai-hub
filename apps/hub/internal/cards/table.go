package cards

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"unicode/utf8"
)

// TableV1 is the data of a table@1 card (schema TableCardV1): columns and rows of short text, one cell per column.
type TableV1 struct {
	Caption string     `json:"caption,omitempty"`
	Columns []string   `json:"columns"`
	Rows    [][]string `json:"rows"`
}

// Limits of table@1, as in the schema.
const (
	tableMaxCaption = 200
	tableMaxColumns = 8
	tableMaxColumn  = 100
	tableMaxRows    = 50
	tableMaxCell    = 200
)

func checkTableV1(c *checker, data any) {
	obj, ok := c.object(data, []string{"columns", "rows"}, "caption")
	if !ok {
		return
	}
	if caption, ok := obj["caption"]; ok {
		c.at("caption", func(c *checker) { c.text(caption, 1, tableMaxCaption) })
	}
	columns := -1
	if columnsValue, ok := obj["columns"]; ok {
		c.at("columns", func(c *checker) {
			list, ok := c.array(columnsValue, 1, tableMaxColumns)
			if !ok {
				return
			}
			columns = len(list)
			for i, column := range list {
				c.at(strconv.Itoa(i), func(c *checker) { c.text(column, 1, tableMaxColumn) })
			}
		})
	}
	rowsValue, ok := obj["rows"]
	if !ok {
		return
	}
	c.at("rows", func(c *checker) {
		rows, ok := c.array(rowsValue, 1, tableMaxRows)
		if !ok {
			return
		}
		for i, row := range rows {
			c.at(strconv.Itoa(i), func(c *checker) {
				cells, ok := c.array(row, 1, tableMaxColumns)
				if !ok {
					return
				}
				if columns >= 0 && len(cells) != columns {
					c.fail("wrong_cell_count", fmt.Sprintf("must have one cell per column (%d)", columns))
					return
				}
				for j, cell := range cells {
					c.at(strconv.Itoa(j), func(c *checker) { c.text(cell, 0, tableMaxCell) })
				}
			})
		}
	})
}

// tableV1Text renders the caption, then the columns and rows aligned (indented under a caption), with a rule under
// the header:
//
//	Slowest tests
//	  Test         Time  Runs
//	  -----------  ----  ----
//	  TestRebuild  4.2s  3
func tableV1Text(data []byte) (string, error) {
	var t TableV1
	if err := json.Unmarshal(data, &t); err != nil {
		return "", err
	}
	widths := make([]int, len(t.Columns))
	for i, column := range t.Columns {
		widths[i] = utf8.RuneCountInString(column)
	}
	for _, row := range t.Rows {
		for i, cell := range row {
			if i < len(widths) {
				widths[i] = max(widths[i], utf8.RuneCountInString(cell))
			}
		}
	}
	indent := ""
	if t.Caption != "" {
		indent = "  "
	}
	line := func(cells []string) string {
		var parts []string
		for i, width := range widths {
			cell := ""
			if i < len(cells) {
				cell = cells[i]
			}
			parts = append(parts, cell+strings.Repeat(" ", width-utf8.RuneCountInString(cell)))
		}
		return strings.TrimRight(indent+strings.Join(parts, "  "), " ")
	}
	var lines []string
	if t.Caption != "" {
		lines = append(lines, t.Caption)
	}
	rule := make([]string, len(widths))
	for i, width := range widths {
		rule[i] = strings.Repeat("-", width)
	}
	lines = append(lines, line(t.Columns), line(rule))
	for _, row := range t.Rows {
		lines = append(lines, line(row))
	}
	return strings.Join(lines, "\n"), nil
}
