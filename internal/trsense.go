package trsense

import (
	"os"
	"runtime"

	"github.com/rivo/tview"
	"github.com/sirupsen/logrus"
)

type Trsense struct {
	App    *tview.Application
	Data   *Datastore
	View   *View
	Render *Render
	Log    *logrus.Logger
}

func (s *Trsense) Setup() {
	s.Log = logrus.New()
	switch runtime.GOOS {
	case "linux":
		if logFile, err := os.OpenFile(DefaultLogFilePath, os.O_WRONLY|os.O_CREATE|os.O_APPEND, 0666); err == nil {
			s.Log.SetOutput(logFile)
		} else {
			s.Log.Errorf("failed to create log file. set output to stderr: %v", err)
			s.Log.SetOutput(os.Stderr)
		}
	}
	s.Log.SetLevel(logrus.DebugLevel)

	s.View = &View{
		torrentFilterConfig: TorrentFilterConfig{Mode: TorrentFilterModeAll},
		torrentSortConfig:   TorrentSortConfig{Mode: TorrentSortModeAddedDate, Reversed: false},
		selectedTorrentIDMap: map[int64]bool{},
	}

	s.Data = &Datastore{}
	s.Data.Setup(s.View, s.Log)

	s.App = tview.NewApplication()

	s.Render = &Render{
		App:  s.App,
		View: s.View,
		Data: s.Data,
		Log:  s.Log,
	}
}

func (s *Trsense) Run() {

	s.Setup()
	defer s.Data.GeoIPClient.close()

	s.Log.Info("start application...")
	s.Data.SyncView()
	s.Render.Setup()

	go s.Sync()

	s.Render.Render()
}

func (s *Trsense) Sync() {
	for {
		s.Render.RedrawWidgets()
	}
}
