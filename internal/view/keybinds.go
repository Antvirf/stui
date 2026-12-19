package view

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/antvirf/stui/internal/config"
	"github.com/antvirf/stui/internal/logger"
	"github.com/antvirf/stui/internal/model"
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

func (a *App) SetupKeybinds() {
	// Global keybinds (work anywhere except when typing in search)
	a.App.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {

		switch event.Key() {
		case tcell.KeyCtrlC:
			a.App.Stop()
			duration := time.Since(a.startTime)
			rpm := float64(model.FetchCounter.Count) / duration.Seconds() * 60
			rpm = min(rpm, float64(model.FetchCounter.Count))
			logger.Printf(
				"END: Session stats: duration=%s, total_scheduler_calls=%d, requests_per_minute=%.1f",
				duration.Round(time.Second),
				model.FetchCounter.Count,
				rpm,
			)
			logger.Printf("Thank you for using stui!")
			return event
		}

		if event.Key() == tcell.KeyCtrlS {
			a.ShowExportPrompt()
			return nil
		}

		// Don't allow pane switching when prompts are open or selectors are in focus
		if a.CommandModalOpen ||
			a.SearchBox.HasFocus() ||
			a.PartitionSelector.HasFocus() ||
			a.SacctMgrEntitySelector.HasFocus() ||
			a.AssocLimitsEntitySelector.HasFocus() {
			return event
		}

		switch event.Rune() {
		case '?':
			a.ShowModalPopupString(
				"Shortcuts",
				fmt.Sprintf(
					"%s\n%s",
					config.KEYBOARD_SHORTCUTS,
					GetKeyboardShortcutHelperForPage(a.GetCurrentPageName()),
				),
			)
		case '1':
			a.ActivatePage(config.NODES_PAGE)
			return nil
		case '2':
			a.ActivatePage(config.JOBS_PAGE)
			return nil
		case '3':
			a.ActivatePage(config.SACCT_PAGE)
			return nil
		case '4':
			a.ActivatePage(config.SACCTMGR_PAGE)
			return nil
		case '5':
			a.ActivatePage(config.SDIAG_PAGE)
			return nil
		case '6':
			a.ActivatePage(config.ASSOC_LIMITS_PAGE)
			return nil
		}
		return event
	})

	if config.SacctEnabled {
		a.SacctView.Table.SetInputCapture(
			tableViewInputCapture(
				a,
				a.SacctView.Table,
				&a.SacctView.Selection,
				"", // Used for command modal, ignored if blank
				a.ShowSacctJobDetails,
			),
		)
		a.SacctMgrView.Table.SetInputCapture(
			tableViewInputCapture(
				a,
				a.SacctMgrView.Table,
				&a.SacctMgrView.Selection,
				"",              // Used for command modal, ignored if blank
				func(string) {}, // Null func for detail view
			),
		)
	}

	// Table view keybinds
	a.NodesView.Table.SetInputCapture(
		tableViewInputCapture(
			a,
			a.NodesView.Table,
			&a.NodesView.Selection,
			"scontrol update NodeName=", // Used for command modal
			a.ShowNodeDetails,
		),
	)
	a.JobsView.Table.SetInputCapture(
		tableViewInputCapture(
			a,
			a.JobsView.Table,
			&a.JobsView.Selection,
			"scontrol update JobId=", // Used for command modal
			a.ShowJobDetails,
		),
	)
	a.AssocLimitsView.Table.SetInputCapture(
		tableViewInputCapture(
			a,
			a.AssocLimitsView.Table,
			&a.AssocLimitsView.Selection,
			"", // Used for command modal, ignored if blank
			a.ShowAssocLimitsDetails,
		),
	)
}

