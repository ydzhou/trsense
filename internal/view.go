package trsense

import (
	"fmt"
	"slices"
	"strings"
	"time"
)

type View struct {
	allTorrentView      *AllTorrentView
	settingView         *AllTorrentSettingView
	statusView          *AllTorrentStatusView
	sideView            *AllTorrentSideView
	torrentViewMap      map[int64]*TorrentView
	allTorrentIDs       []int64
	selectedTorrentIDMap map[int64]bool
	torrentFilterConfig TorrentFilterConfig
	torrentSortConfig   TorrentSortConfig
}

type TorrentFilterConfig struct {
	Mode    TorrentFilterMode
	Keyword string
}

type TorrentFilterMode int

const (
	TorrentFilterModeAll = iota
	TorrentFilterModeDownload
	TorrentFilterModeUpload
	TorrentFilterModeSeed
	TorrentFilterModeStopped
	TorrentFilterModeError
	TorrentFilterModeName
	TorrentFilterModeSite
	TorrentFilterModeLabel
)

type TorrentSortConfig struct {
	Mode     TorrentSortMode
	Reversed bool
}

type TorrentSortMode int

const (
	TorrentSortModeID = iota
	TorrentSortModeName
	TorrentSortModeRateDownload
	TorrentSortModeRateUpload
	TorrentSortModeSize
	TorrentSortModeProgress
	TorrentSortModeUploadRatio
	TorrentSortModeAddedDate
	TorrentSortModeSite
	TorrentSortModeLabel
)

type AllTorrentSettingView struct {
	DownloadDir string
}

type AllTorrentStatusView struct {
	TotalNum           int
	TotalActive        int
	TotalPaused        int
	TotalRateUpload    string
	TotalRateDownload  string
	TotalDownloaded    string
	TotalUploaded      string
	TotalDownloadLimit string
	TotalUploadLimit   string
	DownloadLimited bool
	UploadLimited bool
	Version            string
}

type AllTorrentSideView struct {
	TotalNum      int
	TotalSeed     int
	TotalUpload   int
	TotalDownload int
	TotalStopped  int
	TotalError    int
	Labels        []string
	LabelCount    map[string]int
	Sites         []string
	SiteCount     map[string]int
}

type AllTorrentView struct {
	Items map[int64]TorrentItem
}

type TorrentItem struct {
	ID              int64
	SiteName        string
	Peers           string
	Seeders         string
	RateDownload    string
	RateUpload      string
	UploadRatio     string
	Progress        string
	GraphicProgress string
	Size            string
	Name            string
	HasError        bool
	Status          TorrentStatus
	StatusIcon      string
	AddedDate       string
	Labels          string
}

type TorrentView struct {
	ID               int64
	Name             string
	ActivityDate     string
	AddedDate        string
	Comment          string
	Creator          string
	DateCreated      string
	DesiredAvailable string
	DoneDate         string
	DownloadDir      string
	Error            string
	HasError         bool
	Files            []*FileDetail
	HashString       string
	IsFinished       bool
	IsPrivate        bool
	Progress         string
	Status           TorrentStatus
	Peers            []*PeerDetail
	Trackers         []*TrackerDetail
	TorrentFile      string
	UploadRatio      string
	Downloaded       string
	Uploaded         string
	Size             string
	Labels           []string
}

type PeerDetail struct {
	Address      string
	ClientName   string
	Port         string
	RateDownload string
	RateUpload   string
	Progress     string
	Status       string
	Country      string
}

type TrackerDetail struct {
	Announce              string
	Host                  string
	ID                    string
	SiteName              string
	LastAnnouncePeerCount string
	SeederCount           int64
	LeecherCount          int64
	LastAnnounceRessult   string
	LastAnnounceTime      string
	LastAnnounceStatus    string
	LastScrapeTime        string
	LastScrapeStatus      string
	ScrapeState           string
}

type FileDetail struct {
	ID       int64
	Name     string
	Paths    []string
	Size     string
	Progress string
	Wanted   bool
}

func (d *Datastore) SyncView() {
	d.Lock.Lock()
	d.GetAllTorrentView()
	d.GetSettingView()
	d.GetStatusView()
	d.GetSideView()
	d.GetTorrentDetailViews()
	d.FilterAllTorrents()
	d.SortAllTorrents()
	d.Lock.Unlock()
}

