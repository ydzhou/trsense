package trsense

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

func (r *Render) InitTorrentsCategoriesWidget() {
	r.TorrentsCategoriesWidget = tview.NewTable().SetSelectable(false, true).Select(0, 1).
		SetSelectedStyle(tcell.Style{}.Foreground(TabTextActivatedColor).Background(TabActivatedColor))
	r.TorrentsCategoriesWidget.SetBorder(false)

	r.drawTorrentsCategoriesWidgetContent()
}

func (r *Render) drawTorrentsCategoriesWidgetContent() {
	data := []string{
		fmt.Sprintf("%s", SearchIcon),
		fmt.Sprintf("%s All [%d]", TotalIcon, r.View.sideView.TotalNum),
		fmt.Sprintf("%s Download [%d]", DownloadIcon, r.View.sideView.TotalDownload),
		fmt.Sprintf("%s Upload [%d]", UploadIcon, r.View.sideView.TotalUpload),
		fmt.Sprintf("%s Seed [%d]", SeedIcon, r.View.sideView.TotalSeed),
		fmt.Sprintf("%s Stopped [%d]", StoppedIcon, r.View.sideView.TotalStopped),
		fmt.Sprintf("%s Error [%d]", ErrorIcon, r.View.sideView.TotalError),
	}
	for i, val := range data {
		cell := getTableCell(val)
		if i > 0 {
			cell.SetExpansion(1)
		}
		r.TorrentsCategoriesWidget.SetCell(0, i, cell)
	}
}

func (r *Render) InitTorrentsStatsWidget() {
	r.TorrentsStatsWidget = tview.NewFlex()

	r.drawTorrentsStatsWidgetContent()
}

func (r *Render) drawTorrentsStatsWidgetContent() {
	downloadLimit := ""
	if r.View.statusView.DownloadLimited {
		downloadLimit = fmt.Sprintf("|%s", r.View.statusView.TotalDownloadLimit)
	}
	downloadStat := fmt.Sprintf("%s %-8s%-8s (%s)", RateDownloadIcon, r.View.statusView.TotalRateDownload, downloadLimit, r.View.statusView.TotalDownloaded)
	uploadLimit := ""
	if r.View.statusView.UploadLimited {
		uploadLimit = fmt.Sprintf("|%s", r.View.statusView.TotalUploadLimit)
	}
	uploadStat := fmt.Sprintf("%s %-8s%-8s (%s)", RateUploadIcon, r.View.statusView.TotalRateUpload, uploadLimit, r.View.statusView.TotalUploaded)
	traffic := tview.NewTextView()
	traffic.SetText(fmt.Sprintf("Download: %s; Upload: %s", downloadStat, uploadStat)).SetBackgroundColor(StatusColor)

	r.TorrentsStatsWidget.Clear()
	r.TorrentsStatsWidget.AddItem(traffic, 0, 1, false)
}

func (r *Render) InitTorrentsRateTrafficWidget() {
	r.TorrentsRateTrafficWidget = tview.NewFlex()
}

func (r *Render) drawTorrentsRateTrafficWidgetContent() {
	rate := tview.NewBox()
	r.TorrentsRateTrafficWidget.AddItem(rate, 1, 0, false)
}

func (r *Render) getTorrentFindWidget() *tview.Form {
	find := tview.NewForm()
	filter := TorrentFilterConfig{}
	find.
		AddDropDown("Filter By", []string{"Name", "Tracker", "Label"}, 0, func(_ string, idx int) {
			filter.Mode = TorrentFilterMode(idx + 6)
		}).
		AddInputField("Find Torrent", "", 100, nil, func(text string) {
			filter.Keyword = text
		}).
		AddButton("Search", func() {
			r.drawAndFilter(filter)
			r.closePage("torrent-find")
		})
	find.SetCancelFunc(func() {
		r.closePage("torrent-find")
		r.TorrentsCategoriesWidget.Select(0, 1)
	})

	return find
}

