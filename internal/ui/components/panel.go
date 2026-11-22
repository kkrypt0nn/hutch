package components

import (
	"fmt"
	"slices"

	"github.com/gdamore/tcell/v3"
	"github.com/gdamore/tcell/v3/color"
)

type CellStyle func(row, col int, value string) tcell.Style

type Panel struct {
	title   string
	columns []Column
	rows    [][]string

	focusedRow   int
	selectedRows map[int]struct{}

	offset     int
	x, y, w, h int

	CellStyle CellStyle
}

func NewPanel(title string, columns []Column) *Panel {
	return &Panel{
		title:        title,
		columns:      columns,
		selectedRows: make(map[int]struct{}),
	}
}

func (p *Panel) SetRows(rows [][]string) error {
	for i, row := range rows {
		if len(row) != len(p.columns) {
			return fmt.Errorf("panel %s: row %d has %d values, expected %d", p.title, i, len(row), len(p.columns))
		}
	}

	p.rows = rows
	p.focusedRow = min(p.focusedRow, max(0, len(rows)-1))
	p.offset = min(p.offset, max(0, len(rows)-1))
	p.ClearSelectedRows()

	return nil
}

func (p *Panel) SetBounds(x, y, w, h int) {
	p.x, p.y, p.w, p.h = x, y, w, h
}

func (p *Panel) SetCellStyle(cellStyle CellStyle) {
	p.CellStyle = cellStyle
}

func (p *Panel) Rows() [][]string {
	return p.rows
}

func (p *Panel) FocusedRowIndex() int {
	return p.focusedRow
}

func (p *Panel) FocusedRow() []string {
	return p.rows[p.focusedRow]
}

func (p *Panel) ToggleRowSelection() {
	if _, exists := p.selectedRows[p.focusedRow]; exists {
		delete(p.selectedRows, p.focusedRow)
		return
	}
	p.selectedRows[p.focusedRow] = struct{}{}
}

func (p *Panel) IsRowSelected(row int) bool {
	_, exists := p.selectedRows[row]
	return exists
}

func (p *Panel) GetSelectedRows() [][]string {
	rows := make([][]string, 0, len(p.selectedRows))
	for i, row := range p.rows {
		if _, exists := p.selectedRows[i]; exists {
			rows = append(rows, row)
		}
	}
	return rows
}

func (p *Panel) GetSelectedRowIndices() []int {
	indices := make([]int, 0, len(p.selectedRows))
	for i := range p.selectedRows {
		indices = append(indices, i)
	}
	slices.Sort(indices)
	return indices
}

func (p *Panel) SelectedRowCount() int {
	return len(p.selectedRows)
}

func (p *Panel) ClearSelectedRows() {
	clear(p.selectedRows)
}

func (p *Panel) Move(delta int) bool {
	old := p.focusedRow
	p.focusedRow = max(0, min(p.focusedRow+delta, len(p.rows)-1))
	return old != p.focusedRow
}

func (p *Panel) Draw(screen tcell.Screen, active bool) {
	if p.w < 2 || p.h < 2 {
		return
	}

	borderStyle := tcell.StyleDefault.Foreground(color.Gray)
	if active {
		borderStyle = tcell.StyleDefault.Foreground(color.Orange)
	}
	titleStyle := tcell.StyleDefault.Foreground(color.White).Bold(true)
	selectedStyle := tcell.StyleDefault.Foreground(color.Black).Background(color.Orange)
	textStyle := tcell.StyleDefault.Foreground(color.White)

	for x := p.x; x < p.x+p.w; x++ {
		screen.SetContent(x, p.y, '─', nil, borderStyle)
		screen.SetContent(x, p.y+p.h-1, '─', nil, borderStyle)
	}
	for y := p.y; y < p.y+p.h; y++ {
		screen.SetContent(p.x, y, '│', nil, borderStyle)
		screen.SetContent(p.x+p.w-1, y, '│', nil, borderStyle)
	}

	screen.SetContent(p.x, p.y, '┌', nil, borderStyle)
	screen.SetContent(p.x+p.w-1, p.y, '┐', nil, borderStyle)
	screen.SetContent(p.x, p.y+p.h-1, '└', nil, borderStyle)
	screen.SetContent(p.x+p.w-1, p.y+p.h-1, '┘', nil, borderStyle)

	DrawText(screen, p.x+2, p.y, fmt.Sprintf(" %s (%d) ", p.title, len(p.rows)), titleStyle)

	innerX := p.x + 1
	innerWidth := p.w - 2
	if innerWidth <= 0 {
		return
	}
	widths := p.columnWidths(innerWidth)

	if p.h >= 3 {
		x := innerX
		for i, col := range p.columns {
			width := widths[i]
			drawClipped(screen, x+1, p.y+1, col.Name, width-2, titleStyle)
			x += width
		}
	}

	visible := p.h - 3
	if visible <= 0 {
		return
	}

	if len(p.rows) == 0 {
		DrawText(screen, innerX+1, p.y+2, "No resources found", textStyle)
		return
	}

	if p.focusedRow < p.offset {
		p.offset = p.focusedRow
	}
	if p.focusedRow >= p.offset+visible {
		p.offset = p.focusedRow - visible + 1
	}
	p.offset = min(p.offset, max(0, len(p.rows)-visible))

	for visibleRow := 0; visibleRow < visible; visibleRow++ {
		rowIndex := p.offset + visibleRow
		if rowIndex >= len(p.rows) {
			break
		}

		y := p.y + 2 + visibleRow
		rowStyle := textStyle
		if active && rowIndex == p.focusedRow {
			rowStyle = selectedStyle
		} else if p.IsRowSelected(rowIndex) {
			rowStyle = tcell.StyleDefault.Foreground(color.Black).Background(color.Teal)
		}

		if active && rowIndex == p.focusedRow {
			for x := innerX; x < innerX+innerWidth; x++ {
				screen.SetContent(x, y, ' ', nil, selectedStyle)
			}
		} else if p.IsRowSelected(rowIndex) {
			for x := innerX; x < innerX+innerWidth; x++ {
				screen.SetContent(x, y, ' ', nil, rowStyle)
			}
		}

		x := innerX
		for colIndex := range p.columns {
			width := widths[colIndex]

			value := ""
			if colIndex < len(p.rows[rowIndex]) {
				value = p.rows[rowIndex][colIndex]
			}

			cellStyle := rowStyle
			if p.CellStyle != nil && !(active && rowIndex == p.focusedRow) {
				cellStyle = rowStyle.Foreground(p.CellStyle(rowIndex, colIndex, value).GetForeground())
			}
			drawClipped(screen, x+1, y, value, width-2, cellStyle)

			x += width
		}
	}
}

func (p *Panel) columnWidths(available int) []int {
	widths := make([]int, len(p.columns))
	totalWidth := 0

	for i, col := range p.columns {
		maxWidth := len([]rune(col.Name))
		for _, row := range p.rows {
			maxWidth = max(maxWidth, len([]rune(row[i])))
		}

		widths[i] = max(1, maxWidth)
		totalWidth += widths[i]
	}

	remaining := available
	for i := range widths {
		widths[i] = max(1, widths[i]*available/totalWidth)
		remaining -= widths[i]
	}

	return widths
}
