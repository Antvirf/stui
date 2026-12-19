package view

import (
	"testing"

	"github.com/antvirf/stui/internal/config"
	"github.com/rivo/tview"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newCommandModalTestApp(t *testing.T, selection map[string]bool) *App {
	t.Helper()

	oldPath := config.SlurmBinariesPath
	config.SlurmBinariesPath = "/nonexistent"
	t.Cleanup(func() {
		config.SlurmBinariesPath = oldPath
	})

	provider := &benchProvider{data: buildSyntheticTableData(2)}
	searchPattern := ""
	view := NewStuiView(
		"Nodes",
		provider,
		func(string) *tview.Box { return nil },
		func(string) {},
		func(string) {},
		func(string) {},
		func(int) *tview.DropDown { return nil },
		&searchPattern,
	)
	view.Selection = selection

	app := &App{
		App:              tview.NewApplication(),
		Pages:            tview.NewPages(),
		NodesProvider:    provider,
		NodesView:        view,
		CurrentTableView: view.Table,
	}
	app.Pages.AddPage(config.NODES_PAGE, view.Grid, true, true)
	view.checkVisible = func() bool {
		name, _ := app.Pages.GetFrontPage()
		return name == config.NODES_PAGE
	}

	return app
}

func TestExecuteCommand_ClearsSelectionAndRendersAfterClose(t *testing.T) {
	tests := []struct {
		name    string
		command string
	}{
		{name: "successful command", command: "true"},
		{name: "failing command", command: "exit 1"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			app := newCommandModalTestApp(t, map[string]bool{"node00000": true})
			app.NodesView.Render()
			require.Equal(t, 1, app.NodesView.lastRenderKey.selectionLen)

			// The command modal is an overlay page and becomes the front page
			// while it is open.
			app.Pages.AddPage(COMMAND_PAGE, tview.NewBox(), true, true)

			output := tview.NewTextView()
			app.executeCommand(output, tt.command, config.NODES_PAGE)

			assert.Empty(t, app.NodesView.Selection, "selection should be cleared regardless of command result")
			if tt.command == "exit 1" {
				assert.Contains(t, output.GetText(true), "Error:")
			}

			// Rendering is deferred while the modal covers the view.
			assert.Equal(t, 1, app.NodesView.lastRenderKey.selectionLen)

			app.CloseCommandModal(COMMAND_PAGE, config.NODES_PAGE, app.NodesView.Table)
			assert.Equal(t, 0, app.NodesView.lastRenderKey.selectionLen, "closing the modal should immediately render the cleared selection")
		})
	}
}