func (r *Render) ConfigureHeaderHandlers() {
	r.TorrentsCategoriesWidget.SetSelectionChangedFunc(func(_ int, col int) {
		if col > 0 && col < 7 {
			filter := TorrentFilterConfig{
				Mode: TorrentFilterMode(col - 1),
			}
			r.drawAndFilter(filter)
		}
	}).SetSelectedFunc(func(_ int, col int) {
		if col == 0 {
			r.Pages.AddPage("torrent-find", r.getTorrentFindWidget(), true, false)
			r.Pages.SwitchToPage("torrent-find")
			r.App.SetFocus(r.Pages)
		}
	}).SetBlurFunc(func() {
		r.TorrentsCategoriesWidget.SetSelectedStyle(tcell.Style{}.Background(ActivatedBackgroundColor))
	}).SetFocusFunc(func() {
		r.TorrentsCategoriesWidget.SetSelectedStyle(tcell.Style{}.Background(ActivatedFocusBackgroundColor))
	})

	r.HeaderView.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		switch event.Key() {
		case tcell.KeyTab, tcell.KeyEscape:
			r.App.SetFocus(r.TorrentsTableWidget)
		}
		return event
	})
}

func (r *Render) ConfigureMainHandlers() {
	r.ConfigureHeaderHandlers()
	r.ConfigureTorrentDetailHandlers()
	r.ConfigureTorrentsTableHandlers()

	r.MainView.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		switch event.Key() {
		case tcell.KeyCtrlP:
			r.drawSessionSettings()
			r.Pages.SwitchToPage("settings")
		}
		switch event.Rune() {
		case 'O':
			r.drawTorrentAdd()
			r.Pages.SwitchToPage("torrent-add")
		case '?':
			r.drawHelp()
			r.Pages.SwitchToPage("help")
		case '1', '2', '3', '4', '5', '6':
			idx := int(event.Rune() - '0')
			r.TorrentsCategoriesWidget.Select(0, idx)
		}

		return event
	})
}

func (r *Render) getTorrentsTable() *tview.Table {
	table := tview.NewTable()
	table.Select(1, 0).SetFixed(1, 1).SetSelectable(true, false).SetEvaluateAllRows(true).SetBorder(false)

	return table
}
func (r *Render) drawTorrentsTableContent() {
	table := r.TorrentsTableWidget
	table.Clear()
	header := []string{
		" ",
		" ",
		fmt.Sprintf("    %s", "Name"),
		fmt.Sprintf("    %s", "Down"),
		fmt.Sprintf("      %s", "Up"),
		fmt.Sprintf("    %s", "Size"),
		"   ",
		"Ratio",
		"Added Date",
		"Site",
		"Label",
	}

	for j, val := range header {
		c := tview.NewTableCell(val).SetTextColor(TableHeaderColor)
		if j == 3 || j == 4 || j == 5 {
			c.SetAlign(tview.AlignRight)
		}
		table.SetCell(0, j, c)
	}

	for i := 1; i < len(r.View.allTorrentIDs)+1; i++ {
		item := r.View.allTorrentView.Items[r.View.allTorrentIDs[i-1]]
		table.SetCell(i, 0, getTableCell(item.StatusIcon))
		selectedStatusIcon := UnselectedIcon
		if r.View.selectedTorrentIDMap[item.ID] {
			selectedStatusIcon = SelectedIcon
		}
		table.SetCell(i, 1, getTableCell(selectedStatusIcon))
		table.SetCell(i, 2, getTableCell(item.Name).SetMaxWidth(50).SetExpansion(1))
		table.SetCell(i, 3, getTableCell(item.RateDownload).SetAlign(tview.AlignRight))
		table.SetCell(i, 4, getTableCell(item.RateUpload).SetAlign(tview.AlignRight))
		table.SetCell(i, 5, getTableCell(item.Size).SetAlign(tview.AlignRight))
		table.SetCell(i, 6, getTableCell(item.Progress))
		table.SetCell(i, 7, getTableCell(item.UploadRatio))
		table.SetCell(i, 8, getTableCell(item.AddedDate))
		table.SetCell(i, 9, getTableCell(item.SiteName).SetMaxWidth(10))
		table.SetCell(i, 10, getTableCell(item.Labels).SetMaxWidth(30))
	}
}

