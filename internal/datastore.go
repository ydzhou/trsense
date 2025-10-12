package trsense

import (
	"sync"
	"time"

	"github.com/hekmon/cunits/v2"
	"github.com/hekmon/transmissionrpc/v3"
	"github.com/sirupsen/logrus"
)

type Datastore struct {
	DataChan     chan Data
	NowChan      chan bool
	ExitChan     chan bool
	Torrents     map[int64]Torrent
	Session      Session
	SessionStats SessionStats
	Connected    bool
	View         *View
	Client       *Client
	GeoIPClient  *GeoIPClient
	Lock sync.Mutex
	Log          *logrus.Logger
}

type Data struct {
	Torrents     map[int64]Torrent
	Session      Session
	SessionStats SessionStats
}

type Torrent struct {
	ID                int64
	Hash              string
	Name              string
	SiteName          string
	RateDownload      cunits.Bits
	RateUpload        cunits.Bits
	Progress          int64
	UploadRatio       float64
	Uploaded          cunits.Bits
	Size              cunits.Bits
	IsPrivate         bool
	AddedDate         time.Time
	DoneDate          time.Time
	DownloadDir       string
	Status            TorrentStatus
	IconStatus        string
	Error             string
	HasError          bool
	BandwidthPriority int64
	DownloadLimit     cunits.Bits
	DownloadLimited   bool
	UploadLimit       cunits.Bits
	UploadLimited     bool
	UploadRatioLimit  float64
	UploadRatioMode   TorrentSeedRatioMode
	Labels            []string
	Peers             []Peer
	Trackers          []Tracker
	Files             []File
}

type TorrentStatus int

const (
	TorrentStatusSeed = iota
	TorrentStatusDownload
	TorrentStatusStopped
	TorrentStatusCheck
	TorrentStatusIsolated
	TorrentStatusNA
)

type TorrentSeedRatioMode int

const (
	TorrentSeedRatioModeGlobal = iota
	TorrentSeedRatioModeCustom
	TorrentSeedRatioModeNone
)

type Peer struct {
	Address      string
	Port         int64
	ClientName   string
	RateDownload cunits.Bits
	RateUpload   cunits.Bits
	Progress     int64
	Country      string
	City         string
}

type Tracker struct {
	Announce            string
	Host                string
	SiteName            string
	SeederCount         int64
	LeecherCount        int64
	LastAnnounceRessult string
	LastAnnounceTime    time.Time
	LastAnnounceStatus  TrackerStatus
	LastScrapeTime      time.Time
	LastScrapeStatus    TrackerStatus
}

type TrackerStatus struct {
	IsSuccess bool
	IsTimeout bool
	Result    string
}

type File struct {
	ID            int64
	Name          string
	ByteCompleted cunits.Bits
	Length        cunits.Bits
	Wanted        bool
}

type Session struct {
	AltRateDown     cunits.Bits
	AltRateUp       cunits.Bits
	AltRateEnabled  bool
	DownloadLimit   cunits.Bits
	DownloadLimited bool
	UploadLimit     cunits.Bits
	UploadLimited   bool
	DHTEnabled      bool
	PEXEnabled      bool
	LPDEnabled      bool
	UTPEnabled      bool
	DownloadDir     string
	Version         string
}

type SessionStats struct {
	ActiveTorrentCount int64
	PausedTorrentCount int64
	TorrentCount       int64
	DownloadSpeed      cunits.Bits
	UploadSpeed        cunits.Bits
	Downloaded         cunits.Bits
	Uploaded           cunits.Bits
}

func (d *Datastore) Update() {
	ticker := time.NewTicker(DefaultDataFreshTimeIntervalSeconds * time.Second)
	<-ticker.C
	d.Log.Debug("start updating date periodically")
	d.UpdateView()
	d.Log.Debug("update data periodically")
}

func (d *Datastore) UpdateView() {
	d.UpdateData()
	d.SyncView()
}

func (d *Datastore) UpdateData() {
	torrents := GetTorrents(d.Client, d.GeoIPClient)
	session := GetSession(d.Client)
	sessionStats := GetSessionStats(d.Client)
	d.Lock.Lock()
	d.Log.Debug("Update data lock on")
	if torrents == nil || session == nil || sessionStats == nil {
		d.Connected = false
		d.Log.Error("failed to load data from host. reuse the latest fetched ones")
	} else {
		d.Connected = true
		d.Torrents = torrents
		d.Session = *session
		d.SessionStats = *sessionStats
	}
	d.Lock.Unlock()
	d.Log.Debug("Update data lock off")
}

func (d *Datastore) Setup(view *View, log *logrus.Logger) {
	d.DataChan = make(chan Data)
	d.NowChan = make(chan bool)
	d.ExitChan = make(chan bool)

	d.View = view
	d.Log = log

	d.Client = &Client{
		HostIP:   DefaultHostAddr,
		HostPort: DefaultHostPort,
		log:      d.Log,
	}

	d.Client.Setup()
	d.GeoIPClient = &GeoIPClient{}
	d.GeoIPClient.setup()

	d.UpdateData()
}

