package view

import (
	"strings"
	"time"

	"github.com/antvirf/stui/internal/config"
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

func (a *App) SetupSearchBox() {
	a.SearchBox = tview.NewInputField().
		SetLabel("Search (case-insensitive regex): ").
		SetLabelColor(searchboxLabelColor).
		SetFieldBackgroundColor(dropdownBackgroundColor).
		SetFieldWidth(0).
		SetChangedFunc(func(text string) {
			a.SearchPattern = strings.TrimSpace(text)

			// Cancel any pending updates
			if a.searchTimer != nil {
				a.searchTimer.Stop()
			}

			// Schedule new update after delay
			a.searchTimer = time.AfterFunc(config.SearchDebounceInterval, func() {
				a.App.QueueUpdateDraw(func() {
					a.RenderCurrentView()
				})
			})
		})
	a.SearchBox.SetBorder(false)
	a.SearchBox.SetText(a.SearchPattern)

	// Set up input capture for search box
	a.SearchBox.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		switch event.Key() {
		case tcell.KeyEsc:
			a.HideSearchBox()
			a.RenderCurrentView()
			return nil
		case tcell.KeyEnter:
			if a.SearchPattern == "" {
				a.HideSearchBox()
			} else {
				a.RenderCurrentView()
				a.App.SetFocus(*a.GetCurrentPage())
			}
			return nil
		}
		return event
	})
}

func (a *App) ShowSearchBox(_ *tview.Grid) {
	pageName, _ := a.Pages.GetFrontPage()
	switch pageName {
	case config.SDIAG_PAGE:
		return // No search on sdiag
	case config.NODES_PAGE:
		a.NodesView.SetSearchEnabled(true)
	case config.JOBS_PAGE:
		a.JobsView.SetSearchEnabled(true)
	case config.SACCTMGR_PAGE:
		a.SacctMgrView.SetSearchEnabled(true)
	case config.SACCT_PAGE:
		a.SacctView.SetSearchEnabled(true)
	case config.ASSOC_LIMITS_PAGE:
		a.AssocLimitsView.SetSearchEnabled(true)
	}

	a.SearchActive = true
	a.renderPageTitleBar()
}

func (a *App) HideSearchBox() {
	pageName, page := a.Pages.GetFrontPage()
	switch pageName {
	case config.NODES_PAGE:
		a.NodesView.SetSearchEnabled(false)
	case config.JOBS_PAGE:
		a.JobsView.SetSearchEnabled(false)
	case config.SACCTMGR_PAGE:
		a.SacctMgrView.SetSearchEnabled(false)
	case config.SACCT_PAGE:
		a.SacctView.SetSearchEnabled(false)
	case config.ASSOC_LIMITS_PAGE:
		a.AssocLimitsView.SetSearchEnabled(false)
	}

	// Stop any pending search updates
	if a.searchTimer != nil {
		a.searchTimer.Stop()
		a.searchTimer = nil
	}

	// Reset search state
	a.SearchBox.SetText("")
	a.SearchActive = false
	a.renderPageTitleBar()
	a.App.SetFocus(page)
}