func getTableCell(text string) *tview.TableCell {
	style := tcell.Style{}.Foreground(FgColor).Background(BgColor)
	return tview.NewTableCell(text).SetStyle(style).SetTransparency(true)
}

func (r *Render) ConfigureTorrentsTableHandlers() {
	r.TorrentsTableWidget.SetSelectedFunc(func(row int, col int) {
		if row == 0 && col > 1 {
			r.drawAndSort(TorrentSortMode(col - 1))
			return
		}
		r.App.SetFocus(r.TorrentDetailTabWidget)
	}).SetSelectionChangedFunc(func(row int, _ int) {
		if row == 0 {
			r.TorrentsTableWidget.SetSelectable(true, true)
			return
		}
		r.TorrentsTableWidget.SetSelectable(true, false)
		r.drawTorrentDetailContent()
	}).SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		switch event.Key() {
		case tcell.KeyTab:
			r.App.SetFocus(r.TorrentsCategoriesWidget)
		}
		id, row, ok := r.getTableSelectedTorrentID()
		if ok {
			switch event.Rune() {
			case ' ':
				r.View.selectedTorrentIDMap[id] = !r.View.selectedTorrentIDMap[id]
				selectedStatusIcon := UnselectedIcon
				if r.View.selectedTorrentIDMap[id] {
					selectedStatusIcon = SelectedIcon
				}
				r.TorrentsTableWidget.SetCellSimple(row, 1, selectedStatusIcon)
			case 'D':
				r.drawTorrentDelete(id)
				r.Pages.SwitchToPage("torrent-delete")
			case 'E':
				r.drawTorrentEdit(id)
				r.Pages.SwitchToPage("torrent-edit")
			case 'S':
				//r.DrawWidgets()
				r.Data.Client.StopTorrents([]int64{id})
			case 'R':
				//r.DrawWidgets()
				r.Data.Client.StartTorrents([]int64{id})
			case 'V':
				//r.DrawWidgets()
				r.Data.Client.VerifyTorrents([]int64{id})
			case 'A':
				//r.DrawWidgets()
				r.Data.Client.ReannouceTorrents([]int64{id})
			case 'F':
				r.drawTorrentFileEdit(id)
				r.Pages.SwitchToPage("torrent-file-edit")
			}
		}
		return event
	}).SetBlurFunc(func() {
		r.TorrentsTableWidget.SetSelectedStyle(tcell.Style{}.Background(ActivatedBackgroundColor))
	}).SetFocusFunc(func() {
		r.TorrentsTableWidget.SetSelectedStyle(tcell.Style{}.Background(ActivatedFocusBackgroundColor))
	})

	r.TorrentDetailTabWidget.SetSelectionChangedFunc(func(row int, col int) {
		contentIDs := []string{"torrent-info", "torrent-peer", "torrent-tracker", "torrent-file"}
		r.TorrentDetailContentWidget.SwitchToPage(contentIDs[col])
	}).SetDoneFunc(func(key tcell.Key) {
		r.Pages.SwitchToPage("main")
	}).SetBlurFunc(func() {
		r.TorrentDetailTabWidget.SetSelectedStyle(tcell.Style{}.Background(ActivatedBackgroundColor))
	}).SetFocusFunc(func() {
		r.TorrentDetailTabWidget.SetSelectedStyle(tcell.Style{}.Background(ActivatedFocusBackgroundColor))
	})
}

func (r *Render) getTorrentDetailTab() *tview.Table {
	tab := tview.NewTable()
	tabLabels := []string{"Info", "Peer", "Tracker", "File"}
	for i, label := range tabLabels {
		tab.SetCell(0, i, tview.NewTableCell(label).SetExpansion(1).SetBackgroundColor(TabColor).SetAlign(tview.AlignCenter))
	}
	tab.SetSelectable(false, true).Select(0, 0)

	return tab
}

