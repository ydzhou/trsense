package trsense

import (
	"context"
	"encoding/base64"
	"fmt"
	"net/url"
	"os"
	"strings"

	"github.com/hekmon/transmissionrpc/v3"
	"github.com/sirupsen/logrus"
)

type Client struct {
	HostIP   string
	HostPort string
	client   *transmissionrpc.Client
	log      *logrus.Logger
	ctx      context.Context
}

func (c *Client) Setup() {
	c.ctx = context.Background()
	endpoint, err := url.Parse(fmt.Sprintf("http://%s:%s/transmission/rpc", c.HostIP, c.HostPort))
	if err != nil {
		c.log.Fatalf("failed to setup client: %v", err)
	}
	c.client, err = transmissionrpc.New(endpoint, nil)
	if err != nil {
		c.log.Fatalf("failed to setup client: %v:", err)
	}
	c.log.Infof("connected to server at %s:%s", c.HostIP, c.HostPort)
}

func (c *Client) GetSessionStats() *transmissionrpc.SessionStats {
	stats, err := c.client.SessionStats(c.ctx)
	if err != nil {
		c.log.Errorf("failed to get session stats: %v", err)
		return nil
	}
	return &stats
}

func (c *Client) GetSession() *transmissionrpc.SessionArguments {
	args, err := c.client.SessionArgumentsGetAll(c.ctx)
	if err != nil {
		c.log.Errorf("failed to get session arguments: %v", err)
		return nil
	}
	return &args
}

func (c *Client) SetSession(
	downloadDir string,
	altDownLimit int64,
	altUpLimit int64,
	altRateEnabled bool,
	downloadLimit int64,
	downloadLimited bool,
	uploadLimit int64,
	uploadLimited bool,
	DHTEnabled bool,
	PEXEnabled bool,
	LPDEnabled bool,
	UTPEnabled bool,
) bool {
	payload := transmissionrpc.SessionArguments{
		DownloadDir:           &downloadDir,
		AltSpeedDown:          &altDownLimit,
		AltSpeedUp:            &altUpLimit,
		AltSpeedEnabled:       &altRateEnabled,
		SpeedLimitDown:        &downloadLimit,
		SpeedLimitDownEnabled: &downloadLimited,
		SpeedLimitUp:          &uploadLimit,
		SpeedLimitUpEnabled:   &uploadLimited,
		DHTEnabled:            &DHTEnabled,
		PEXEnabled:            &PEXEnabled,
		LPDEnabled:            &LPDEnabled,
		UTPEnabled:            &UTPEnabled,
	}
	err := c.client.SessionArgumentsSet(c.ctx, payload)
	if err != nil {
		c.log.Errorf("failed to set session arguments: %v", err)
		return false
	}
	return true
}

func (c *Client) GetAllTorrents() []transmissionrpc.Torrent {
	torrents, err := c.client.TorrentGetAll(c.ctx)
	if err != nil {
		c.log.Errorf("failed to get all torrents: %v", err)
		return nil
	}
	return torrents
}

func (c *Client) AddTorrents(path string, downloadDir string, paused bool, priority int64, labels []string) bool {
	c.log.Debugf("client add torrents:%s; %s; %t", path, downloadDir, paused)
	paths := strings.Split(path, "\n")

	for _, p := range paths {
		p := strings.TrimSpace(p)
		if len(p) == 0 {
			continue
		}
		if ok := c.AddTorrent(p, downloadDir, paused, priority, labels); !ok {
			return false
		}
	}
	return true
}

func (c *Client) AddTorrent(path string, downloadDir string, paused bool, priority int64, labels []string) bool {
	c.log.Debugf("client add torrent:%s; %s; %t", path, downloadDir, paused)
	payload := transmissionrpc.TorrentAddPayload{
		DownloadDir:       &downloadDir,
		Paused:            &paused,
		BandwidthPriority: &priority,
		Labels:            labels,
	}

	torrentContent, err := os.ReadFile(path)
	if err != nil {
		c.log.Errorf("failed to open torrent file: %v", err)
		return false
	} else {
		encode := base64.StdEncoding.EncodeToString(torrentContent)
		payload.MetaInfo = &encode
	}

	t, err := c.client.TorrentAdd(c.ctx, payload)
	if err != nil {
		c.log.Errorf("failed to add torrent: %v", err)
		return false
	}
	c.log.Debugf("added torrent %d, %s", *t.ID, *t.Name)
	return true
}

func (c *Client) DeleteTorrent(ids []int64, deleteLocalData bool) bool {
	if len(ids) < 1 {
		return true
	}
	c.log.Debugf("client delete torrent: %d", ids)
	payload := transmissionrpc.TorrentRemovePayload{
		IDs:             ids,
		DeleteLocalData: deleteLocalData,
	}
	err := c.client.TorrentRemove(c.ctx, payload)
	if err != nil {
		c.log.Errorf("failed to delete torrents: %v", err)
		return false
	}
	return true
}

func (c *Client) EditTorrent(
	ids []int64,
	priority int64,
	labels []string,
	downloadLimit int64,
	downloadLimited bool,
	uploadLimit int64,
	uploadLimited bool,
	seedRatioLimit float64,
	seedRatioMode int64,
) bool {
	payload := transmissionrpc.TorrentSetPayload{
		IDs:               ids,
		BandwidthPriority: &priority,
		Labels:            labels,
		DownloadLimit:     &downloadLimit,
		DownloadLimited:   &downloadLimited,
		UploadLimit:       &uploadLimit,
		UploadLimited:     &uploadLimited,
		SeedRatioLimit:    &seedRatioLimit,
		SeedIdleMode:      &seedRatioMode,
	}
	c.log.Debugf("client edit torrent down limit %d (%t); up limit %d (%t)", *payload.DownloadLimit, *payload.DownloadLimited, *payload.UploadLimit, *payload.UploadLimited)
	err := c.client.TorrentSet(c.ctx, payload)
	if err != nil {
		c.log.Errorf("failed to edit torrent: %v", err)
		return false
	}
	return true
}

func (c *Client) StartTorrents(ids []int64) error {
	err := c.client.TorrentStartIDs(c.ctx, ids)
	if err != nil {
		c.log.Errorf("failed to start torrents: %v", err)
		return err
	}
	return nil
}

func (c *Client) StopTorrents(ids []int64) error {
	err := c.client.TorrentStopIDs(c.ctx, ids)
	if err != nil {
		c.log.Errorf("failed to stop torrents: %v", err)
		return err
	}
	return nil
}

func (c *Client) VerifyTorrents(ids []int64) error {
	err := c.client.TorrentVerifyIDs(c.ctx, ids)
	if err != nil {
		c.log.Errorf("failed to verify torrents: %v", err)
		return err
	}
	return nil
}

func (c *Client) ReannouceTorrents(ids []int64) error {
	err := c.client.TorrentReannounceIDs(c.ctx, ids)
	if err != nil {
		c.log.Errorf("failed to reannouce torrents: %v", err)
		return err
	}
	return nil
}

func (c *Client) SelectTorrentFiles(id int64, selected []int64, unselected []int64) bool {
	payload := transmissionrpc.TorrentSetPayload{
		IDs:           []int64{id},
		FilesWanted:   selected,
		FilesUnwanted: unselected,
	}
	c.log.Debugf("select torrent file with idx: %v, %v", selected, unselected)
	err := c.client.TorrentSet(c.ctx, payload)
	if err != nil {
		c.log.Errorf("failed to update selected files to download: %v", err)
		return false
	}
	return true
}
