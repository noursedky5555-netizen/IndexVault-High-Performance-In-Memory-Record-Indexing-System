package main

import (
	_ "embed"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"

	"indexvault/internal/service"
)

//go:embed assets/indexvault-logo.svg
var logoSVG []byte

//go:embed assets/indexvault-icon.svg
var iconSVG []byte

func main() {
	a := app.NewWithID("edu.indexvault.app")
	a.Settings().SetTheme(indexVaultTheme{})
	a.SetIcon(fyne.NewStaticResource("indexvault-icon.svg", iconSVG))

	window := a.NewWindow("IndexVault")
	window.Resize(fyne.NewSize(1120, 760))
	window.SetMaster()
	newDesktopUI(window, service.New()).Show()
}
