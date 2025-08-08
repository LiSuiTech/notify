package alarm

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/dialog"
)

var appWindow fyne.Window

func SetWindow(w fyne.Window) {
	appWindow = w
}

func ShowPopup(title, message string) {
	if appWindow != nil {
		dialog.ShowInformation(title, message, appWindow)
	}
}