func GetTorrents(client *Client, geoIPClient *GeoIPClient) map[int64]Torrent {
	torrents := map[int64]Torrent{}
	torrentData := client.GetAllTorrents()
	if torrentData == nil {
		return nil
	}

	for _, t := range torrentData {
		if !isTorrentValid(t.ID, t.HashString, t.Name) {
			continue
		}

		trackers := GetTrackers(t.TrackerStats)
		peers := GetPeers(t.Peers, geoIPClient)
		files := GetFiles(t.Files, t.FileStats)

		torrent := Torrent{
			ID:                *t.ID,
			Hash:              *t.HashString,
			Name:              *t.Name,
			SiteName:          getTorrentSiteName(*t.IsPrivate, trackers),
			RateDownload:      cunits.Bits(*t.RateDownload),
			RateUpload:        cunits.Bits(*t.RateUpload),
			Progress:          getTorrentProgress(t.PercentDone, t.PercentComplete),
			UploadRatio:       *t.UploadRatio,
			Uploaded:          cunits.ImportInByte(float64(*t.UploadedEver)),
			Size:              cunits.Bits(*t.TotalSize),
			IsPrivate:         (t.IsPrivate != nil) && *t.IsPrivate,
			AddedDate:         *t.AddedDate,
			DoneDate:          *t.DoneDate,
			DownloadDir:       *t.DownloadDir,
			Error:             getTorrentError(t.Error, t.ErrorString),
			HasError:          getTorrentHasError(t.Status, getTorrentError(t.Error, t.ErrorString), trackers),
			BandwidthPriority: *t.BandwidthPriority,
			DownloadLimit:     cunits.ImportInKbit(float64(*t.DownloadLimit)),
			DownloadLimited:   *t.DownloadLimited,
			UploadLimit:       cunits.ImportInKbit(float64(*t.UploadLimit)),
			UploadLimited:     *t.UploadLimited,
			UploadRatioLimit:  *t.SeedRatioLimit,
			UploadRatioMode:   getTorrentSeedMode(t.SeedRatioMode),
			Labels:            t.Labels,
			Status:            getTorrentStatus(t.Status),
			Peers:             peers,
			Trackers:          trackers,
			Files:             files,
		}

		torrents[torrent.ID] = torrent
	}

	return torrents
}

func GetTrackers(trackerData []transmissionrpc.TrackerStats) []Tracker {
	var trackers []Tracker

	for _, t := range trackerData {
		tracker := Tracker{
			Announce:            t.Announce,
			Host:                t.Host,
			SiteName:            t.SiteName,
			SeederCount:         t.SeederCount,
			LeecherCount:        t.LeecherCount,
			LastAnnounceRessult: t.LastAnnounceResult,
			LastAnnounceTime:    t.LastAnnounceTime,
			LastAnnounceStatus:  getTrackerStatus(t.LastAnnounceSucceeded, t.LastAnnounceTimedOut, t.LastAnnounceResult),
			LastScrapeTime:      t.LastScrapeTime,
			LastScrapeStatus:    getTrackerStatus(t.LastScrapeSucceeded, t.LastScrapeTimedOut, t.LastScrapeResult),
		}

		trackers = append(trackers, tracker)
	}

	return trackers
}

func GetPeers(peerData []transmissionrpc.Peer, geoIPClient *GeoIPClient) []Peer {
	var peers []Peer

	for _, p := range peerData {
		peer := Peer{
			Address:      p.Address,
			Port:         p.Port,
			ClientName:   p.ClientName,
			RateDownload: cunits.Bits(p.RateToClient),
			RateUpload:   cunits.Bits(p.RateToPeer),
			Progress:     int64(p.Progress * 100),
			Country:      geoIPClient.getGeoLocation(p.Address).Country,
		}

		peers = append(peers, peer)
	}

	return peers
}

func GetFiles(fileData []transmissionrpc.TorrentFile, fileStatData []transmissionrpc.TorrentFileStat) []File {
	var files []File

	for i, f := range fileData {
		stat := fileStatData[i]
		file := File{
			ID:            int64(i),
			Name:          f.Name,
			ByteCompleted: cunits.ImportInByte(float64(f.BytesCompleted)),
			Length:        cunits.ImportInByte(float64(f.Length)),
			Wanted:        stat.Wanted,
		}
		files = append(files, file)
	}

	return files
}

func GetSession(client *Client) *Session {
	sessionData := client.GetSession()
	if sessionData == nil {
		return nil
	}
	session := &Session{
		AltRateDown:     cunits.ImportInKbit(float64(*sessionData.AltSpeedDown)),
		AltRateUp:       cunits.ImportInKbit(float64(*sessionData.AltSpeedUp)),
		AltRateEnabled:  *sessionData.AltSpeedEnabled,
		DownloadLimit:   cunits.ImportInKbit(float64(*sessionData.SpeedLimitDown)),
		DownloadLimited: *sessionData.SpeedLimitDownEnabled,
		UploadLimit:     cunits.ImportInKbit(float64(*sessionData.SpeedLimitUp)),
		UploadLimited:   *sessionData.SpeedLimitUpEnabled,
		DHTEnabled:      *sessionData.DHTEnabled,
		PEXEnabled:      *sessionData.PEXEnabled,
		LPDEnabled:      *sessionData.LPDEnabled,
		UTPEnabled:      *sessionData.UTPEnabled,
		DownloadDir:     *sessionData.DownloadDir,
		Version:         *sessionData.Version,
	}
	return session
}

func GetSessionStats(client *Client) *SessionStats {
	statData := client.GetSessionStats()
	if statData == nil {
		return nil
	}
	stats := &SessionStats{
		ActiveTorrentCount: statData.ActiveTorrentCount,
		PausedTorrentCount: statData.PausedTorrentCount,
		TorrentCount:       statData.TorrentCount,
		DownloadSpeed:      cunits.Bits(statData.DownloadSpeed),
		UploadSpeed:        cunits.Bits(statData.UploadSpeed),
		Downloaded:         cunits.ImportInByte(statData.CurrentStats.GetDownloaded().Byte()),
		Uploaded:           cunits.ImportInByte(statData.CurrentStats.GetUploaded().Byte()),
	}
	return stats
}
