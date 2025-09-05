package trsense

import (
	"fmt"
	"time"

	"github.com/hekmon/transmissionrpc/v3"
)

type TorrentTable struct {
	Items []TorrentTableItem
}

type TorrentTableItem struct {
	ID                int64
	Name              string
	SiteName          string
	RateDownload      string
	RateUpload        string
	PercentDone       string
	BandwidthPriority string
	UploadRatio       string
	Downloaded        string
	Uploaded          string
	PeersConnected    int64
	Status            string
	TotalSize         string
	DetailLink        string
	Domain            string
}

type TorrentDetail struct {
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
	Files            []*TorrentFileDetail
	HashString       string
	IsFinished       bool
	IsPrivate        bool
	Peers            []*PeerDetail
	Status           string
	Trackers         []*TrackerDetail
	TorrentFile      string
	UploadRatio      string
	Downloaded       string
	Uploaded         string
	TotalSize        string
}

type TorrentFileDetail struct {
}

type PeerDetail struct {
	Address      string
	ClientName   string
	Port         int64
	RateDownload string
	RateUpload   string
	PercentDone  string
	Status       string
	Country      string
}

type TrackerDetail struct {
	Announce              string
	Host                  string
	ID                    int64
	SiteName              string
	LastAnnouncePeerCount int64
	SeederCount           int64
	LeecherCount          int64
	LastAnnounceRessult   string
	LastAnnounceTime      string
	LastAnnounceStatus    string
	LastScrapeTime        string
	LastScrapeStatus      string
	ScrapeState           string
	Tier                  int64
	IsBackup              bool
}

func GetTorrentTable(torrents []transmissionrpc.Torrent) *TorrentTable {
	items := []TorrentTableItem{}

	for _, t := range torrents {
		item := TorrentTableItem{
			ID:                *t.ID,
			Name:              *t.Name,
			RateDownload:      byteToDisplay(*t.RateDownload),
			RateUpload:        byteToDisplay(*t.RateUpload),
			PercentDone:       percentToDisplay(t.PercentComplete, t.PercentDone),
			BandwidthPriority: priorityToDisplay(t.BandwidthPriority),
			UploadRatio:       ratioToDisplay(t.UploadRatio),
			Downloaded:        byteToDisplay(*t.DownloadedEver),
			Uploaded:          byteToDisplay(*t.UploadedEver),
			PeersConnected:    *t.PeersConnected,
			Status:            statusToDisplay(t.Status),
			TotalSize:         t.TotalSize.GetHumanSizeRepresentation(),
			DetailLink:        getTorrentDetailLink(t.ID),
		}
		if len(t.Trackers) > 0 {
			item.SiteName = t.Trackers[0].SiteName
		}
		items = append(items, item)
	}

	return &TorrentTable{Items: items}
}

func getTorrentDetailLink(id *int64) string {
	if id == nil {
		return "/"
	}
	return fmt.Sprintf("/torrent/%d", *id)
}

func GetTorrentDetail(t transmissionrpc.Torrent, geoClient *GeoIPClient) *TorrentDetail {
	detail := &TorrentDetail{
		ID:          *t.ID,
		Name:        *t.Name,
		HashString:  *t.HashString,
		AddedDate:   (*t.AddedDate).Format(time.RFC1123),
		DoneDate:    (*t.DoneDate).Format(time.RFC1123),
		Status:      statusToDisplay(t.Status),
		TotalSize:   t.TotalSize.GetHumanSizeRepresentation(),
		UploadRatio: ratioToDisplay(t.UploadRatio),
		Uploaded:    byteToDisplay(*t.UploadedEver),
		DownloadDir: *t.DownloadDir,
		Error:       torrentErrorToDisplay(t.Error, t.ErrorString),
	}

	peers := []*PeerDetail{}
	for _, p := range t.Peers {
		peerDetail := &PeerDetail{
			Address:      p.Address,
			ClientName:   p.ClientName,
			Port:         p.Port,
			RateDownload: byteToDisplay(p.RateToClient),
			RateUpload:   byteToDisplay(p.RateToPeer),
		}
		location := geoClient.getGeoLocation(p.Address)
		peerDetail.Country = location.Country
		peers = append(peers, peerDetail)
	}

	detail.Peers = peers

	trackers := []*TrackerDetail{}
	for _, t := range t.TrackerStats {
		trackerDetail := &TrackerDetail{
			Announce:           t.Announce,
			Host:               t.Host,
			ID:                 t.ID,
			SiteName:           t.SiteName,
			Tier:               t.Tier,
			IsBackup:           t.IsBackup,
			SeederCount:        t.SeederCount,
			LeecherCount:       t.LeecherCount,
			LastAnnounceTime:   t.LastAnnounceStartTime.Format(time.Kitchen),
			LastScrapeTime:     t.LastScrapeTime.Format(time.Kitchen),
			LastAnnounceStatus: trackerStatusToDisplay(t.LastAnnounceResult, t.LastAnnounceSucceeded, t.LastAnnounceTimedOut),
			LastScrapeStatus:   trackerStatusToDisplay(t.LastScrapeResult, t.LastScrapeSucceeded, t.LastScrapeTimedOut),
		}
		trackers = append(trackers, trackerDetail)
	}
	detail.Trackers = trackers

	return detail
}
