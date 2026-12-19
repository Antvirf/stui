package view

import (
	"strings"
	"time"

	"github.com/rivo/tview"
)

func (a *App) ShowNotification(text string, after time.Duration) {
	a.headerStatusMu.Lock()
	a.headerNotifyText = text
	a.headerStatusMu.Unlock()
	a.renderHeaderStatus()

	go func() {
		time.Sleep(after)
		a.headerStatusMu.Lock()
		if a.headerNotifyText == text {
			a.headerNotifyText = ""
		}
		a.headerStatusMu.Unlock()
		a.renderHeaderStatus()
		a.App.Draw()
	}()
}

func (a *App) SetPageTitle(title string) *tview.Box {
	box := a.PagesContainer.SetTitle(title)
	a.renderPageTitleBar()
	return box
}

func (a *App) renderPageTitleBar() {
	if a.PageTitleBar == nil || a.PageTitleText == nil || a.PageTitleRule == nil {
		return
	}

	title := strings.TrimSpace(a.PagesContainer.GetTitle())
	displayTitle := "   "
	if title != "" {
		displayTitle += title + " "
	}
	a.PageTitleText.SetText(displayTitle)
	titleWidth := len([]rune(displayTitle))

	a.PageTitleBar.Clear()
	a.PageTitleBar.SetRows(1)
	if a.SearchActive {
		separator := tview.NewTextView().
			SetText("-- ").
			SetTextColor(pagesBorderColor).
			SetWrap(false)
		a.PageTitleBar.SetColumns(titleWidth, 3, -1).
			AddItem(a.PageTitleText, FRST_ROW, FRST_COL, 1, 1, 0, 0, false).
			AddItem(separator, FRST_ROW, SCND_COL, 1, 1, 0, 0, false).
			AddItem(a.SearchBox, FRST_ROW, THRD_COL, 1, 1, 0, 0, false)
		return
	}

	a.PageTitleBar.SetColumns(titleWidth, -1).
		AddItem(a.PageTitleText, FRST_ROW, FRST_COL, 1, 1, 0, 0, false).
		AddItem(a.PageTitleRule, FRST_ROW, SCND_COL, 1, 1, 0, 0, false)
}

func (a *App) UpdateHeaderLineOne(v string) {
	a.HeaderLineOne.SetText(v)
}

func (a *App) UpdateHeaderLineTwo(v string) {
	a.headerStatusMu.Lock()
	a.headerErrorText = v
	a.headerStatusMu.Unlock()
	a.renderHeaderStatus()
}

func (a *App) renderHeaderStatus() {
	a.headerStatusMu.Lock()
	errorText := a.headerErrorText
	notifyText := a.headerNotifyText
	a.headerStatusMu.Unlock()

	status := errorText
	if notifyText != "" {
		if status != "" {
			status += "   "
		}
		status += notifyText
	}
	a.HeaderLineTwo.SetText(status)
}

// Add each given primitive as a row to the top-left header area.
func (a *App) SetHeaderGridInnerContents(content ...tview.Primitive) {
	a.HeaderGridInnerContents.Clear()
	a.HeaderGridInnerContents.SetRows(1, 1, 1, 1)
	for index, entry := range content {
		a.HeaderGridInnerContents.AddItem(entry, index, FRST_COL, 1, 1, 1, 0, false)
	}
	// Keep a consistent 4-row control area, matching the compact header height.
	for i := len(content); i < 4; i++ {
		a.HeaderGridInnerContents.AddItem(tview.NewBox(), i, FRST_COL, 1, 1, 1, 0, false)
	}
}
