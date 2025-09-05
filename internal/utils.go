package trsense

import (
	"fmt"
	"github.com/hekmon/transmissionrpc/v3"
)

func byteToDisplay(data int64) string {
	if data == 0 {
		return ""
	} else if data < 1000 {
		return fmt.Sprintf("%.2f B", float64(data))
	} else if data < 1000000 {
		return fmt.Sprintf("%.2f KiB", byteToKB(data))
	} else if data < 1000000000 {
		return fmt.Sprintf("%.2f MiB", byteToMB(data))
	} else {
		return fmt.Sprintf("%.2f GiB", byteToGB(data))
	}
}

func byteToKB(data int64) float64 {
	return float64(data) / 1000
}

func byteToMB(data int64) float64 {
	return float64(data) / 1000000
}

func byteToGB(data int64) float64 {
	return float64(data) / 1000000000
}

func percentToDisplay(complete *float64, done *float64) string {
	progress := float64(0.00)
	if complete != nil {
		progress = *complete
	}
	if done != nil {
		progress = *done
	}
	val := int(progress * 100)
	return fmt.Sprintf("%d %%", val)
}

func ratioToDisplay(ratio *float64) string {
	if ratio == nil {
		return ""
	}
	if *ratio < 0.01 {
		return ""
	}
	return fmt.Sprintf("%.2f", *ratio)
}

func priorityToDisplay(p *int64) string {
	if p == nil || *p == 0 {
		return ""
	}
	if *p < 0 {
		return "L"
	}
	return "H"
}

func statusToDisplay(status *transmissionrpc.TorrentStatus) string {
	if status == nil {
		return ""
	}
	return status.String()
}

func torrentErrorToDisplay(err *int64, errString *string) string {
	if err == nil {
		return ""
	}
	if errString == nil {
		return "unknown"
	}
	return fmt.Sprintf("%d %s", *err, *errString)
}

func trackerStatusToDisplay(lastResult string, lastSucceeded bool, lastTimeout bool) string {
	if lastSucceeded {
		return "OK"
	}
	if lastTimeout {
		return fmt.Sprintf("Timeout: %s", lastResult)
	}
	return ""
}