func (r *Render) getTorrentDetailContent() *tview.Pages {
	content := tview.NewPages().
		AddPage("torrent-info", r.TorrentInfoView, true, true).
		AddPage("torrent-peer", r.TorrentPeerView, true, false).
		AddPage("torrent-tracker", r.TorrentTrackerView, true, false).
		AddPage("torrent-file", r.TorrentFileView, true, false)
	content.SetBorder(false)

	return content
}

func (r *Render) ConfigureTorrentDetailHandlers() {
	r.TorrentDetailTabWidget.SetSelectionChangedFunc(func(row int, col int) {
		contentIDs := []string{"torrent-info", "torrent-peer", "torrent-tracker", "torrent-file"}
		r.TorrentDetailContentWidget.SwitchToPage(contentIDs[col])
	}).SetDoneFunc(func(key tcell.Key) {
		r.Pages.SwitchToPage("main")
	}).SetBlurFunc(func() {
		r.TorrentDetailTabWidget.SetSelectedStyle(tcell.Style{}.Background(ActivatedBackgroundColor))
	}).SetFocusFunc(func() {
		r.TorrentDetailTabWidget.SetSelectedStyle(tcell.Style{}.Background(ActivatedFocusBackgroundColor))
	})
}

func (r *Render) drawTorrentDetailInfoContent(id int64) {
	torrentInfoView := r.TorrentInfoView
	torrentInfoView.Clear()
	torrentInfoView.SetRows(1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1).SetColumns(20, 0)
	detail := r.View.torrentViewMap[id]

	infoItems := [][]string{
		{"Name", detail.Name},
		{"ID", getIDStr(detail.ID)},
		{"Hash", detail.HashString},
		{"Status", getTorrentStatusDisplayValue(detail.Status)},
		{"Progress", detail.Progress},
		{"Added Date", detail.AddedDate},
		{"Complete Date", detail.DoneDate},
		{"Ratio", detail.UploadRatio},
		{"Uploaded Size", detail.Uploaded},
		{"Total Size", detail.Size},
		{"Download Dir", detail.DownloadDir},
		{"Labels", strings.Join(detail.Labels, ",")},
		{"Error", detail.Error},
	}

	for i := 0; i < len(infoItems); i++ {
		torrentInfoView.AddItem(tview.NewTextView().SetText(infoItems[i][0]), i, 0, 1, 1, 0, 0, false).AddItem(tview.NewTextView().SetText(infoItems[i][1]), i, 1, 1, 1, 0, 0, false)
	}
}

func (r *Render) drawTorrentDetailTrackerContent(id int64) {
	torrentTrackerView := r.TorrentTrackerView
	torrentTrackerView.Clear()
	detail := r.View.torrentViewMap[id]

	trackerHeader := []string{fmt.Sprintf("%-30s", "Host"), "Leecher", "Seeder", "Annouce", "          ", "Scrape", "          "}
	for j, val := range trackerHeader {
		torrentTrackerView.SetCell(0, j, tview.NewTableCell(val).SetTextColor(TableHeaderColor))
	}

	for i, tracker := range detail.Trackers {
		trackerItem := []string{
			tracker.Host,
			fmt.Sprintf("%d", tracker.LeecherCount),
			fmt.Sprintf("%d", tracker.SeederCount),
			tracker.LastAnnounceTime,
			tracker.LastAnnounceStatus,
			tracker.LastScrapeTime,
			tracker.LastScrapeStatus,
		}
		for j, val := range trackerItem {
			torrentTrackerView.SetCellSimple(i+1, j, val)
		}
	}
}

