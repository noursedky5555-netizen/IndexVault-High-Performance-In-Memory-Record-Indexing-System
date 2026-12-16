package main

import (
	"fmt"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"

	"indexvault/internal/service"
)

func main() {
	a := app.NewWithID("edu.indexvault.app")
	w := a.NewWindow("In-Memory Index for Records")
	w.Resize(w.Canvas().Size())
	svc := service.New()

	status := widget.NewLabel("Ready")
	dashboard := widget.NewLabel("")
	refreshDashboard := func() {
		stats := svc.Stats()
		dashboard.SetText(fmt.Sprintf("Records: %d\nCapacity: %d\nLoad factor: %.1f%%\nSuccessful lookups: %d\nFailed lookups: %d",
			svc.Count(), svc.Table.Capacity(), svc.Table.LoadFactor()*100,
			stats.SuccessfulLookups, stats.FailedLookups))
	}
	refreshDashboard()

	key := widget.NewEntry()
	name := widget.NewEntry()
	data := widget.NewEntry()
	insertResult := widget.NewLabel("")
	insertTab := container.NewVBox(
		widget.NewLabel("Insert Record"), key, name, data,
		widget.NewButton("Insert", func() {
			r, err := svc.Insert(key.Text, name.Text, data.Text)
			if err != nil {
				insertResult.SetText("Error: " + err.Error())
				return
			}
			insertResult.SetText(fmt.Sprintf("Inserted %s at location %d", r.Key, r.Location))
			key.SetText("")
			name.SetText("")
			data.SetText("")
			refreshDashboard()
		}), insertResult,
	)

	searchKey := widget.NewEntry()
	searchResult := widget.NewLabel("")
	searchTab := container.NewVBox(
		widget.NewLabel("Search Record"), searchKey,
		widget.NewButton("Search", func() {
			r, location, err := svc.Lookup(searchKey.Text)
			if err != nil {
				searchResult.SetText("Not found")
				return
			}
			searchResult.SetText(fmt.Sprintf("Key: %s\nName: %s\nData: %s\nLocation: %d", r.Key, r.Name, r.Data, location))
			refreshDashboard()
		}), searchResult,
	)

	deleteKey := widget.NewEntry()
	deleteResult := widget.NewLabel("")
	deleteTab := container.NewVBox(
		widget.NewLabel("Delete Record"), deleteKey,
		widget.NewButton("Delete", func() {
			dialog.NewConfirm("Confirm deletion", "Delete key "+deleteKey.Text+"?", func(confirm bool) {
				if !confirm {
					return
				}
				r, err := svc.Delete(deleteKey.Text)
				if err != nil {
					deleteResult.SetText("Not found")
					return
				}
				deleteResult.SetText("Deleted " + r.Key)
				deleteKey.SetText("")
				refreshDashboard()
			}, w).Show()
		}), deleteResult,
	)

	recordTable := widget.NewTable(
		func() (int, int) { return svc.Count() + 1, 5 },
		func() fyne.CanvasObject { return widget.NewLabel("text") },
		func(id widget.TableCellID, obj fyne.CanvasObject) {
			label := obj.(*widget.Label)
			headers := []string{"Key", "ID", "Location", "Name", "Data"}
			if id.Row == 0 {
				label.SetText(headers[id.Col])
				return
			}
			r := svc.Records()
			if id.Row-1 >= len(r) {
				return
			}
			switch id.Col {
			case 0:
				label.SetText(r[id.Row-1].Key)
			case 1:
				label.SetText(fmt.Sprintf("%d", r[id.Row-1].ID))
			case 2:
				label.SetText(fmt.Sprintf("%d", r[id.Row-1].Location))
			case 3:
				label.SetText(r[id.Row-1].Name)
			case 4:
				label.SetText(r[id.Row-1].Data)
			}
		},
	)
	recordsTab := container.NewBorder(nil, widget.NewButton("Refresh", func() { recordTable.Refresh() }), nil, nil, recordTable)

	visualization := widget.NewTextGrid()
	refreshVisualization := func() {
		visualization.SetText("")
		slots := svc.Table.Slots()
		for i, slot := range slots {
			state := "EMPTY"
			detail := ""
			if slot.Occupied {
				state = "USED"
				detail = fmt.Sprintf(" key=%s probe=%d", slot.Key, slot.ProbeDistance)
			}
			visualization.SetText(visualization.Text() + fmt.Sprintf("[%03d] %-5s%s\n", i, state, detail))
		}
	}
	refreshVisualization()
	visualTab := container.NewBorder(
		widget.NewButton("Refresh visualization", refreshVisualization), nil, nil, nil, visualization,
	)

	about := widget.NewLabel("IndexVault\nProject 64: In-Memory Index for Records\n\nCustom FNV-1a hashing and Robin Hood open addressing.\nDynamic resizing, backward-shift deletion, CSV import/export, and a CLI fallback.")
	about.Wrapping = 1

	tabs := container.NewAppTabs(
		container.NewTabItem("Dashboard", container.NewVBox(dashboard, status)),
		container.NewTabItem("Insert", insertTab),
		container.NewTabItem("Search", searchTab),
		container.NewTabItem("Delete", deleteTab),
		container.NewTabItem("Records", recordsTab),
		container.NewTabItem("Index Visualization", visualTab),
		container.NewTabItem("About", about),
	)
	w.SetContent(tabs)
	w.ShowAndRun()
}
