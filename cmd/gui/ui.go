package main

import (
	"fmt"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"indexvault/internal/index"
	"indexvault/internal/record"
	"indexvault/internal/service"
)

type desktopUI struct {
	window  fyne.Window
	service *service.IndexService

	pageArea   *fyne.Container
	pageTitle  *widget.Label
	pageHint   *widget.Label
	pages      map[string]fyne.CanvasObject
	navigation map[string]*widget.Button
	activePage string

	recordTable    *widget.Table
	records        []record.Record
	slotList       *widget.List
	slots          []index.Slot
	insertKey      *widget.Entry
	insertName     *widget.Entry
	insertData     *widget.Entry
	insertButton   *widget.Button
	insertClear    *widget.Button
	insertStatus   *canvas.Text
	searchKey      *widget.Entry
	searchButton   *widget.Button
	searchClear    *widget.Button
	searchStatus   *canvas.Text
	deleteKey      *widget.Entry
	deleteButton   *widget.Button
	deleteConfirm  *dialog.ConfirmDialog
	deleteStatus   *canvas.Text
	clearAllButton *widget.Button
	clearAllDialog *dialog.FormDialog
	clearAllPIN    *widget.Entry
	recordRefresh  *widget.Button
	benchmarkRun   *widget.Button

	totalValue     *widget.Label
	capacityValue  *widget.Label
	loadValue      *widget.Label
	lookupsValue   *widget.Label
	occupancyLabel *widget.Label
	occupancyGrid  *fyne.Container

	statusText *canvas.Text
}

type pageSpec struct {
	title string
	hint  string
	icon  fyne.Resource
}

func navigationPages() []pageSpec {
	return []pageSpec{
		{title: "Dashboard", hint: "A current view of your in-memory index.", icon: theme.HomeIcon()},
		{title: "Insert Record", hint: "Add a uniquely keyed record to the index.", icon: theme.ContentAddIcon()},
		{title: "Search Record", hint: "Find a record directly through the custom index.", icon: theme.SearchIcon()},
		{title: "Delete Record", hint: "Remove a record from storage and the index.", icon: theme.DeleteIcon()},
		{title: "Records", hint: "Review records currently held in memory.", icon: theme.ListIcon()},
		{title: "Index Visualization", hint: "Inspect table positions and Robin Hood probe distances.", icon: theme.VisibilityIcon()},
		{title: "Benchmarks", hint: "Measure lookups against Go map and linear search.", icon: theme.MediaPlayIcon()},
		{title: "About", hint: "Project details, implementation, and team responsibilities.", icon: theme.InfoIcon()},
	}
}

func newDesktopUI(window fyne.Window, svc *service.IndexService) *desktopUI {
	ui := &desktopUI{
		window: window, service: svc, pages: make(map[string]fyne.CanvasObject),
		navigation: make(map[string]*widget.Button), activePage: "Dashboard",
	}
	ui.buildScreens()
	ui.buildShell()
	ui.refreshData()
	return ui
}

func (ui *desktopUI) Show() {
	ui.window.ShowAndRun()
}