func (r *Render) drawTorrentDetailPeerContent(id int64) {
	torrentPeerView := r.TorrentPeerView
	torrentPeerView.Clear()
	detail := r.View.torrentViewMap[id]

	peerHeader := []string{"          ", fmt.Sprintf("%-20s", "IP"), fmt.Sprintf("%-10s", "Down"), fmt.Sprintf("%-10s", "Up"), "", "Client"}
	for j, val := range peerHeader {
		torrentPeerView.SetCell(0, j, tview.NewTableCell(val).SetTextColor(TableHeaderColor))
	}

	for i, p := range detail.Peers {
		peerItem := []string{
			p.Country,
			p.Address,
			p.RateDownload,
			p.RateUpload,
			p.Progress,
			p.ClientName,
		}
		for j, val := range peerItem {
			torrentPeerView.SetCellSimple(i+1, j, val)
		}
	}
}

func (r *Render) drawTorrentDetailFileContent(selectedMap map[int64]bool, id int64) {
	detail := r.View.torrentViewMap[id]

	if selectedMap == nil {
		selectedMap = map[int64]bool{}
		for _, f := range detail.Files {
			selectedMap[f.ID] = f.Wanted
		}
	}

	r.TorrentFileView.SetRoot(tview.NewTreeNode(".").SetSelectable(false))
	for _, f := range detail.Files {
		curr := r.TorrentFileView.GetRoot()
		for i, path := range f.Paths {
			exist := false
			for _, child := range curr.GetChildren() {
				if child.GetText() == path {
					curr = child
					exist = true
					break
				}
			}
			if !exist {
				node := tview.NewTreeNode(path)
				curr.AddChild(node).SetSelectable(false)
				curr = node
			}
			if i == len(f.Paths)-1 {
				curr.SetReference(f).SetSelectable(true)
				if !f.Wanted {
					curr.SetText(fmt.Sprintf("Skipped (%s) %s", f.Size, f.Paths)).SetColor(FileSkipColor)
				} else {
					curr.SetText(fmt.Sprintf("%s (%s) %s", f.Progress, f.Size, f.Paths)).SetColor(FileDoneColor)
				}
				curr.SetSelectedFunc(func() {
					ref := curr.GetReference().(*FileDetail)
					if !selectedMap[ref.ID] {
						selectedMap[ref.ID] = true
						curr.SetColor(FileDoneColor)
					} else {
						selectedMap[ref.ID] = false
						curr.SetColor(FileSkipColor)
					}
				})
			}
		}
	}
}

func (r *Render) getTorrentFileEditWidget(id int64) {
	detail := r.View.torrentViewMap[id]

	selectedMap := map[int64]bool{}
	for _, f := range detail.Files {
		selectedMap[f.ID] = f.Wanted
	}

	if r.TorrentFileView == nil {
		r.TorrentFileView = tview.NewTreeView()
	}
	r.TorrentFileView.SetBorder(false)

	form := tview.NewForm().AddTextView("", fmt.Sprintf("%s\nSelect Files to Download", detail.Name), 0, 0, false, false).
		AddButton("Update", func() {
			selected := []int64{}
			unselected := []int64{}
			for id, v := range selectedMap {
				if v {
					selected = append(selected, id)
				} else {
					unselected = append(unselected, id)
				}
			}
			if ok := r.Data.Client.SelectTorrentFiles(detail.ID, selected, unselected); !ok {
				form := r.TorrentFileEditView.GetItem(0).(*tview.Form)
				form.AddTextView("Warning", "Failed to update selected files. Please try to submit again.", 0, 0, true, false)
			} else {
				//r.DrawWidgets()
				r.closePage("torrent-file-edit")
			}
		}).AddButton("Cancel", func() { r.closePage("torrent-file-edit") })

	r.drawTorrentDetailFileContent(selectedMap, id)

	r.TorrentFileEditView = tview.NewFlex().SetDirection(tview.FlexRow).AddItem(form, 0, 3, false).AddItem(r.TorrentFileView, 0, 7, true)
	r.TorrentFileEditView.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		if event.Key() == tcell.KeyEscape {
			r.closePage("torrent-file-edit")
		}
		return event
	})
}

