package trsense

import (
	"context"
	"fmt"
	"github.com/sirupsen/logrus"
	"html/template"
	"net/http"
	"os"
	"strconv"
	"strings"
)

const defaultHostPort = "9090"

type Trsense struct {
	client      *Client
	geoIPClient *GeoIPClient
	log         *logrus.Logger
	ctx         context.Context
}

func (s *Trsense) Setup() {
	s.log = &logrus.Logger{}
	if logFile, err := os.OpenFile("./trsense.log", os.O_WRONLY|os.O_CREATE|os.O_APPEND, 0666); err == nil {
		s.log.Out = logFile
	} else {
		s.log.Warnf("failed to setup log file: %v", err)
	}

	s.client = &Client{
		HostIP:   "192.168.1.9",
		HostPort: "9091",
		log:      s.log,
	}

	s.client.Setup()
	s.geoIPClient = &GeoIPClient{}
	s.geoIPClient.setup()
	s.ctx = context.Background()
}

func (s *Trsense) Run() {

	s.Setup()
	defer s.geoIPClient.close()

	http.HandleFunc("/", s.GetHomepage)

	http.HandleFunc("/torrent/", s.GetTorrentDetail)

	s.log.Infof("starting trsense at port %s", defaultHostPort)

	if err := http.ListenAndServe(fmt.Sprintf(":%s", defaultHostPort), nil); err != nil {
		s.log.Fatalf("failed to start the server: %v", err)
	}
}

func (s *Trsense) GetHomepage(w http.ResponseWriter, r *http.Request) {
	torrents := s.client.GetAllTorrents(s.ctx)

	table := GetTorrentTable(torrents)

	tmpl, err := template.ParseFiles("./static/index.html")
	if err != nil {
		s.log.Errorf("failed to parse template: %v", err)
		return
	}
	err = tmpl.Execute(w, table)
	if err != nil {
		s.log.Errorf("failed to apply template: %v", err)
	}
}

func (s *Trsense) GetTorrentDetail(w http.ResponseWriter, r *http.Request) {
	url := r.URL.Path
	urlData := strings.Split(url, "/")
	if len(urlData) < 3 {
		s.log.Errorf("failed to parse torrent detail url: %s", url)
		return
	}

	id, err := strconv.ParseInt(urlData[2], 0, 64)
	if err != nil {
		s.log.Errorf("failed to parse torrent id: %v", err)
		return
	}

	ids := []int64{id}
	torrents := s.client.GetTorrents(ids, s.ctx)

	if len(torrents) < 1 {
		s.log.Errorf("failed to get torrent: %v", err)
		return
	}

	detail := GetTorrentDetail(torrents[0], s.geoIPClient)

	tmpl, err := template.ParseFiles("./static/torrent.html")
	if err != nil {
		s.log.Errorf("failed to parse template: %v", err)
		return
	}
	err = tmpl.Execute(w, detail)
	if err != nil {
		s.log.Errorf("failed to apply template: %v", err)
	}
}
