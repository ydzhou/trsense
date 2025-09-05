package trsense

import (
	"context"
	"fmt"
	"net/url"

	"github.com/hekmon/transmissionrpc/v3"
	"github.com/sirupsen/logrus"
)

type Client struct {
	HostIP   string
	HostPort string
	client   *transmissionrpc.Client
	log      *logrus.Logger
}

func (c *Client) Setup() {
	endpoint, err := url.Parse(fmt.Sprintf("http://%s:%s/transmission/rpc", c.HostIP, c.HostPort))
	if err != nil {
		c.log.Fatalf("failed to setup client: %v", err)
	}
	c.client, err = transmissionrpc.New(endpoint, nil)
	if err != nil {
		c.log.Fatalf("failed to setup client: %v:", err)
	}
}

func (c *Client) GetAllTorrents(ctx context.Context) []transmissionrpc.Torrent {
	torrents, err := c.client.TorrentGetAll(ctx)
	if err != nil {
		c.log.Errorf("failed to get all torrents: %v", err)
	}
	return torrents
}

func (c *Client) GetTorrents(ids []int64, ctx context.Context) []transmissionrpc.Torrent {
	torrents, err := c.client.TorrentGetAllFor(ctx, ids)
	if err != nil {
		c.log.Errorf("failed to get torrent: %v", err)
	}
	return torrents
}
