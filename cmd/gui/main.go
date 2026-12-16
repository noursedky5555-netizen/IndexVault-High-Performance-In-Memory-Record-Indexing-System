package main

import (
	_ "embed"
	"fmt"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"

	"indexvault/internal/service"
)

//go:embed assets/indexvault-icon.png
var iconPNG []byte

func main() {
	a := app.NewWithID("edu.indexvault.app")
	a.Settings().SetTheme(indexVaultTheme{})
	a.SetIcon(fyne.NewStaticResource("indexvault-icon.png", iconPNG))

	window := a.NewWindow("IndexVault")
	window.Resize(fyne.NewSize(1120, 760))
	window.SetMaster()

	dataPath, err := service.DefaultDataFilePath()
	if err != nil {
		showStartupError(window, err)
		return
	}
	svc, err := service.NewPersistent(dataPath)
	if err != nil {
		showStartupError(window, err)
		return
	}

	ui := newDesktopUI(window, svc)
	ui.report(fmt.Sprintf("Changes are journaled to %s.journal; a snapshot is written on close", dataPath), true)
	window.SetCloseIntercept(func() {
		if err := svc.Save(); err != nil {
			confirm := dialog.NewConfirm(
				"Final save failed",
				fmt.Sprintf("Could not verify the final save:\n%s\n\nAll accepted changes were auto-saved when they were made. Close anyway?", err),
				func(closeAnyway bool) {
					if closeAnyway {
						window.SetCloseIntercept(nil)
						window.Close()
					}
				},
				window,
			)
			confirm.SetConfirmText("Close anyway")
			confirm.Show()
			return
		}
		window.SetCloseIntercept(nil)
		window.Close()
	})
	ui.Show()
}

func showStartupError(window fyne.Window, err error) {
	window.SetContent(widget.NewLabel("IndexVault could not load its saved records."))
	dialog.ShowError(err, window)
	window.ShowAndRun()
}
