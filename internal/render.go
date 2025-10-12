package trsense

import (
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
	"github.com/sirupsen/logrus"
)

type Render struct {
	App                        *tview.Application
	Pages                      *tview.Pages
	TorrentsCategoriesWidget   *tview.Table
	TorrentsStatsWidget        *tview.Flex
	TorrentsRateTrafficWidget *tview.Flex
	StatsView                  *tview.Flex
	SearchView                 *tview.Flex
	MainView                   *tview.Grid
	HeaderView                 *tview.Flex
	StatusView *tview.Flex
	TorrentsTableWidget        *tview.Table
	TorrentDetailTabWidget     *tview.Table
	TorrentDetailView          *tview.Flex
	TorrentDetailContentWidget *tview.Pages
	TorrentDetailPageView      *tview.Flex
	TorrentInfoView            *tview.Grid
	TorrentPeerView            *tview.Table
	TorrentTrackerView         *tview.Table
	TorrentFileEditView        *tview.Flex
	TorrentFileView            *tview.TreeView
	TorrentAddView             *tview.Form
	TorrentDeleteView          *tview.Form
	TorrentEditView            *tview.Form
	SessionSettingView *tview.Form

	View *View
	Data *Datastore
	Log  *logrus.Logger
}

func (r *Render) Setup() {
	r.Pages = tview.NewPages()

	r.DrawMain()
	r.DrawStatus()

	flex := tview.NewFlex().SetDirection(tview.FlexRow).
		AddItem(r.Pages, 0, 10, true).
		AddItem(r.StatusView, 1, 1, false)
	flex.SetBorder(false)

	r.ConfigureAllEventHandlers()

	flex.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		if event.Key() == tcell.KeyCtrlQ {
			r.Exit()
		}
		return event
	})
	r.App.SetRoot(flex, true).SetFocus(r.Pages).EnableMouse(true)
}

func (r *Render) Render() {
	if err := r.App.Run(); err != nil {
		r.Log.Fatalf("failed to render: %v", err)
	}
}

func (r *Render) Exit() {
	r.App.Stop()
}

func (r *Render) RedrawWidgets() {
	r.Log.Debug("Start redrawing")
	r.Data.Update()
	r.App.QueueUpdateDraw(func() {
		r.UpdateWidgetContent()
	})
}

func (r *Render) DrawWidgets() {
	r.Data.UpdateView()
	r.UpdateWidgetContent()
}

func (r *Render) UpdateWidgetContent() {
	r.Log.Debug("Ready")
	r.drawTorrentsCategoriesWidgetContent()
	r.drawTorrentsStatsWidgetContent()
	r.drawTorrentsTableContent()
	if _, _, ok := r.getTableSelectedTorrentID(); ok {
		r.drawTorrentDetailContent()
	}
	r.Log.Debug("Redraw done")
}

func (r *Render) drawAndFilter(filter TorrentFilterConfig) {
	r.Log.Debugf("receive filter change: %v, %s", filter.Mode, filter.Keyword)
	r.View.torrentFilterConfig = filter
	r.Data.FilterAllTorrents()
	r.drawAndSortTorrents()
}

func (r *Render) drawAndSort(mode TorrentSortMode) {
	r.Log.Debugf("receive sort change: %v", mode)
	if mode == r.View.torrentSortConfig.Mode {
		r.View.torrentSortConfig.Reversed = !(r.View.torrentSortConfig.Reversed)
	} else {
		r.View.torrentSortConfig = TorrentSortConfig{
			Mode:     mode,
			Reversed: false,
		}
	}
	r.drawAndSortTorrents()
}

func (r *Render) drawAndSortTorrents() {
	r.Data.SortAllTorrents()
	r.drawTorrentsCategoriesWidgetContent()
	r.drawTorrentsTableContent()
	r.TorrentsTableWidget.ScrollToBeginning()
	r.TorrentsTableWidget.Select(1, 0)
}

func (r *Render) ConfigureAllEventHandlers() {
	r.ConfigureMainHandlers()
}