// Handles all inputs for table views (nodes and jobs)
func tableViewInputCapture(
	a *App,
	view *tview.Table,
	selection *map[string]bool,
	commandModalFilter string,
	detailsFunction func(string),
) func(*tcell.EventKey) *tcell.EventKey {
	return func(event *tcell.EventKey) *tcell.EventKey {
		// Only fetch data when a key handler actually needs it: provider.Data()
		// returns a full deep copy, so doing this for every key event is expensive.
		var data *model.TableData
		getData := func() *model.TableData {
			if data != nil {
				return data
			}
			switch view {
			case a.NodesView.Table:
				data = a.NodesProvider.Data()
			case a.JobsView.Table:
				data = a.JobsProvider.Data()
			case a.SacctMgrView.Table:
				data = a.SacctMgrProvider.Data()
			case a.SacctView.Table:
				data = a.SacctProvider.Data()
			case a.AssocLimitsView.Table:
				data = a.AssocLimitsProvider.Data()
			}
			return data
		}

		var grid *tview.Grid
		switch view {
		case a.NodesView.Table:
			grid = a.NodesView.Grid
		case a.JobsView.Table:
			grid = a.JobsView.Grid
		case a.SacctMgrView.Table:
			grid = a.SacctMgrView.Grid
		case a.SacctView.Table:
			grid = a.SacctView.Grid
		case a.AssocLimitsView.Table:
			grid = a.AssocLimitsView.Grid
		}
		switch event.Rune() {
		case 'P':
			if view == a.NodesView.Table {
				if len(*selection) > 0 {
					a.ShowNodePowerMenu(*selection)
				} else {
					row, _ := view.GetSelection()
					if row > 0 {
						entryName := strings.TrimSpace(view.GetCell(row, 0).Text)
						if entryName != "" {
							a.ShowNodePowerMenu(map[string]bool{entryName: true})
						}
					}
				}
				return nil
			}
		case '/':
			a.ShowSearchBox(grid)
			a.RenderCurrentView()
			a.App.SetFocus(a.SearchBox) // Only focus search when / is pressed
			return nil
		case ' ':
			row, _ := view.GetSelection()
			selectRow(a, view, row, selection, getData().Length(), false)
			// Hacky way to update selection counter immediately
			a.PagesContainer.SetTitle(
				hackyUpdateTitleWithSelectionCount(a.PagesContainer.GetTitle(), selection),
			)
			return nil
		case 'p':
			if a.GetCurrentPageName() == config.JOBS_PAGE || a.GetCurrentPageName() == config.NODES_PAGE || a.GetCurrentPageName() == config.SACCT_PAGE {
				a.App.SetFocus(a.PartitionSelector)
			}
		case 'e':
			switch a.GetCurrentPageName() {
			case config.SACCTMGR_PAGE:
				a.App.SetFocus(a.SacctMgrEntitySelector)
			case config.ASSOC_LIMITS_PAGE:
				a.App.SetFocus(a.AssocLimitsEntitySelector)
			}
		case 's':
			switch a.GetCurrentPageName() {
			case config.NODES_PAGE:
				a.App.SetFocus(a.NodeStateSelector)
			case config.JOBS_PAGE:
				a.App.SetFocus(a.JobStateSelector)
			case config.SACCT_PAGE:
				a.App.SetFocus(a.JobStateSelector)
			}
		case 'o':
			if a.GetCurrentPageName() == config.NODES_PAGE ||
				a.GetCurrentPageName() == config.JOBS_PAGE ||
				a.GetCurrentPageName() == config.SACCT_PAGE ||
				a.GetCurrentPageName() == config.SACCTMGR_PAGE ||
				a.GetCurrentPageName() == config.ASSOC_LIMITS_PAGE {
				a.App.SetFocus(a.SortSelector)
			}
			return nil
		case 'c':
			// This section is only active if there is a commandModalFilter specified.
			if commandModalFilter != "" {
				// If user has a selection, use the selection
				if len(*selection) > 0 {
					a.ShowStandardCommandModal(commandModalFilter, *selection, a.GetCurrentPageName())
				} else {
					// Otherwise, try to use the current node under the cursor, if any
					row, _ := view.GetSelection()
					if row > 0 {
						entryName := strings.TrimSpace(view.GetCell(row, 0).Text)
						if entryName != "" {
							a.ShowStandardCommandModal(commandModalFilter, map[string]bool{
								entryName: true,
							},
								a.GetCurrentPageName(),
							)
						}
					}
				}
			}
			return nil
		case 'y':
			if len(*selection) > 0 {
				data = getData()
			}
			if len(*selection) > 0 && data != nil {
				var sb strings.Builder
				for entryName := range *selection {
					// Find the node in our table data
					for _, row := range data.Rows {
						if row[0].Display() == entryName {
							if config.CopyFirstColumnOnly {
								sb.WriteString(row[0].Display())
							} else {
								// Convert row to strings
								rowStrings := make([]string, len(row))
								for i, cell := range row {
									rowStrings[i] = cell.Display()
								}
								sb.WriteString(strings.Join(rowStrings, " "))
							}
							sb.WriteString(config.CopiedLinesSeparator)
							break
						}
					}
				}
				a.copyToClipBoard(sb.String(), "[green]Copied row details clipboard[white]")
				return nil
			}
		}

		switch event.Key() {
		case tcell.KeyCtrlA:
			rows := view.GetRowCount()
			dataLength := getData().Length()
			for rowIndex := 1; rowIndex < rows; rowIndex++ {
				selectRow(a, view, rowIndex, selection, dataLength, true)
			}
			a.ShowNotification("[green]Ctrl+A: Select all visible rows[white]", 2*time.Second)

			// Hacky way to update selection counter immediately
			a.PagesContainer.SetTitle(
				hackyUpdateTitleWithSelectionCount(a.PagesContainer.GetTitle(), selection),
			)

			return nil

		case tcell.KeyCtrlN:
			rows := view.GetRowCount()
			dataLength := getData().Length()
			for rowIndex := 1; rowIndex < rows; rowIndex++ {
				selectRow(a, view, rowIndex, selection, dataLength, false)
			}
			// Hacky way to update selection counter immediately
			a.PagesContainer.SetTitle(
				hackyUpdateTitleWithSelectionCount(a.PagesContainer.GetTitle(), selection),
			)
			a.ShowNotification("[green]Ctrl+N: Invert selection[white]", 2*time.Second)

		case tcell.KeyCtrlG:
			if len(*selection) == 0 { // Skip if there is no selected rows
				return nil
			}

			if a.GetCurrentPageName() == config.NODES_PAGE {
				nodesFilterForSwapping := []string{}
				for entryName := range *selection {
					nodesFilterForSwapping = append(nodesFilterForSwapping, entryName)
				}
				slices.Sort(nodesFilterForSwapping)
				a.SearchPattern = strings.Join(nodesFilterForSwapping, "|")
				a.ShowSearchBox(a.NodesView.Grid)
				a.SearchBox.SetText(a.SearchPattern)
				a.ClearSelectionFromCurrentView()
				a.ShowNotification("[green]Ctrl+G: Selection converted to node list filter[white]", 2*time.Second)
			} else if a.GetCurrentPageName() == config.JOBS_PAGE || a.GetCurrentPageName() == config.SACCT_PAGE {
				// Jobs page - get NodeList entry if it exists
				data = getData()
				nodesFilterForSwapping := []string{}
				for entryName := range *selection {
					dataRow, _ := data.GetRowAsMapById(entryName)
					// This approach only works if (a) NodeList column is available; (b) each value is a single node name
					nodeListEntry := strings.TrimSpace(dataRow["NodeList"])
					if nodeListEntry != "" {
						nodesFilterForSwapping = append(nodesFilterForSwapping, nodeListEntry)
					}
				}

				// Gets rid of duplicate entries
				slices.Sort(nodesFilterForSwapping)
				nodesFilterForSwapping = slices.Compact(nodesFilterForSwapping)
				if len(nodesFilterForSwapping) == 0 {
					a.ShowNotification("[red]Ctrl+G: Failed, selection has no NodeList field data[white]", 2*time.Second)
					return nil
				} else {
					a.SearchPattern = strings.Join(nodesFilterForSwapping, "|")
				}
				a.ShowSearchBox(a.GetCurrentStuiView().Grid)
				a.SearchBox.SetText(a.SearchPattern)
				a.ClearSelectionFromCurrentView()
				a.ShowNotification("[green]Ctrl+G: Selection converted to node list filter[white]", 2*time.Second)
			}
			return nil

		case tcell.KeyEnter:
			row, _ := view.GetSelection()
			if row > 0 { // Skip header row
				entryName := strings.TrimSpace(view.GetCell(row, 0).Text)
				if entryName != "" {
					detailsFunction(entryName)
				}
				return nil
			}
		case tcell.KeyCtrlR:
			// Manual refresh of currently visible view
			a.optionalRefreshAndRenderCurrentView(true)
			a.ShowNotification("[green]Ctrl+R: Manual data refresh[white]", 2*time.Second)
		case tcell.KeyCtrlE:
			row, _ := view.GetSelection()
			if row == 0 { // Skip if user is on header row / there is no data
				return nil
			}
			if a.GetCurrentPageName() == config.JOBS_PAGE {
				REQUEUE_COMMAND := "scontrol requeue "
				// If user has a selection, use the selection
				if len(*selection) > 0 {
					a.ShowStandardCommandModal(REQUEUE_COMMAND, *selection, a.GetCurrentPageName())
				} else {
					// Otherwise, try to use the current row under the cursor, if any
					if row > 0 {
						entryName := strings.TrimSpace(view.GetCell(row, 0).Text)
						if entryName != "" {
							a.ShowStandardCommandModal(REQUEUE_COMMAND, map[string]bool{
								entryName: true,
							},
								a.GetCurrentPageName(),
							)
						}
					}
				}
			}
			return nil

		case tcell.KeyCtrlD:
			row, _ := view.GetSelection()
			if row == 0 { // Skip if user is on header row / there is no data
				return nil
			}
			if a.GetCurrentPageName() == config.JOBS_PAGE {
				SCANCEL_COMMAND := "scancel "
				// If user has a selection, use the selection
				if len(*selection) > 0 {
					a.ShowStandardCommandModal(SCANCEL_COMMAND, *selection, a.GetCurrentPageName())
				} else {
					// Otherwise, try to use the current row under the cursor, if any
					if row > 0 {
						entryName := strings.TrimSpace(view.GetCell(row, 0).Text)
						if entryName != "" {
							a.ShowStandardCommandModal(SCANCEL_COMMAND, map[string]bool{
								entryName: true,
							},
								a.GetCurrentPageName(),
							)
						}
					}
				}
			}
			return nil
		case tcell.KeyEsc:
			if a.SearchActive {
				a.HideSearchBox()
				a.RenderCurrentView()
				return nil
			}
		default:
			// In case nothing else matched, perhaps its defined in a plugin.
			// Get the current row and pass it in.
			row, _ := view.GetSelection()
			if row > 0 {
				rowId := strings.TrimSpace(view.GetCell(row, 0).Text)
				if rowId != "" {
					a.ExecutePluginForShortcut(event.Key(), a.GetCurrentPageName(), rowId)
				}
			}
		}
		return event
	}
}

