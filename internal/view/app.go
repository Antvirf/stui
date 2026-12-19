package view

import (
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/antvirf/stui/internal/config"
	"github.com/antvirf/stui/internal/logger"
	"github.com/antvirf/stui/internal/model"
	"github.com/antvirf/stui/internal/state"
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

const (
	COMMAND_PAGE = "command_modal"
)

type App struct {
	App                 *tview.Application
	Pages               *tview.Pages
	PagesContainer      *tview.Flex // Borderless container for pages
	PageTitleBar        *tview.Grid // Thin title line above the page content
	PageTitleText       *tview.TextView
	PageTitleRule       *tview.TextView
	startTime           time.Time    // Start time of the application
	CurrentTableView    *tview.Table // Points to current table view
	FirstRenderComplete bool
	StateStore          *state.StuiState // State of filter(s) for caching

	// Base app components
	HeaderGrid              *tview.Grid
	HeaderGridInnerContents *tview.Grid
	MainFlex                *tview.Flex
	FooterGrid              *tview.Grid

	// Header status area
	HeaderLineOne    *tview.TextView
	HeaderLineTwo    *tview.TextView
	headerStatusMu   sync.Mutex
	headerErrorText  string
	headerNotifyText string

	// Current tab indicators
	TabNodesBox         *tview.TextView
	TabJobsBox          *tview.TextView
	TabSchedulerBox     *tview.TextView
	TabAccountingMgrBox *tview.TextView
	TabAccountingBox    *tview.TextView
	TabAssocLimitsBox   *tview.TextView

	// Dropdown selectors
	PartitionSelector         *tview.DropDown
	SacctMgrEntitySelector    *tview.DropDown
	AssocLimitsEntitySelector *tview.DropDown
	NodeStateSelector         *tview.DropDown
	JobStateSelector          *tview.DropDown
	SortSelector              *tview.DropDown

	// Search state
	SearchBox     *tview.InputField
	SearchActive  bool
	SearchPattern string
	searchTimer   *time.Timer // Timer for debouncing search updates

	// Command modal state
	CommandModalOpen bool

	// settingUpSortOptions is set true while setupSortSelectorOptions is populating
	// the sort dropdown. This prevents applySortSelector's SetCurrentOption callback
	// from flipping sortDirection or triggering a render during programmatic setup.
	settingUpSortOptions bool

	// Data  and providers
	PartitionsData      *model.TableData
	PartitionsProvider  model.DataProvider[*model.TableData]
	NodesProvider       model.DataProvider[*model.TableData]
	JobsProvider        model.DataProvider[*model.TableData]
	SacctMgrProvider    model.DataProvider[*model.TableData]
	SacctProvider       model.DataProvider[*model.TableData]
	AssocLimitsProvider *model.AssocLimitsProvider
	SdiagProvider       model.DataProvider[*model.TextData]

	// New style views
	NodesView       *StuiView
	JobsView        *StuiView
	SacctMgrView    *StuiView
	SacctView       *StuiView
	AssocLimitsView *StuiView
	SchedView       *tview.TextView // Special case, text only
}

// Initializes a `stui` instance tview Application using the config module
func InitializeApplication(stateStore *state.StuiState) *App {
	application := App{
		startTime:               time.Now(),
		App:                     tview.NewApplication(),
		Pages:                   tview.NewPages(),
		HeaderGridInnerContents: tview.NewGrid(),
		FirstRenderComplete:     false,
		StateStore:              stateStore,
	}

	// Load previous/saved of saerch pattern state from state store
	application.SearchPattern = application.StateStore.State.SearchFilter

	// Init data providers at start - in parallel, as they all do their first fetch on initialization.
	// Bools set whether to load data at startup. We load data if quickstart is false, OR
	// if the startup pane is that particular pane's provider.

	start := time.Now()
	var wg sync.WaitGroup
	wg.Add(7)
	go func() {
		defer wg.Done()
		application.PartitionsProvider = model.NewPartitionsProvider()
	}()
	go func() {
		defer wg.Done()
		application.NodesProvider = model.NewNodesProvider(!config.Quickstart || config.StartPane == config.NODES_PAGE)
	}()
	go func() {
		defer wg.Done()
		application.JobsProvider = model.NewJobsProvider(!config.Quickstart || config.StartPane == config.JOBS_PAGE)
	}()
	go func() {
		defer wg.Done()
		application.SacctProvider = model.NewSacctProvider(!config.Quickstart || config.StartPane == config.SACCT_PAGE)
	}()
	go func() {
		defer wg.Done()
		application.SacctMgrProvider = model.NewSacctMgrProvider(!config.Quickstart || config.StartPane == config.SACCTMGR_PAGE)
	}()
	go func() {
		defer wg.Done()
		application.AssocLimitsProvider = model.NewAssocLimitsProvider(!config.Quickstart || config.StartPane == config.ASSOC_LIMITS_PAGE)
	}()
	go func() {
		defer wg.Done()
		application.SdiagProvider = model.NewSdiagProvider(!config.Quickstart || config.StartPane == config.SDIAG_PAGE)
	}()
	wg.Wait()
	logger.Printf("START: Initial data load from scheduler took %d ms", time.Since(start).Milliseconds())
	return &application
}

func (a *App) SetupViews() {
	a.SetupSearchBox()
	a.SetupSortSelector()
	a.SetupPartitionSelector()
	a.SetupNodeStateSelector(a.StateStore.State.NodesPane.StateFilter)
	a.SetupJobStateSelector(a.StateStore.State.JobsPane.StateFilter)
	a.SetupSacctMgrEntitySelector(a.StateStore.State.SacctmgrPane.EntityFilter)
	a.SetupAssocLimitsEntitySelector(a.StateStore.State.AssocLimitsPane.EntityFilter)

	{ // Header lines
		a.HeaderLineOne = tview.NewTextView().
			SetDynamicColors(true).
			SetTextAlign(tview.AlignLeft).
			SetWrap(false)

		// Combined errors + notifications status line
		a.HeaderLineTwo = tview.NewTextView().
			SetDynamicColors(true).
			SetTextAlign(tview.AlignLeft).
			SetWrap(false)
	}

	{ // Current tab boxes - rendered as one compact horizontal strip
		a.TabNodesBox = tview.NewTextView()
		a.TabJobsBox = tview.NewTextView()
		a.TabAccountingBox = tview.NewTextView()
		a.TabAccountingMgrBox = tview.NewTextView()
		a.TabSchedulerBox = tview.NewTextView()
		a.TabAssocLimitsBox = tview.NewTextView()
	}

	tabBar := tview.NewFlex().SetDirection(tview.FlexColumn)
	tabCount := 0
	addTab := func(tab *tview.TextView, label string) {
		if tabCount > 0 {
			separator := tview.NewTextView().
				SetText("│").
				SetTextColor(pagesBorderColor)
			tabBar.AddItem(separator, 1, 0, false)
		}
		tab.SetText(label).
			SetTextAlign(tview.AlignCenter)
		// Equal-width segments fill the full right-hand width.
		tabBar.AddItem(tab, 0, 1, false)
		tabCount++
	}

	// Keep panes in a fixed order; active state is indicated only by background color.
	addTab(a.TabNodesBox, "1 Nodes")
	addTab(a.TabJobsBox, "2 Jobs")
	if config.SacctEnabled {
		addTab(a.TabAccountingBox, "3 Sacct")
		addTab(a.TabAccountingMgrBox, "4 Sacctmgr")
	} else {
		a.TabAccountingBox.SetText("")
		a.TabAccountingMgrBox.SetText("")
	}
	addTab(a.TabSchedulerBox, "5 Sdiag")
	addTab(a.TabAssocLimitsBox, "6 Assoc limits")

	verticalDivider := tview.NewTextView().
		SetText("│\n│\n│\n│").
		SetTextColor(pagesBorderColor)

	horizontalRule := tview.NewTextView().
		SetText(strings.Repeat("─", 500)).
		SetTextColor(pagesBorderColor)

	tabRule := tview.NewTextView().
		SetText(strings.Repeat("─", 500)).
		SetTextColor(pagesBorderColor).
		SetWrap(false)

	a.HeaderGrid = tview.NewGrid().
		SetRows(4, 1).
		SetColumns(38, 1, -1).
		AddItem(a.HeaderGridInnerContents, FRST_ROW, FRST_COL, 1, 1, 0, 0, false).
		AddItem(verticalDivider, FRST_ROW, SCND_COL, 1, 1, 0, 0, false).
		AddItem(
			tview.NewGrid().
				SetRows(1, 1, 1, 1).
				AddItem(tabBar, FRST_ROW, FRST_COL, 1, 1, 0, 0, false).
				AddItem(tabRule, SCND_ROW, FRST_COL, 1, 1, 0, 0, false).
				AddItem(a.HeaderLineOne, THRD_ROW, FRST_COL, 1, 1, 0, 0, false).
				AddItem(a.HeaderLineTwo, FRTH_ROW, FRST_COL, 1, 1, 0, 0, false),
			FRST_ROW, THRD_COL, 1, 1, 0, 0, false).
		AddItem(horizontalRule, SCND_ROW, FRST_COL, 1, 3, 0, 0, false)

	// Thin title line above the table, with the search box placed on the same row.
	line := strings.Repeat("─", 500)
	a.PageTitleText = tview.NewTextView().
		SetDynamicColors(false).
		SetTextAlign(tview.AlignLeft).
		SetTextColor(generalTextColor).
		SetWrap(false)
	a.PageTitleRule = tview.NewTextView().
		SetText(line).
		SetTextColor(pagesBorderColor).
		SetWrap(false)
	a.PageTitleBar = tview.NewGrid().SetRows(1)

	a.PagesContainer = tview.NewFlex().SetDirection(tview.FlexRow)
	a.PagesContainer.AddItem(a.Pages, 0, 1, true)

	// Main grid layout, implemented with Flex
	a.MainFlex = tview.NewFlex().SetDirection(tview.FlexRow).
		AddItem(a.HeaderGrid, 5, 0, false).
		AddItem(a.PageTitleBar, 1, 0, false).
		AddItem(a.PagesContainer, 0, 1, true)

	a.MainFlex.SetBorder(true).
		SetBorderAttributes(tcell.AttrDim)
	a.UpdateAppTitle()
	a.MainFlex.SetTitleAlign(tview.AlignCenter)

	{ // Nodes View
		a.NodesView = NewStuiView(
			"Nodes [scontrol]",
			a.NodesProvider,
			a.SetPageTitle,
			a.UpdateHeaderLineTwo,           // errors
			a.UpdateHeaderLineOne,           // data updates notify
			a.copyCellToClipBoard,           // func to run when a data cell is clicked
			a.SortSelector.SetCurrentOption, // func to run when a header row is clicked
			&a.SearchPattern,                // pointer to search string
		)
		a.Pages.AddPage(config.NODES_PAGE, a.NodesView.Grid, true, true)
		a.NodesView.checkVisible = func() bool {
			name, _ := a.Pages.GetFrontPage()
			return name == config.NODES_PAGE
		}
		a.NodesView.stateChoiceFunc = func() string { return config.NodeStateCurrentChoice }
	}

	{ // Jobs View
		a.JobsView = NewStuiView(
			"Jobs queue [scontrol]",
			a.JobsProvider,
			a.SetPageTitle,
			a.UpdateHeaderLineTwo,           // errors
			a.UpdateHeaderLineOne,           // data updates notify
			a.copyCellToClipBoard,           // func to run when a data cell is clicked
			a.SortSelector.SetCurrentOption, // func to run when a header row is clicked
			&a.SearchPattern,                // pointer to search string
		)
		a.Pages.AddPage(config.JOBS_PAGE, a.JobsView.Grid, true, false)
		a.JobsView.checkVisible = func() bool {
			name, _ := a.Pages.GetFrontPage()
			return name == config.JOBS_PAGE
		}
		a.JobsView.stateChoiceFunc = func() string { return config.JobStateCurrentChoice }
	}

	{
		// Accounting views - we create these views whether not they will be used.
		// This way we do not need to gate our code everywhere to check for
		// whether it's enabled, just to avoid segfaults.
		a.SacctMgrView = NewStuiView(
			config.SacctMgrCurrentEntity+" [sacctmgr]",
			a.SacctMgrProvider,
			a.SetPageTitle,
			a.UpdateHeaderLineTwo, // errors
			a.UpdateHeaderLineOne, // data updates notify
			//a.copyToClipBoard,               // func to run when a data cell is clicked
			a.ShowModalPopupMinimal,
			a.SortSelector.SetCurrentOption, // func to run when a header row is clicked
			&a.SearchPattern,                // pointer to search string
		)
		a.Pages.AddPage(config.SACCTMGR_PAGE, a.SacctMgrView.Grid, true, false)
		a.SacctMgrView.checkVisible = func() bool {
			name, _ := a.Pages.GetFrontPage()
			return name == config.SACCTMGR_PAGE
		}

		a.SacctView = NewStuiView(
			"Jobs accounting [sacct]",
			a.SacctProvider,
			a.SetPageTitle,
			a.UpdateHeaderLineTwo,           // errors
			a.UpdateHeaderLineOne,           // data updates notify
			a.copyCellToClipBoard,           // func to run when a data cell is clicked
			a.SortSelector.SetCurrentOption, // func to run when a header row is clicked
			&a.SearchPattern,                // pointer to search string
		)

		a.Pages.AddPage(config.SACCT_PAGE, a.SacctView.Grid, true, false)
		a.SacctView.checkVisible = func() bool {
			name, _ := a.Pages.GetFrontPage()
			return name == config.SACCT_PAGE
		}
		a.SacctView.stateChoiceFunc = func() string { return config.JobStateCurrentChoice }
	}

	{ // Assoc limits view (scontrol show assoc_mgr)
		a.AssocLimitsView = NewStuiView(
			config.AssocLimitsCurrentEntity+" [scontrol show assoc_mgr]",
			a.AssocLimitsProvider,
			a.SetPageTitle,
			a.UpdateHeaderLineTwo,
			a.UpdateHeaderLineOne,
			a.copyCellToClipBoard,
			a.SortSelector.SetCurrentOption,
			&a.SearchPattern,
		)
		a.AssocLimitsView.SetFilter(config.AssocLimitsCurrentEntity)
		a.Pages.AddPage(config.ASSOC_LIMITS_PAGE, a.AssocLimitsView.Grid, true, false)
		a.AssocLimitsView.checkVisible = func() bool {
			name, _ := a.Pages.GetFrontPage()
			return name == config.ASSOC_LIMITS_PAGE
		}
	}

	{ // Scheduler View
		a.SchedView = tview.NewTextView()
		a.SchedView.
			SetDynamicColors(true).
			SetScrollable(true).
			SetWrap(false).
			SetTitleAlign(tview.AlignLeft).
			SetBorderPadding(1, 1, 1, 1) // Top, right, bottom, left padding
		a.Pages.AddPage(config.SDIAG_PAGE, a.SchedView, true, false)
	}

	{ // Starting position
		a.ActivatePage(config.StartPane)
	}
}

func (a *App) RefreshClusterMetadata() {
	h, c, v, err := config.GetSchedulerInfoWithTimeout(config.RequestTimeout)
	a.App.QueueUpdateDraw(func() {
		if err != nil {
			a.MainFlex.SetTitle(" [red]DISCONNECTED FROM CLUSTER[white] ")
			return
		}
		a.MainFlex.SetTitle(fmt.Sprintf(
			" stui on [%s / %s / Slurm %s] ", c, h, v,
		))
	})
}

func (a *App) UpdateAppTitle() {
	a.MainFlex.SetTitle(fmt.Sprintf(
		" stui on [%s / %s / Slurm %s] ", config.ClusterName, config.SchedulerHostName, config.SchedulerSlurmVersion,
	))
}

// Starts periodic background processes to refresh data
func (a *App) StartRefresh() {
	// Fetch and setup partitions list - static
	a.PartitionsData = model.EmptyTableData() // Initialize
	a.PartitionsData = a.PartitionsProvider.Data()

	// First render of all views
	a.NodesView.Render()
	a.JobsView.Render()
	a.SacctView.Render()
	a.SacctMgrView.Render()
	a.AssocLimitsView.Render()
	{ // Render sdiag
		d := a.SdiagProvider.Data()
		a.SchedView.SetText(d.Data)
	}
	a.FirstRenderComplete = true

	// Other one-off actions that can only take place post first render
	a.setupPartitionSelectorOptions(a.StateStore.State.PartitionFilter)
	a.NodesView.Table.ScrollToBeginning()
	a.JobsView.Table.ScrollToBeginning()
	if config.SacctEnabled {
		a.SacctMgrView.Table.ScrollToBeginning()
		a.SacctView.Table.ScrollToBeginning()
	}

	// Set periodic refreshes running. To make this very light on the scheduler, we:
	// 1. Do a full fetch of all sources at provider instantiation time, depending on configured quickstart/start-pane options.
	// 2. After that, only fetch data periodically for the active pane (this bit)
	// 3. On switching panes, if the data is older than refresh interval, we trigger a background refresh
	//    this happens in the key binds file. (keybinds.go)
	go func() {
		fetchTicker := time.NewTicker(config.RefreshInterval)
		defer fetchTicker.Stop()

		for {
			select {
			case <-fetchTicker.C:
				go a.RefreshClusterMetadata()
				a.App.QueueUpdateDraw(func() {
					switch a.GetCurrentPageName() {
					case config.NODES_PAGE:
						a.NodesView.FetchAndRender()
					case config.JOBS_PAGE:
						a.JobsView.FetchAndRender()
					case config.SACCTMGR_PAGE:
						a.SacctMgrView.FetchAndRender()
					case config.SACCT_PAGE:
						a.SacctView.FetchAndRender()
					case config.ASSOC_LIMITS_PAGE:
						a.AssocLimitsView.FetchAndRender()
					case config.SDIAG_PAGE:
						a.SdiagProvider.Fetch()
						a.SchedView.SetText(a.SdiagProvider.Data().Data)
					}
				})
			}
		}
	}()
}

// Sets current view and updates inner grid contents for selectors
func (a *App) ActivatePage(page string) {
	switch page {
	case config.NODES_PAGE:
		{
			a.SwitchToPage(config.NODES_PAGE)
			a.CurrentTableView = a.NodesView.Table
			a.SetHeaderGridInnerContents(
				a.PartitionSelector,
				a.NodeStateSelector,
				a.SortSelector,
			)
			if a.SearchPattern != "" {
				a.ShowSearchBox(a.NodesView.Grid)
			} else {
				a.HideSearchBox()
			}
			a.App.SetFocus(a.NodesView.Table)
			a.setupSortSelectorOptions(a.NodesProvider, a.NodesView.sortColumn)
			a.SetPageTitle(a.NodesView.completeTitle)
			go a.App.QueueUpdateDraw(func() {
				a.NodesView.FetchIfStaleAndRender(config.RefreshInterval)
			})
		}
	case config.JOBS_PAGE:
		{
			a.SwitchToPage(config.JOBS_PAGE)
			a.CurrentTableView = a.JobsView.Table
			a.SetHeaderGridInnerContents(
				a.PartitionSelector,
				a.JobStateSelector,
				a.SortSelector,
			)
			if a.SearchPattern != "" {
				a.ShowSearchBox(a.JobsView.Grid)
			} else {
				a.HideSearchBox()
			}
			a.App.SetFocus(a.JobsView.Table)
			a.setupSortSelectorOptions(a.JobsProvider, a.JobsView.sortColumn)
			a.SetPageTitle(a.JobsView.completeTitle)
			go a.App.QueueUpdateDraw(func() {
				a.JobsView.FetchIfStaleAndRender(config.RefreshInterval)
			})
		}
	case config.SACCT_PAGE:
		{
			if config.SacctEnabled {
				a.SwitchToPage(config.SACCT_PAGE)
				a.CurrentTableView = a.SacctView.Table
				a.SetHeaderGridInnerContents(
					a.PartitionSelector,
					a.JobStateSelector,
					a.SortSelector,
				)
				if a.SearchPattern != "" {
					a.ShowSearchBox(a.SacctView.Grid)
				} else {
					a.HideSearchBox()
				}
				a.App.SetFocus(a.SacctView.Table)
				a.setupSortSelectorOptions(a.SacctProvider, a.SacctView.sortColumn)
				a.SetPageTitle(a.SacctView.completeTitle)
				go a.App.QueueUpdateDraw(func() {
					a.SacctView.FetchIfStaleAndRender(config.RefreshInterval)
				})
			}
		}
	case config.SACCTMGR_PAGE:
		{
			if config.SacctEnabled {
				a.SwitchToPage(config.SACCTMGR_PAGE)
				a.CurrentTableView = a.SacctMgrView.Table
				a.SetHeaderGridInnerContents(
					a.SacctMgrEntitySelector,
					a.SortSelector,
				)
				if a.SearchPattern != "" {
					a.ShowSearchBox(a.SacctMgrView.Grid)
				} else {
					a.HideSearchBox()
				}
				a.App.SetFocus(a.SacctMgrView.Table)
				a.setupSortSelectorOptions(a.SacctMgrProvider, a.SacctMgrView.sortColumn)
				a.SetPageTitle(a.SacctMgrView.completeTitle)
				go a.App.QueueUpdateDraw(func() {
					a.SacctMgrView.FetchIfStaleAndRender(config.RefreshInterval)
				})
			}
		}
	case config.ASSOC_LIMITS_PAGE:
		{
			a.SwitchToPage(config.ASSOC_LIMITS_PAGE)
			a.CurrentTableView = a.AssocLimitsView.Table
			a.SetHeaderGridInnerContents(
				a.AssocLimitsEntitySelector,
				a.SortSelector,
			)
			if a.SearchPattern != "" {
				a.ShowSearchBox(a.AssocLimitsView.Grid)
			} else {
				a.HideSearchBox()
			}
			a.App.SetFocus(a.AssocLimitsView.Table)
			a.setupSortSelectorOptions(a.AssocLimitsProvider, a.AssocLimitsView.sortColumn)
			a.SetPageTitle(a.AssocLimitsView.completeTitle)
			go a.App.QueueUpdateDraw(func() {
				a.AssocLimitsView.FetchIfStaleAndRender(config.RefreshInterval)
			})
		}
	case config.SDIAG_PAGE:
		{
			a.SwitchToPage(config.SDIAG_PAGE)
			a.SetPageTitle(" Scheduler status (sdiag) ")
			a.CurrentTableView = nil
			a.HideSearchBox()
			a.SetHeaderGridInnerContents(tview.NewBox())
			a.UpdateHeaderLineOne("")
			a.UpdateHeaderLineTwo("")
			a.App.SetFocus(a.SchedView)
			//a.SdiagProvider.Fetch()
			go a.App.QueueUpdateDraw(func() {
				a.SdiagProvider.FetchIfStale(config.RefreshInterval)
				a.SchedView.SetText(a.SdiagProvider.Data().Data) // This has no "render" function, we set it manually
			})
		}
	}
}