func (r *Render) getTorrentAddWidget() {
	path := ""
	downloadDir := r.View.settingView.DownloadDir
	paused := false
	priority := 0
	var labels []string
	r.TorrentAddView = tview.NewForm().
		AddTextArea("Torrent Files", "", 100, 10, -1, func(text string) { path = text }).
		AddInputField("Download To", r.View.settingView.DownloadDir, 50, nil, func(text string) { downloadDir = text }).
		AddCheckbox("Start Torrent Now", true, func(checked bool) { paused = !checked }).
		AddDropDown("Priority", []string{"Normal", "High"}, 0, func(_ string, option int) { priority = option }).
		AddInputField("Labels", "", 50, nil, func(text string) {
			labels = strings.Split(text, ",")
		}).
		AddButton("Add", func() {
			if ok := r.Data.Client.AddTorrents(path, downloadDir, paused, int64(priority), labels); !ok {
				r.TorrentAddView.AddTextView("Warning", "Failed to add torrent. Please try to submit again.", 0, 0, true, false)
			} else {
				//r.DrawWidgets()
				go r.closePage("torrent-add")
			}
		}).
		AddButton("Cancel", func() {
			go r.closePage("torrent-add")
		}).SetCancelFunc(func() {
		go r.closePage("torrent-add")
	})
	r.TorrentAddView.SetBorder(false).SetTitle("Add Torrent")
}

func (r *Render) getTorrentDeleteWidget(id int64) {
	deleteLocalData := false
	r.TorrentDeleteView = tview.NewForm().AddTextView("Torrent", r.View.torrentViewMap[id].Name, 0, 2, true, false).
		AddTextView("", "", 40, 1, false, false).
		AddCheckbox("Delete Downloaded Files", false, func(checked bool) { deleteLocalData = checked }).
		AddButton("Delete", func() {
			if ok := r.Data.Client.DeleteTorrent([]int64{id}, deleteLocalData); !ok {
				r.TorrentDeleteView.AddTextView("Warning", "Failed to delete torrent. Please try to submit again.", 0, 0, true, false)
			} else {
				//r.DrawWidgets()
				r.closePage("torrent-delete")
			}
		}).
		AddButton("Cancel", func() {
			r.closePage("torrent-delete")
		}).SetCancelFunc(func() {
		r.closePage("torrent-delete")
	})
	r.TorrentDeleteView.SetBorder(false).SetTitle("Delete Torrent")
}

