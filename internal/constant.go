package trsense

import "github.com/gdamore/tcell/v2"

const (
	DefaultHostAddr     = "192.168.1.9"
	DefaultHostIPv6Addr = "[2601:602:8900:1fbf::9]"
	DefaultHostPort     = "9091"

	DefaultDataFreshTimeIntervalSeconds = 5

	DefaultLogFilePath = "trsense.log"

	BgColor = tcell.ColorBlack
	FgColor = tcell.ColorWhite

	SeedColor     = tcell.ColorGreen
	UploadColor   = tcell.ColorLightGreen
	DownloadColor = tcell.ColorLightBlue
	StoppedColor  = tcell.ColorYellow
	CheckColor    = tcell.ColorBlue
	ErrorColor    = tcell.ColorRed

	ActivatedFocusBackgroundColor = tcell.ColorDarkOrange
	ActivatedBackgroundColor      = tcell.ColorWhite

	TabActivatedColor     = tcell.ColorWhite
	TabTextActivatedColor = tcell.ColorBlack
	TabColor              = tcell.ColorGray
	TabTextColor          = tcell.ColorWhite

	DoneColor       = tcell.ColorGreen
	InProgressColor = tcell.ColorYellow

	FileDoneColor = tcell.ColorGreen
	FileSkipColor = tcell.ColorDarkGray

	TableHeaderColor           = tcell.ColorDarkGray
	TableHeaderBackgroundColor = tcell.ColorGray

	StatusColor = tcell.ColorGray

	SideViewStatusCount = 6

	DefaultProgressBarWidth = 5
)

const (
	TotalIcon          = "🌐"
	DownloadIcon       = "⏬"
	UploadIcon         = "⏫"
	SeedIcon           = "🟢"
	StoppedIcon        = "🟡"
	CheckIcon          = "💾"
	ErrorIcon          = "❌"
	SearchIcon         = "🔎"
	RateUploadIcon     = "▲"
	RateDownloadIcon   = "▼"
	DoneIcon           = "✅️"
	InProgressIcon     = "⏳"
	ProgressDoneIcon   = "🟢"
	ProgressUndoneIcon = "🟡"
	SelectedIcon       = "✔"
	UnselectedIcon     = " "
)
