package view

import (
	"github.com/antvirf/stui/internal/config"
	"github.com/antvirf/stui/internal/model"
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

func (a *App) SetupAssocLimitsEntitySelector(storedSelectorValue string) {
	a.AssocLimitsEntitySelector = tview.NewDropDown().
		SetLabel(PadSelectorTitle("(e) Entity:")).
		SetLabelStyle(tcell.StyleDefault.Foreground(dropdownForegroundColor)).
		SetListStyles(
			tcell.StyleDefault,
			tcell.StyleDefault.Background(selectionColor),
		).
		SetFieldWidth(20).
		SetFieldBackgroundColor(dropdownBackgroundColor).
		SetTextOptions("  ", "  ", "", "", "")

	a.AssocLimitsEntitySelector.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		switch event.Key() {
		case tcell.KeyEsc:
			_, frontPage := a.Pages.GetFrontPage()
			a.App.SetFocus(frontPage)
			return nil
		}
		return event
	})

	for index, entity := range model.ASSOC_LIMITS_ENTITIES {
		a.AssocLimitsEntitySelector.AddOption(
			entity,
			a.applyAssocLimitsEntitySelector(entity),
		)

		if index == 0 {
			a.AssocLimitsEntitySelector.SetCurrentOption(0)
		}
		if entity == storedSelectorValue {
			a.AssocLimitsEntitySelector.SetCurrentOption(index)
		}
	}
}

func (a *App) applyAssocLimitsEntitySelector(entity string) func() {
	return func() {
		config.AssocLimitsCurrentEntity = entity
		a.AssocLimitsProvider.SetEntity(entity)
		if a.AssocLimitsView != nil {
			a.AssocLimitsView.Selection = map[string]bool{}
			a.AssocLimitsView.SetFilter(entity)
			a.AssocLimitsView.SetTitleHeader(entity + " [scontrol show assoc_mgr]")
		}
		if a.FirstRenderComplete {
			a.setupSortSelectorOptions(a.AssocLimitsProvider, a.AssocLimitsView.sortColumn)
			a.AssocLimitsView.Render()
			_, frontPage := a.Pages.GetFrontPage()
			a.App.SetFocus(frontPage)
		}
	}
}