func (r *Render) getTorrentEditWidget(id int64) {
	torrent := r.Data.Torrents[id]
	priority := torrent.BandwidthPriority
	labels := make([]string, len(torrent.Labels))
	copy(labels, torrent.Labels)
	downloadLimit := int64(torrent.DownloadLimit.Kbit())
	downloadLimited := torrent.DownloadLimited
	uploadLimit := int64(torrent.UploadLimit.Kbit())
	uploadLimited := torrent.UploadLimited
	seedRatioLimit := torrent.UploadRatioLimit
	seedRatioMode := torrent.UploadRatioMode
	r.TorrentEditView = tview.NewForm().AddTextView("Torrent", r.View.torrentViewMap[id].Name, 0, 2, false, false).
		AddDropDown("Priority", []string{"Normal", "High"}, int(priority), func(_ string, option int) {
			priority = int64(option)
		}).
		AddInputField("Labels", strings.Join(labels, ","), 50, nil, func(text string) {
			labels = strings.Split(text, ",")
		}).
		AddTextView("", "Customize speed limit for this torrent. If no limit is set, download/upload speed is limited by the global values configured for the current session.", 0, 2, false, false).
		AddCheckbox("Enable Download Limit", downloadLimited, func(checked bool) { downloadLimited = checked }).
		AddInputField("Download Speed Limit (KB/s)", fmt.Sprintf("%d", downloadLimit), 50, nil, func(text string) {
			if val, err := strconv.Atoi(text); err != nil {
				r.Log.Errorf("failed to parse download speed limit value: %v", err)
			} else {
				downloadLimit = int64(val)
			}
		}).
		AddCheckbox("Enable Upload Limit", uploadLimited, func(checked bool) { uploadLimited = checked }).
		AddInputField("Upload Speed Limit (KB/s)", fmt.Sprintf("%d", uploadLimit), 50, nil, func(text string) {
			if val, err := strconv.Atoi(text); err != nil {
				r.Log.Errorf("failed to parse upload speed limit value: %v", err)
			} else {
				uploadLimit = int64(val)
			}
		}).
		AddTextView("", "Customize seed mode. Global mode uses the global value configured for this session. Unlimited mode ignores the upload ratio.", 0, 2, false, false).
		AddDropDown("Set Seed Mode", []string{"Global", "Custom", "Unlimited"}, int(seedRatioMode), func(_ string, option int) {
			seedRatioMode = TorrentSeedRatioMode(option)
		}).
		AddInputField("Seed Ratio Limit", fmt.Sprintf("%.2f", seedRatioLimit), 50, nil, func(text string) {
			if val, err := strconv.ParseFloat(text, 64); err != nil {
				r.Log.Errorf("failed to parse upload speed limit value: %v", err)
			} else {
				seedRatioLimit = val
			}
		}).
		AddButton("Update", func() {
			if ok := r.Data.Client.EditTorrent([]int64{id}, priority, labels, downloadLimit, downloadLimited, uploadLimit, uploadLimited, seedRatioLimit, int64(seedRatioMode)); !ok {
				r.TorrentEditView.AddTextView("Warning", "Failed to update the torrent. Please try to submit again.", 0, 0, true, false)
			} else {
				//r.DrawWidgets()
				r.closePage("torrent-edit")
			}
		}).
		AddButton("Cancel", func() {
			r.closePage("torrent-edit")
		}).SetCancelFunc(func() {
		r.closePage("torrent-edit")
	})
	r.TorrentEditView.SetBorder(false).SetTitle("Edit Torrent")
}

