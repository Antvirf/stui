package view

import (
	"testing"

	"github.com/antvirf/stui/internal/config"
	"github.com/antvirf/stui/internal/model"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLazyTableContent(t *testing.T) {
	headers := []config.ColumnConfig{
		{RawName: "NodeName", DisplayName: "NodeName", Width: 12},
		{RawName: "State", DisplayName: "State", Width: 10},
	}
	rows := [][]model.CellValue{
		{model.NewStringValue("node1"), model.NewStringValue("IDLE")},
		{model.NewStringValue("node2"), model.NewStringValue("DOWN")},
	}
	selection := map[string]bool{}
	content := &lazyTableContent{}
	content.update(&headers, rows, nil, &selection, -1, SORT_NONE, nil, nil)

	assert.Equal(t, 3, content.GetRowCount())
	assert.Equal(t, 2, content.GetColumnCount())

	header := content.GetCell(0, 0)
	require.NotNil(t, header)
	assert.Equal(t, "NodeName", header.Text)

	cell := content.GetCell(1, 0)
	require.NotNil(t, cell)
	assert.Equal(t, "node1       ", cell.Text)
	assert.Equal(t, 12, cell.MaxWidth)

	// Rows are only materialized when requested.
	assert.Nil(t, content.cells[2])
	_ = content.GetCell(2, 0)
	assert.NotNil(t, content.cells[2])
}