func (r *Render) DrawStatus() {
	r.StatusView = tview.NewFlex()

	r.InitTorrentsStatsWidget()
	r.StatusView.AddItem(r.TorrentsStatsWidget, 0, 1, false)
}

func (r *Render) DrawMain() {
	r.InitTorrentsCategoriesWidget()
	r.InitTorrentsStatsWidget()
	r.HeaderView = tview.NewFlex().SetDirection(tview.FlexRow).
		AddItem(r.TorrentsCategoriesWidget, 1, 0, false)

	r.drawTorrentsTable()
	r.drawTorrentDetail()

	main := tview.NewGrid().SetRows(1, -2, -1).SetColumns(-1)
	main.
		AddItem(r.HeaderView, 0, 0, 1, 1, 0, 0, false).
		AddItem(r.TorrentsTableWidget, 1, 0, 1, 1, 0, 0, true).
		AddItem(r.TorrentDetailView, 2, 0, 1, 1, 0, 0, false)
	main.SetBorder(false)

	r.MainView = main
	r.Pages.AddPage("main", r.MainView, true, true)
}

func (r *Render) drawTorrentsTable() {
	r.TorrentsTableWidget = r.getTorrentsTable()

	r.drawTorrentsTableContent()
}

func (r *Render) drawTorrentDetail() {
	r.TorrentInfoView = tview.NewGrid()
	r.TorrentTrackerView = tview.NewTable().SetFixed(1, 0)
	r.TorrentPeerView = tview.NewTable().SetFixed(1, 0)
	r.TorrentFileView = tview.NewTreeView()

	r.TorrentDetailTabWidget = r.getTorrentDetailTab()
	r.TorrentDetailContentWidget = r.getTorrentDetailContent()

	r.TorrentDetailView = tview.NewFlex()
	r.TorrentDetailView.SetDirection(tview.FlexRow).AddItem(r.TorrentDetailTabWidget, 1, 0, false).AddItem(r.TorrentDetailContentWidget, 0, 1, false)

	r.drawTorrentDetailContent()
}

func (r *Render) drawTorrentDetailContent() {
	id, _, ok := r.getTableSelectedTorrentID()
	if ok {
		r.drawTorrentDetailInfoContent(id)
		r.drawTorrentDetailTrackerContent(id)
		r.drawTorrentDetailPeerContent(id)
		r.drawTorrentDetailFileContent(nil, id)
	}
}

func (r *Render) drawTorrentFileEdit(id int64) {
	r.getTorrentFileEditWidget(id)
	r.Pages.AddPage("torrent-file-edit", r.TorrentFileEditView, true, false)
}

func (r *Render) drawTorrentAdd() {
	r.getTorrentAddWidget()
	r.Pages.AddPage("torrent-add", r.TorrentAddView, true, false)
}

func (r *Render) drawTorrentDelete(id int64) {
	r.getTorrentDeleteWidget(id)
	r.Pages.AddPage("torrent-delete", r.TorrentDeleteView, true, false)
}

func (r *Render) drawTorrentEdit(id int64) {
	r.getTorrentEditWidget(id)
	r.Pages.AddPage("torrent-edit", r.TorrentEditView, true, false)
}

func (r *Render) drawSessionSettings() {
	r.SessionSettingView = r.getSessionSettingWidget()
	r.Pages.AddPage("settings", r.SessionSettingView, true, false)
}

func (r *Render) drawHelp() {
	help := r.getHelpWidget()
	r.Pages.AddPage("help", help, true, false)
}

func (r *Render) closePage(id string) {
	r.Pages.HidePage(id).RemovePage(id)
	r.Pages.SwitchToPage("main")
}

func (r *Render) getTableSelectedTorrentID() (int64, int, bool) {
	row, _ := r.TorrentsTableWidget.GetSelection()
	if row < 1 || row >= r.TorrentsTableWidget.GetRowCount() {
		return 0, 0, false
	}
	return r.View.allTorrentIDs[row-1], row, true
}

func (r *Render) getMultiSelectedTorrentIDs() []int64 {
	ids := []int64{}
	for id, selected := range r.View.selectedTorrentIDMap {
		if selected {
			ids = append(ids, id)
		}
	}
	return ids
}