func (r *Render) getSessionSettingWidget() *tview.Form {
	session := r.Data.Session
	downloadDir := session.DownloadDir
	altDownLimit := int64(session.AltRateDown.Kbit())
	altUpLimit := int64(session.AltRateUp.Kbit())
	altRateEnabled := session.AltRateEnabled
	downloadLimit := int64(session.DownloadLimit.Kbit())
	downloadLimited := session.DownloadLimited
	uploadLimit := int64(session.UploadLimit.Kbit())
	uploadLimited := session.UploadLimited
	DHTEnabled := session.DHTEnabled
	PEXEnabled := session.PEXEnabled
	LPDEnabled := session.LPDEnabled
	UTPEnabled := session.UTPEnabled
	settings := tview.NewForm()
	settings.AddTextView("", "Preferences", 0, 2, false, false).
		AddInputField("Download To", session.DownloadDir, 50, nil, func(text string) {
			downloadDir = text
		}).
		AddCheckbox("Enable Download Limit", downloadLimited, func(checked bool) { downloadLimited = checked }).
		AddInputField("Download Speed Limit (KB/s)", fmt.Sprintf("%d", downloadLimit), 50, nil, func(text string) {
			if val, err := strconv.Atoi(text); err != nil {
				r.Log.Errorf("failed to parse session download speed limit value: %v", err)
			} else {
				downloadLimit = int64(val)
			}
		}).
		AddCheckbox("Upload Speed Limit", uploadLimited, func(checked bool) { uploadLimited = checked }).
		AddInputField("Upload Speed Limit (KB/s)", fmt.Sprintf("%d", uploadLimit), 50, nil, func(text string) {
			if val, err := strconv.Atoi(text); err != nil {
				r.Log.Errorf("failed to parse session upload speed limit value: %v", err)
			} else {
				uploadLimit = int64(val)
			}
		}).
		AddCheckbox("Enable Alt Speed", altRateEnabled, func(checked bool) { altRateEnabled = checked }).
		AddInputField("Download Alt Speed (KB/s)", fmt.Sprintf("%d", altDownLimit), 50, nil, func(text string) {
			if val, err := strconv.Atoi(text); err != nil {
				r.Log.Errorf("failed to parse session download speed limit value: %v", err)
			} else {
				altUpLimit = int64(val)
			}
		}).
		AddInputField("Upload Alt Speed (KB/s)", fmt.Sprintf("%d", altUpLimit), 50, nil, func(text string) {
			if val, err := strconv.ParseFloat(text, 64); err != nil {
				r.Log.Errorf("failed to parse session upload speed limit value: %v", err)
			} else {
				altDownLimit = int64(val)
			}
		}).
		AddCheckbox("Enable DHT", DHTEnabled, func(checked bool) { DHTEnabled = checked }).
		AddCheckbox("Enable PEX", PEXEnabled, func(checked bool) { PEXEnabled = checked }).
		AddCheckbox("Enable LPD", LPDEnabled, func(checked bool) { LPDEnabled = checked }).
		AddCheckbox("Enable uTP", UTPEnabled, func(checked bool) { UTPEnabled = checked }).
		AddButton("Update", func() {
			if ok := r.Data.Client.SetSession(
				downloadDir, altDownLimit, altUpLimit, altRateEnabled, downloadLimit, downloadLimited, uploadLimit, uploadLimited, DHTEnabled, PEXEnabled, LPDEnabled, UTPEnabled,
			); !ok {
				settings.AddTextView("Warning", "Failed to configure the session. Please try to submit again.", 0, 0, true, false)
			} else {
				//r.DrawWidgets()
				r.closePage("settings")
			}
		}).
		AddButton("Cancel", func() { r.closePage("settings") }).
		SetCancelFunc(func() { r.closePage("settings") })
	settings.SetBorder(false)
	return settings
}

func (r *Render) getVersion() *tview.Flex {
	view := tview.NewFlex()
	statusVersionView := tview.NewTextView()
	statusVersionView.SetText(fmt.Sprintf("Transmission %s", r.View.statusView.Version)).SetBackgroundColor(StatusColor)

	view.SetBorder(false)
	view.AddItem(statusVersionView, 0, 5, false)
	return view
}

func (r *Render) getHelpWidget() *tview.Form {
	return tview.NewForm().AddTextView("", "Main Page", 0, 2, false, false).
		AddTextView("Mouse", "Mouse Movement and Click Supported", 0, 1, false, false).
		AddTextView("ctrl + q", "Exit", 0, 1, false, false).
		AddTextView("ctrl + p", "Preferences", 0, 1, false, false).
		AddTextView("Enter", "Switch to Torrent Detail Section", 0, 1, false, false).
		AddTextView("E", "(shift + E) Edit Per-Torrent Settings, e.g. Speed Limits, Seed Ratio and Priority", 0, 1, false, false).
		AddTextView("O", "(shift + O) Add New Torrents", 0, 1, false, false).
		AddTextView("D", "(shift + D) Delete Torrents", 0, 1, false, false).
		AddTextView("R", "(shift + R) Start or Resume Torrents", 0, 1, false, false).
		AddTextView("S", "(shift + S) Stop Torrents", 0, 1, false, false).
		AddTextView("V", "(shift + V) Verify Torrent Downloaded Files", 0, 1, false, false).
		AddTextView("A", "(shift + A) Force Announce Torrents to Trackers", 0, 1, false, false).
		AddTextView("Escape", "Go Back", 0, 1, false, false).
		AddTextView("Enter", "Confirm/Toggle Input Values", 0, 1, false, false).
		AddTextView("Tab", "Switch to Next Selection", 0, 1, false, false).
		AddButton("Go Back", func() { r.closePage("help") }).SetCancelFunc(func() { r.closePage("help") })
}
