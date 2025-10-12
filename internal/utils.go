package trsense

import (
	"fmt"
	"strings"
	"time"

	"github.com/hekmon/cunits/v2"
	"github.com/hekmon/transmissionrpc/v3"
)

func getIDStr(id int64) string {
	return fmt.Sprintf("%d", id)
}

func getBitDisplayValue(val cunits.Bits) string {
	if val == 0 {
		return ""
	}
	size := float64(val)
	suffix := "b"
	if val.Gbit() >= 1 {
		size = val.Gibit()
		suffix = "G"
	} else if val.Mbit() >= 1 {
		size = val.Mbit()
		suffix = "M"
	} else if val.Kbit() >= 1 {
		size = val.Kbit()
		suffix = "K"
	}
	return fmt.Sprintf("%.1f %s", size, suffix)
}

func getByteDisplayValue(val cunits.Bits) string {
	if val == 0 {
		return ""
	}
	size := float64(val)
	suffix := "B"
	if val.GB() >= 1 {
		size = val.GB()
		suffix = "G"
	} else if val.MB() >= 1 {
		size = val.MB()
		suffix = "M"
	} else if val.KB() >= 1 {
		size = val.KB()
		suffix = "K"
	}
	return fmt.Sprintf("%.1f %s", size, suffix)
}

func getRatioDisplayValue(ratio float64) string {
	if ratio < 0.01 {
		return ""
	}
	return fmt.Sprintf("%.2f", ratio)
}

func isTorrentValid(id *int64, hash *string, name *string) bool {
	return id != nil && hash != nil && name != nil
}

func getTorrentProgress(percentDone *float64, percentComplete *float64) int64 {
	p := float64(0.00)
	if percentComplete != nil {
		p = *percentComplete
	}
	if percentDone != nil {
		p = *percentDone
	}
	return int64(p * 100)
}

func getTorrentProgressDisplayValue(p int64) string {
	if p == 100 {
		return DoneIcon
	}
	return fmt.Sprintf("%-2d%%%s", p, InProgressIcon)
}

func getTorrentProgressDisplayGraphicValue(p int64, w int64) string {
	done := w * p / 100
	undone := w - done
	return fmt.Sprintf("%s%s", strings.Repeat(ProgressDoneIcon, int(done)), strings.Repeat(ProgressUndoneIcon, int(undone)))
}

func getTorrentSiteName(isPrivate bool, trackers []Tracker) string {
	if !isPrivate || len(trackers) < 1 {
		return ""
	}
	return trackers[0].SiteName
}

func getTorrentError(err *int64, errString *string) string {
	if err == nil || *err < 1 {
		return ""
	}
	return fmt.Sprintf("[%d] %s", *err, *errString)
}

func getTorrentHasError(s *transmissionrpc.TorrentStatus, err string, trackers []Tracker) bool {
	if s == nil || len(err) > 0 || *s == transmissionrpc.TorrentStatusIsolated {
		return true
	}
	trackerErrorNum := 0
	for _, t := range trackers {
		if (!t.LastAnnounceStatus.IsSuccess) || (!t.LastScrapeStatus.IsSuccess) {
			trackerErrorNum += 1
		}
	}
	return trackerErrorNum == len(trackers)
}

func getTorrentStatus(status *transmissionrpc.TorrentStatus) TorrentStatus {
	if status == nil {
		return TorrentStatusNA
	}
	switch *status {
	case transmissionrpc.TorrentStatusDownload:
		return TorrentStatusDownload
	case transmissionrpc.TorrentStatusSeed:
		return TorrentStatusSeed
	case transmissionrpc.TorrentStatusStopped:
		return TorrentStatusStopped
	case transmissionrpc.TorrentStatusCheck:
		return TorrentStatusCheck
	case transmissionrpc.TorrentStatusIsolated:
		return TorrentStatusIsolated
	default:
		return TorrentStatusNA
	}
}

func getTorrentStatusDisplayValue(status TorrentStatus) string {
	switch status {
	case TorrentStatusDownload:
		return "Downloading"
	case TorrentStatusSeed:
		return "Seeding"
	case TorrentStatusStopped:
		return "Stopped"
	case TorrentStatusCheck:
		return "Verifying"
	case TorrentStatusIsolated:
		return "Isolated"
	default:
		return ""
	}
}

func getTorrentStatusIcon(t Torrent) string {
	if t.HasError {
		return ErrorIcon
	}
	switch t.Status {
	case TorrentStatusSeed:
		if t.RateUpload > 0 {
			return UploadIcon
		}
		return SeedIcon
	case TorrentStatusDownload:
		return DownloadIcon
	case TorrentStatusStopped:
		return StoppedIcon
	case TorrentStatusCheck:
		return CheckIcon
	default:
		return ""
	}
}

func getTorrentSeedMode(mode *transmissionrpc.SeedRatioMode) TorrentSeedRatioMode {
	if mode == nil {
		return TorrentSeedRatioModeNone
	}
	switch *mode {
	case transmissionrpc.SeedRatioModeGlobal:
		return TorrentSeedRatioModeGlobal
	case transmissionrpc.SeedRatioModeCustom:
		return TorrentSeedRatioModeCustom
	default:
		return TorrentSeedRatioModeNone
	}
}

func getTrackerStatus(lastSucceeded bool, lastTimeout bool, lastResult string) TrackerStatus {
	return TrackerStatus{
		IsSuccess: lastSucceeded && !(lastTimeout),
		IsTimeout: lastTimeout,
		Result:    lastResult,
	}
}

func getTrackerStatusDisplayValue(status TrackerStatus) string {
	if status.IsSuccess {
		return "OK"
	}
	val := status.Result
	if status.IsTimeout {
		val = fmt.Sprintf("Timeout: %s", val)
	}
	return val
}

func getDatetimeDisplayValue(t time.Time) string {
	return t.Format("06-01-02 15:04")
}
