package view

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/antvirf/stui/internal/config"
	"github.com/antvirf/stui/internal/model"
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

// rowRenderMeta caches the per-row work needed to build cells lazily.
type rowRenderMeta struct {
	colorizedColor    tcell.Color
	shouldColorizeRow bool
	texts             []string
	matched           []bool
}

// lazyTableContent implements tview.TableContent backed by the current rendered
// rows. Cells are only created when tview asks for them (i.e. when they are
// visible or otherwise accessed), instead of materializing every cell in the
// entire table on every render.
type lazyTableContent struct {
	tview.TableContentReadOnly

	headers *[]config.ColumnConfig
	rows    [][]model.CellValue

	highlightRegex *regexp.Regexp
	selection      *map[string]bool
	sortColumn     int
	sortDirection  int

	cellClickFunction   func(string)
	headerClickFunction func(int) *tview.DropDown

	// cells is indexed by table row (0 = header, 1.. = data rows). Each row is
	// allocated on first access.
	cells   [][]*tview.TableCell
	rowMeta map[int]*rowRenderMeta
}

func (c *lazyTableContent) update(
	headers *[]config.ColumnConfig,
	rows [][]model.CellValue,
	highlightRegex *regexp.Regexp,
	selection *map[string]bool,
	sortColumn, sortDirection int,
	cellClickFunction func(string),
	headerClickFunction func(int) *tview.DropDown,
) {
	c.headers = headers
	c.rows = rows
	c.highlightRegex = highlightRegex
	c.selection = selection
	c.sortColumn = sortColumn
	c.sortDirection = sortDirection
	c.cellClickFunction = cellClickFunction
	c.headerClickFunction = headerClickFunction

	tableRows := len(rows) + 1
	if len(rows) == 0 && headers != nil {
		tableRows = 2 // Keep an empty placeholder row below the header.
	}
	c.cells = make([][]*tview.TableCell, tableRows)
	c.rowMeta = make(map[int]*rowRenderMeta)
}

func (c *lazyTableContent) GetRowCount() int {
	if c.headers == nil {
		return 0
	}
	return len(c.cells)
}

func (c *lazyTableContent) GetColumnCount() int {
	if c.headers == nil {
		return 0
	}
	return len(*c.headers)
}

func (c *lazyTableContent) Clear() {
	c.headers = nil
	c.rows = nil
	c.cells = nil
	c.rowMeta = nil
}

func (c *lazyTableContent) GetCell(row, column int) *tview.TableCell {
	if c.headers == nil || row < 0 || column < 0 || column >= len(*c.headers) {
		return nil
	}

	// Header row.
	if row == 0 {
		if c.cells[0] == nil {
			c.cells[0] = make([]*tview.TableCell, len(*c.headers))
		}
		if c.cells[0][column] != nil {
			return c.cells[0][column]
		}
		cell := c.buildHeaderCell(column)
		c.cells[0][column] = cell
		return cell
	}

	// Empty table placeholder row.
	if len(c.rows) == 0 {
		if row != 1 {
			return nil
		}
		if c.cells[row] == nil {
			c.cells[row] = make([]*tview.TableCell, len(*c.headers))
		}
		if c.cells[row][column] != nil {
			return c.cells[row][column]
		}
		cell := tview.NewTableCell(" ").
			SetAlign(tview.AlignLeft).
			SetMaxWidth(0).
			SetExpansion(1)
		c.cells[row][column] = cell
		return cell
	}

	dataIndex := row - 1
	if dataIndex >= len(c.rows) || dataIndex < 0 {
		return nil
	}
	if column >= len(c.rows[dataIndex]) {
		return nil
	}

	if c.cells[row] == nil {
		c.cells[row] = make([]*tview.TableCell, len(*c.headers))
	}
	if c.cells[row][column] != nil {
		return c.cells[row][column]
	}

	meta := c.getRowMeta(row, dataIndex)
	rowData := c.rows[dataIndex]
	colObject := &(*c.headers)[column]
	cellText := meta.texts[column]

	// Pad to the precomputed full-data column width. This keeps column widths
	// stable even though tview only sees visible rows when sizing columns.
	paddedText := fmt.Sprintf("%-*s", colObject.Width, cellText)
	cellView := tview.NewTableCell(paddedText).
		SetAlign(tview.AlignLeft).
		SetExpansion(1)

	cellView.SetClickedFunc(func() bool {
		c.cellClickFunction(cellText)
		return true
	})

	if colObject.FullWidthColumn {
		cellView.SetMaxWidth(0)
	} else {
		cellView.SetMaxWidth(colObject.Width)
	}

	_, isSelected := (*c.selection)[rowData[0].Display()]
	colorizeTableCell(cellView, isSelected, meta.matched[column], meta.shouldColorizeRow, meta.colorizedColor)

	c.cells[row][column] = cellView
	return cellView
}

func (c *lazyTableContent) buildHeaderCell(column int) *tview.TableCell {
	header := &(*c.headers)[column]
	headerName := header.DisplayName

	if column == c.sortColumn {
		if c.sortDirection > 0 {
			headerName = "↑ " + headerName
		} else {
			headerName = "↓ " + headerName
		}
	}

	cell := tview.NewTableCell(headerName).
		SetSelectable(false).
		SetAlign(tview.AlignLeft).
		SetTextColor(generalTextColor).
		SetAttributes(tcell.AttrBold).
		SetMaxWidth(len(header.DisplayName))

	col := column
	cell.SetClickedFunc(func() bool {
		c.headerClickFunction(col + 1)
		return true
	})

	if column == c.sortColumn {
		cell.SetBackgroundColor(selectionColor)
	} else {
		cell.SetBackgroundColor(generalBackgroundColor)
	}
	return cell
}

func (c *lazyTableContent) getRowMeta(tableRow, dataIndex int) *rowRenderMeta {
	if meta, ok := c.rowMeta[tableRow]; ok {
		return meta
	}

	rowData := c.rows[dataIndex]
	meta := &rowRenderMeta{
		texts:   make([]string, len(rowData)),
		matched: make([]bool, len(rowData)),
	}

	if len(rowData) > config.NodeViewColumnsStateIndex {
		meta.colorizedColor, meta.shouldColorizeRow = GetStateColorMapping(rowData[config.NodeViewColumnsStateIndex].Display())
	} else {
		meta.colorizedColor, meta.shouldColorizeRow = generalBackgroundColor, false
	}

	for i, cell := range rowData {
		meta.texts[i] = cell.Display()
	}

	if c.highlightRegex != nil {
		var sb strings.Builder
		for _, text := range meta.texts {
			sb.WriteString(text)
		}
		matches := c.highlightRegex.FindAllStringIndex(sb.String(), -1)
		currentOffset := 0
		matchIdx := 0
		for i, text := range meta.texts {
			cellEnd := currentOffset + len(text)
			for j := matchIdx; j < len(matches); j++ {
				m := matches[j]
				if m[1] <= currentOffset {
					matchIdx = j + 1
					continue
				}
				if m[0] >= cellEnd {
					break
				}
				meta.matched[i] = true
				break
			}
			currentOffset = cellEnd
		}
	}

	c.rowMeta[tableRow] = meta
	return meta
}