func (d *Datastore) FindTorrent(keyword string) {
	ids := []int64{}
	for _, t := range d.Torrents {
		if strings.Contains(strings.ToLower(t.Name), strings.ToLower(keyword)) {
			ids = append(ids, t.ID)
		}
	}
	d.View.allTorrentIDs = ids
}

func (d *Datastore) FilterAllTorrents() {
	ids := []int64{}
	for _, t := range d.Torrents {
		if d.View.torrentFilterConfig.Mode == TorrentFilterModeAll {
			ids = append(ids, t.ID)
		} else if d.View.torrentFilterConfig.Mode == TorrentFilterModeDownload && t.Status == TorrentStatusDownload {
			ids = append(ids, t.ID)
		} else if d.View.torrentFilterConfig.Mode == TorrentFilterModeUpload && t.Status == TorrentStatusSeed && t.RateUpload > 0 {
			ids = append(ids, t.ID)
		} else if d.View.torrentFilterConfig.Mode == TorrentFilterModeSeed && t.Status == TorrentStatusSeed {
			ids = append(ids, t.ID)
		} else if d.View.torrentFilterConfig.Mode == TorrentFilterModeStopped && t.Status == TorrentStatusStopped {
			ids = append(ids, t.ID)
		} else if d.View.torrentFilterConfig.Mode == TorrentFilterModeError && t.HasError {
			ids = append(ids, t.ID)
		} else if d.View.torrentFilterConfig.Mode == TorrentFilterModeSite && d.View.torrentFilterConfig.Keyword == t.SiteName {
			ids = append(ids, t.ID)
		} else if d.View.torrentFilterConfig.Mode == TorrentFilterModeLabel && slices.Contains(t.Labels, d.View.torrentFilterConfig.Keyword) {
			ids = append(ids, t.ID)
		} else if d.View.torrentFilterConfig.Mode == TorrentFilterModeName && strings.Contains(strings.ToLower(t.Name), strings.ToLower(d.View.torrentFilterConfig.Keyword)) {
			ids = append(ids, t.ID)
		}
	}
	d.View.allTorrentIDs = ids
}

func (d *Datastore) SortAllTorrents() {
	switch d.View.torrentSortConfig.Mode {
	case TorrentSortModeID:
		slices.SortFunc(d.View.allTorrentIDs, func(i, j int64) int {
			return int(i - j)
		})
	case TorrentSortModeSite:
		slices.SortFunc(d.View.allTorrentIDs, func(i, j int64) int {
			compare := strings.Compare(d.Torrents[j].SiteName, d.Torrents[i].SiteName)
			if compare == 0 {
				return int(i - j)
			}
			return compare

		})
	case TorrentSortModeRateDownload:
		slices.SortFunc(d.View.allTorrentIDs, func(i, j int64) int {
			if d.Torrents[i].RateDownload.Kbit() == d.Torrents[j].RateDownload.Kbit() {
				return int(i - j)
			} else if d.Torrents[i].RateDownload.Kbit() < d.Torrents[j].RateDownload.Kbit() {
				return 1
			}
			return -1
		})
	case TorrentSortModeRateUpload:
		slices.SortFunc(d.View.allTorrentIDs, func(i, j int64) int {
			if d.Torrents[i].RateUpload.Kbit() == d.Torrents[j].RateUpload.Kbit() {
				return int(i - j)
			} else if d.Torrents[i].RateUpload.Kbit() < d.Torrents[j].RateUpload.Kbit() {
				return 1
			}
			return -1
		})
	case TorrentSortModeUploadRatio:
		slices.SortFunc(d.View.allTorrentIDs, func(i, j int64) int {
			if d.Torrents[i].UploadRatio == d.Torrents[j].UploadRatio {
				return int(i - j)
			} else if d.Torrents[i].UploadRatio < d.Torrents[j].UploadRatio {
				return 1
			}
			return -1
		})
	case TorrentSortModeSize:
		slices.SortFunc(d.View.allTorrentIDs, func(i, j int64) int {
			if d.Torrents[i].Size.KB() == d.Torrents[j].Size.KB() {
				return int(i - j)
			} else if d.Torrents[i].Size.KB() < d.Torrents[j].Size.KB() {
				return 1
			}
			return -1
		})
	case TorrentSortModeProgress:
		slices.SortFunc(d.View.allTorrentIDs, func(i, j int64) int {
			if d.Torrents[i].Progress == d.Torrents[j].Progress {
				return int(i - j)
			} else if d.Torrents[i].Progress < d.Torrents[j].Progress {
				return -1
			}
			return 1
		})
	case TorrentSortModeName:
		slices.SortFunc(d.View.allTorrentIDs, func(i, j int64) int {
			compare := strings.Compare(d.Torrents[j].Name, d.Torrents[i].Name)
			if compare == 0 {
				return int(j - i)
			} else {
				return compare
			}
		})
	case TorrentSortModeAddedDate:
		slices.SortFunc(d.View.allTorrentIDs, func(i, j int64) int {
			compare := d.Torrents[j].AddedDate.Compare(d.Torrents[i].AddedDate)
			if compare == 0 {
				return int(i - j)
			} else {
				return compare
			}
		})
	case TorrentSortModeLabel:
		slices.SortFunc(d.View.allTorrentIDs, func(i, j int64) int {
			label1 := strings.Join(d.Torrents[j].Labels, ",")
			label2 := strings.Join(d.Torrents[i].Labels, ",")
			compare := strings.Compare(label1, label2)
			if compare == 0 {
				return int(j - i)
			} else {
				return compare
			}
		})
	}
	if d.View.torrentSortConfig.Reversed {
		slices.Reverse(d.View.allTorrentIDs)
	}
}