func (ui *desktopUI) buildShell() {
	navItems := make([]fyne.CanvasObject, 0, len(navigationPages()))
	for _, page := range navigationPages() {
		spec := page
		button := widget.NewButtonWithIcon(spec.title, spec.icon, func() {
			ui.navigate(spec.title)
		})
		button.Alignment = widget.ButtonAlignLeading
		button.Importance = widget.LowImportance
		ui.navigation[spec.title] = button
		navItems = append(navItems, button)
	}
	sidebarContent := container.NewVBox(brandLockup(), widget.NewSeparator(), container.NewVBox(navItems...))
	sidebarFooter := widget.NewLabel("Project 64  ·  Go / Fyne")
	sidebarFooter.TextStyle = fyne.TextStyle{Italic: true}
	sidebar := container.NewBorder(nil, sidebarFooter, nil, nil, sidebarContent)
	sidebarPanel := container.NewMax(
		canvas.NewRectangle(colorPaper),
		container.NewPadded(sidebar),
	)
	sidebarPanel.Resize(fyne.NewSize(230, 700))

	ui.pageTitle = widget.NewLabelWithStyle("Dashboard", fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
	ui.pageTitle.TextStyle.Bold = true
	ui.pageHint = widget.NewLabel("")
	ui.pageHint.TextStyle = fyne.TextStyle{Italic: true}
	header := container.NewVBox(
		ui.pageTitle,
		ui.pageHint,
		widget.NewSeparator(),
	)
	ui.pageArea = container.NewMax()
	ui.statusText = canvas.NewText("Ready", colorMuted)
	ui.statusText.TextSize = 12
	footer := container.NewBorder(widget.NewSeparator(), nil, nil, nil, container.NewPadded(ui.statusText))
	main := container.NewBorder(header, footer, nil, nil, container.NewPadded(ui.pageArea))

	root := container.NewBorder(nil, nil, sidebarPanel, nil, main)
	ui.window.SetContent(root)
	ui.navigate(ui.activePage)
}

func (ui *desktopUI) navigate(name string) {
	page, ok := ui.pages[name]
	if !ok {
		return
	}
	ui.activePage = name
	ui.pageArea.Objects = []fyne.CanvasObject{page}
	ui.pageArea.Refresh()
	for title, button := range ui.navigation {
		button.Importance = widget.LowImportance
		if title == name {
			button.Importance = widget.HighImportance
		}
		button.Refresh()
	}
	for _, spec := range navigationPages() {
		if spec.title == name {
			ui.pageTitle.SetText(spec.title)
			ui.pageHint.SetText(spec.hint)
			break
		}
	}
	if name == "Records" && ui.recordTable != nil {
		ui.recordTable.Refresh()
	}
	if name == "Index Visualization" && ui.slotList != nil {
		ui.refreshSlotSnapshot()
		ui.slotList.Refresh()
	}
}

func (ui *desktopUI) report(message string, success bool) {
	textColor := colorError
	if success {
		textColor = colorSuccess
	}
	ui.statusText.Text = message
	ui.statusText.Color = textColor
	ui.statusText.Refresh()
}

func (ui *desktopUI) refreshData() {
	ui.refreshDashboard()
	ui.records = ui.service.Records()
	ui.refreshSlotSnapshot()
	if ui.recordTable != nil {
		ui.recordTable.Refresh()
	}
	if ui.slotList != nil {
		ui.slotList.Refresh()
	}
}

func (ui *desktopUI) refreshDashboard() {
	count, capacity, load := ui.service.IndexMetrics()
	stats := ui.service.Stats()
	if ui.totalValue != nil {
		ui.totalValue.SetText(fmt.Sprintf("%d", count))
		ui.capacityValue.SetText(fmt.Sprintf("%d", capacity))
		ui.loadValue.SetText(fmt.Sprintf("%.1f%%", load*100))
		ui.lookupsValue.SetText(fmt.Sprintf("%d successful  ·  %d failed", stats.SuccessfulLookups, stats.FailedLookups))
		ui.occupancyLabel.SetText(fmt.Sprintf("%d of %d slots occupied", count, capacity))
		ui.refreshOccupancyGrid()
	}
}

func (ui *desktopUI) refreshSlotSnapshot() {
	ui.slots = ui.service.IndexSlots()
}

func statCard(title, value, note string) (*fyne.Container, *widget.Label) {
	titleLabel := widget.NewLabel(title)
	titleLabel.TextStyle = fyne.TextStyle{Bold: true}
	valueLabel := widget.NewLabelWithStyle(value, fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
	noteLabel := widget.NewLabel(note)
	noteLabel.TextStyle = fyne.TextStyle{Italic: true}
	content := container.NewVBox(titleLabel, valueLabel, noteLabel)
	panel := container.NewMax(
		panelBackground(),
		container.NewPadded(content),
	)
	return panel, valueLabel
}

func panelBackground() *canvas.Rectangle {
	rect := canvas.NewRectangle(colorPaper)
	rect.StrokeColor = colorBorder
	rect.StrokeWidth = 1
	return rect
}

func pagePanel(content fyne.CanvasObject) *fyne.Container {
	return container.NewMax(panelBackground(), container.NewPadded(content))
}

func brandLockup() fyne.CanvasObject {
	icon := canvas.NewImageFromResource(fyne.NewStaticResource("indexvault-icon.png", iconPNG))
	icon.FillMode = canvas.ImageFillContain
	icon.SetMinSize(fyne.NewSize(48, 48))
	wordmark := canvas.NewText("IndexVault", colorNavy)
	wordmark.TextSize = 22
	wordmark.TextStyle = fyne.TextStyle{Bold: true}
	return container.NewHBox(icon, wordmark)
}

func subtleText(label *widget.Label) {
	label.TextStyle = fyne.TextStyle{Italic: true}
}

func field(label, placeholder string) *widget.Entry {
	entry := widget.NewEntry()
	entry.SetPlaceHolder(placeholder)
	entry.Wrapping = fyne.TextWrapWord
	entry.TextStyle = fyne.TextStyle{}
	return entry
}

func statusLabel() *canvas.Text {
	label := canvas.NewText("", colorMuted)
	label.TextSize = 13
	return label
}

func setStatus(label *canvas.Text, message string, success bool) {
	label.Text = message
	label.Color = colorError
	if success {
		label.Color = colorSuccess
	}
	label.Refresh()
}

func recordCellText(row int, records []record.Record, column int) string {
	if row == 0 {
		return []string{"Key", "Record ID", "Name", "Storage location"}[column]
	}
	if row-1 >= len(records) {
		return ""
	}
	r := records[row-1]
	switch column {
	case 0:
		return r.Key
	case 1:
		return fmt.Sprintf("%d", r.ID)
	case 2:
		return r.Name
	case 3:
		return fmt.Sprintf("%d", r.Location)
	default:
		return ""
	}
}