// This is a mega ugly way to do it. Some longer term refactoring needed here
// to async share messages between components.
func hackyUpdateTitleWithSelectionCount(title string, selection *map[string]bool) string {
	selectionCount := getSelectionCount(selection)

	// If it already contains '| %d selected', remove it
	re := regexp.MustCompile(`\|\s.*`)
	title = re.ReplaceAllString(title, "")

	if selectionCount == 0 {
		return title
	}
	return fmt.Sprintf("%s| %s selected", title, FormatNumberWithCommas(selectionCount))
}

func getSelectionCount(selection *map[string]bool) int {
	return len(*selection)
}

func selectRow(a *App, view *tview.Table, rowIndex int, selection *map[string]bool, dataLength int, additionalSelectOnly bool) {
	// Certain tables in Sacctmgr have no clear ID, and the current selection implementation relies
	// on the first column of a row to be an identifier column.
	if view == a.SacctMgrView.Table &&
		slices.Contains(
			model.SACCTMGR_ENTITY_TABLES_WITH_NO_CLEAR_ID,
			config.SacctMgrCurrentEntity,
		) {
		return
	}

	if rowIndex <= 0 { // Skip header and -ve rows
		return
	}

	if dataLength <= 0 {
		return
	}

	// Cells can be padded for width/alignment reasons, hence we have to trim.
	entryName := strings.TrimSpace(view.GetCell(rowIndex, 0).Text)
	if entryName == "" {
		return
	}
	_, isSelected := (*selection)[entryName]

	if isSelected && !additionalSelectOnly {
		delete(*selection, entryName) // Clear selection

		// Check whether we should give this row a special color based on its state field
		stateText := ""
		if view.GetColumnCount() > config.NodeViewColumnsStateIndex {
			if stateCell := view.GetCell(rowIndex, config.NodeViewColumnsStateIndex); stateCell != nil {
				stateText = stateCell.Text
			}
		}
		colorizedColor, shouldColorizeRow := GetStateColorMapping(stateText)

		for col := 0; col < view.GetColumnCount(); col++ {
			cell := view.GetCell(rowIndex, col)
			isSearchMatched := false
			if cell.GetReference() != nil {
				isSearchMatched = cell.GetReference().(bool)
			}

			colorizeTableCell(cell, false, isSearchMatched, shouldColorizeRow, colorizedColor)
		}
	} else {
		(*selection)[entryName] = false // This boolean is NEVER used. Only presence in this map matters.

		// Check whether we should give this row a special color based on its state field
		stateText := ""
		if view.GetColumnCount() > config.NodeViewColumnsStateIndex {
			if stateCell := view.GetCell(rowIndex, config.NodeViewColumnsStateIndex); stateCell != nil {
				stateText = stateCell.Text
			}
		}
		colorizedColor, shouldColorizeRow := GetStateColorMapping(stateText)

		for col := 0; col < view.GetColumnCount(); col++ {
			cell := view.GetCell(rowIndex, col)
			isSearchMatched := false
			if cell.GetReference() != nil {
				isSearchMatched = cell.GetReference().(bool)
			}

			colorizeTableCell(cell, true, isSearchMatched, shouldColorizeRow, colorizedColor)
		}
	}
}