func (d *Datastore) GetAllTorrentView() {
	items := map[int64]TorrentItem{}

	for _, t := range d.Torrents {
		item := TorrentItem{
			ID:              t.ID,
			SiteName:        t.SiteName,
			RateDownload:    getBitDisplayValue(t.RateDownload),
			RateUpload:      getBitDisplayValue(t.RateUpload),
			UploadRatio:     getRatioDisplayValue(t.UploadRatio),
			Size:            getByteDisplayValue(t.Size),
			Progress:        getTorrentProgressDisplayValue(t.Progress),
			GraphicProgress: getTorrentProgressDisplayGraphicValue(t.Progress, DefaultProgressBarWidth),
			Name:            t.Name,
			HasError:        t.HasError,
			Status:          t.Status,
			StatusIcon:      getTorrentStatusIcon(t),
			AddedDate:       getDatetimeDisplayValue(t.AddedDate),
			Labels:          strings.Join(t.Labels, ","),
		}
		if t.IsPrivate && len(t.Trackers) > 0 {
			item.SiteName = t.Trackers[0].SiteName
		}
		items[t.ID] = item
	}

	d.View.allTorrentView = &AllTorrentView{Items: items}
}

func (d *Datastore) GetSettingView() {
	setting := &AllTorrentSettingView{
		DownloadDir: d.Session.DownloadDir,
	}
	d.View.settingView = setting
}

func (d *Datastore) GetStatusView() {
	downloadLimit := ""
	if d.Session.DownloadLimited {
		downloadLimit = getBitDisplayValue(d.Session.DownloadLimit)
	}
	uploadLimit := ""
	if d.Session.UploadLimited {
		uploadLimit = getBitDisplayValue(d.Session.UploadLimit)
	}
	status := &AllTorrentStatusView{
		TotalNum:           int(d.SessionStats.TorrentCount),
		TotalActive:        int(d.SessionStats.ActiveTorrentCount),
		TotalPaused:        int(d.SessionStats.PausedTorrentCount),
		TotalRateDownload:  getBitDisplayValue(d.SessionStats.DownloadSpeed),
		TotalRateUpload:    getBitDisplayValue(d.SessionStats.UploadSpeed),
		TotalDownloaded:    getByteDisplayValue(d.SessionStats.Downloaded),
		TotalUploaded:      getByteDisplayValue(d.SessionStats.Uploaded),
		TotalDownloadLimit: downloadLimit,
		TotalUploadLimit:   uploadLimit,
		DownloadLimited: d.Session.DownloadLimited,
		UploadLimited: d.Session.UploadLimited,
		Version:            d.Session.Version,
	}
	d.View.statusView = status
}

func (d *Datastore) GetSideView() {
	side := &AllTorrentSideView{
		TotalNum:   int(d.SessionStats.TorrentCount),
		Sites:      []string{},
		SiteCount:  map[string]int{},
		Labels:     []string{},
		LabelCount: map[string]int{},
	}
	for _, t := range d.Torrents {
		switch t.Status {
		case TorrentStatusDownload:
			side.TotalDownload += 1
		case TorrentStatusSeed:
			side.TotalSeed += 1
			if t.RateUpload > 0 {
				side.TotalUpload += 1
			}
		case TorrentStatusStopped:
			side.TotalStopped += 1
		}
		if t.HasError {
			side.TotalError += 1
		}
		if _, ok := side.SiteCount[t.SiteName]; !ok {
			side.SiteCount[t.SiteName] = 0
			side.Sites = append(side.Sites, t.SiteName)
		}
		side.SiteCount[t.SiteName] += 1
		for _, label := range t.Labels {
			if _, ok := side.LabelCount[label]; !ok {
				side.LabelCount[label] = 0
				side.Labels = append(side.Labels, label)
			}
			side.LabelCount[label] += 1
		}
	}
	slices.Sort(side.Sites)
	slices.Sort(side.Labels)
	d.View.sideView = side
}

func (d *Datastore) GetTorrentDetailViews() {
	detailMap := map[int64]*TorrentView{}

	for _, t := range d.Torrents {
		doneData := (t.DoneDate).Format(time.RFC1123)
		if t.Progress < 100 {
			doneData = "In Progress"
		}
		detail := &TorrentView{
			ID:          t.ID,
			Name:        t.Name,
			HashString:  t.Hash,
			Progress:    fmt.Sprintf("%d%%", t.Progress),
			AddedDate:   (t.AddedDate).Format(time.RFC1123),
			DoneDate:    doneData,
			Size:        getByteDisplayValue(t.Size),
			UploadRatio: getRatioDisplayValue(t.UploadRatio),
			Uploaded:    getByteDisplayValue(t.Uploaded),
			DownloadDir: t.DownloadDir,
			Status:      t.Status,
			Error:       t.Error,
			Labels:      t.Labels,
		}

		peers := []*PeerDetail{}
		for _, p := range t.Peers {
			peerDetail := &PeerDetail{
				Address:      p.Address,
				ClientName:   p.ClientName,
				Port:         fmt.Sprintf("%d", p.Port),
				RateDownload: getBitDisplayValue(p.RateDownload),
				RateUpload:   getBitDisplayValue(p.RateUpload),
				Progress:     fmt.Sprintf("%d%%", p.Progress),
				Country:      p.Country,
			}
			peers = append(peers, peerDetail)
		}

		detail.Peers = peers

		trackers := []*TrackerDetail{}
		for _, t := range t.Trackers {
			trackerDetail := &TrackerDetail{
				Announce:           t.Announce,
				Host:               t.Host,
				SiteName:           t.SiteName,
				SeederCount:        t.SeederCount,
				LeecherCount:       t.LeecherCount,
				LastAnnounceTime:   t.LastAnnounceTime.Format(time.Kitchen),
				LastScrapeTime:     t.LastScrapeTime.Format(time.Kitchen),
				LastAnnounceStatus: getTrackerStatusDisplayValue(t.LastAnnounceStatus),
				LastScrapeStatus:   getTrackerStatusDisplayValue(t.LastScrapeStatus),
			}
			trackers = append(trackers, trackerDetail)
		}
		detail.Trackers = trackers

		files := []*FileDetail{}
		for _, f := range t.Files {
			percentDone := float64(f.ByteCompleted.Byte() / f.Length.Byte())
			fileDetail := &FileDetail{
				ID:       f.ID,
				Name:     f.Name,
				Paths:    strings.Split(f.Name, "/"),
				Size:     f.Length.GetHumanSizeRepresentation(),
				Progress: fmt.Sprintf("%d%%", getTorrentProgress(&percentDone, nil)),
				Wanted:   f.Wanted,
			}
			files = append(files, fileDetail)
		}
		detail.Files = files

		detailMap[t.ID] = detail
	}

	d.View.torrentViewMap = detailMap
}
