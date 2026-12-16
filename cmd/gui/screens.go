package main

import (
	"errors"
	"fmt"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/storage"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"indexvault/internal/index"
	"indexvault/internal/service"
)

const clearAllConfirmationPIN = "1234"

func (ui *desktopUI) buildScreens() {
	ui.pages["Dashboard"] = ui.dashboardScreen()
	ui.pages["Insert Record"] = ui.insertScreen()
	ui.pages["Search Record"] = ui.searchScreen()
	ui.pages["Delete Record"] = ui.deleteScreen()
	ui.pages["Records"] = ui.recordsScreen()
	ui.pages["Index Visualization"] = ui.visualizationScreen()
	ui.pages["Benchmarks"] = ui.benchmarkScreen()
	ui.pages["About"] = ui.aboutScreen()
}

func (ui *desktopUI) dashboardScreen() fyne.CanvasObject {
	total, totalValue := statCard("Total records", "0", "Active records in memory")
	capacity, capacityValue := statCard("Index capacity", "8", "Available hash table slots")
	load, loadValue := statCard("Load factor", "0.0%", "Occupied slots divided by capacity")
	lookups, lookupsValue := statCard("Lookup activity", "0 successful  ·  0 failed", "Custom-index searches")
	ui.totalValue = totalValue
	ui.capacityValue = capacityValue
	ui.loadValue = loadValue
	ui.lookupsValue = lookupsValue

	cards := container.NewGridWithColumns(4, total, capacity, load, lookups)
	occupancyTitle := widget.NewLabelWithStyle("Index status", fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
	ui.occupancyLabel = widget.NewLabel("")
	ui.occupancyGrid = container.NewGridWithColumns(16)
	occupiedMark := canvas.NewRectangle(colorBlue)
	occupiedMark.SetMinSize(fyne.NewSize(10, 10))
	emptyMark := canvas.NewRectangle(colorEmptySlot)
	emptyMark.SetMinSize(fyne.NewSize(10, 10))
	occupancy := pagePanel(container.NewVBox(
		occupancyTitle,
		ui.occupancyLabel,
		ui.occupancyGrid,
		container.NewHBox(
			occupiedMark,
			widget.NewLabel("Occupied"),
			layout.NewSpacer(),
			emptyMark,
			widget.NewLabel("Empty"),
		),
	))
	return container.NewBorder(nil, nil, nil, nil, container.NewVBox(cards, occupancy))
}

func (ui *desktopUI) refreshOccupancyGrid() {
	if ui.occupancyGrid == nil {
		return
	}
	slots := ui.service.IndexSlots()
	cellCount := 64
	if len(slots) < cellCount {
		cellCount = len(slots)
	}
	cells := make([]fyne.CanvasObject, cellCount)
	for i := 0; i < cellCount; i++ {
		start := i * len(slots) / cellCount
		end := (i + 1) * len(slots) / cellCount
		occupied := false
		for slot := start; slot < end; slot++ {
			if slots[slot].Occupied {
				occupied = true
				break
			}
		}
		color := colorEmptySlot
		if occupied {
			color = colorBlue
		}
		rect := canvas.NewRectangle(color)
		rect.SetMinSize(fyne.NewSize(12, 9))
		cells[i] = rect
	}
	ui.occupancyGrid.Objects = cells
	ui.occupancyGrid.Refresh()
}

func (ui *desktopUI) insertScreen() fyne.CanvasObject {
	key := field("Key", "Enter a unique key, e.g. 1")
	name := field("Record name", "Name")
	data := widget.NewMultiLineEntry()
	ui.insertKey = key
	ui.insertName = name
	ui.insertData = data
	data.SetPlaceHolder("Additional information")
	data.Wrapping = fyne.TextWrapWord
	message := statusLabel()
	ui.insertStatus = message
	clear := widget.NewButton("Clear", func() {
		key.SetText("")
		name.SetText("")
		data.SetText("")
		message.Text = ""
		message.Refresh()
	})
	clear.Importance = widget.LowImportance
	ui.insertClear = clear
	insert := widget.NewButtonWithIcon("Insert record", theme.ContentAddIcon(), func() {
		record, err := ui.service.Insert(key.Text, name.Text, data.Text)
		if err != nil {
			setStatus(message, friendlyError(err), false)
			ui.report(friendlyError(err), false)
			return
		}
		setStatus(message, fmt.Sprintf("Inserted key %q · Record ID %d · storage location %d.",
			record.Key, record.ID, record.Location), true)
		ui.report("Inserted record "+record.Key, true)
		key.SetText("")
		name.SetText("")
		data.SetText("")
		ui.refreshData()
	})
	insert.Importance = widget.HighImportance
	ui.insertButton = insert
	key.OnSubmitted = func(string) { insert.OnTapped() }
	name.OnSubmitted = func(string) { insert.OnTapped() }
	data.OnSubmitted = func(string) { insert.OnTapped() }
	buttons := container.NewHBox(insert, clear)
	form := container.NewVBox(
		widget.NewLabelWithStyle("Record details", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
		widget.NewForm(
			widget.NewFormItem("Key", key),
			widget.NewFormItem("Name", name),
			widget.NewFormItem("Additional information", data),
		),
		widget.NewLabel("Keys are text (leading and trailing spaces are trimmed). Record ID and hash-table slot are separate values."),
		widget.NewLabel("Enter submits from the key or name field. In the information box, use Shift+Enter to submit."),
		buttons, message,
	)
	return pagePanel(container.NewMax(form))
}

func (ui *desktopUI) searchScreen() fyne.CanvasObject {
	key := field("Search key", "Enter the exact key, e.g. 1")
	ui.searchKey = key
	message := statusLabel()
	ui.searchStatus = message
	search := widget.NewButtonWithIcon("Search", theme.SearchIcon(), func() {
		record, location, err := ui.service.Lookup(key.Text)
		if err != nil {
			setStatus(message, "No record found for key "+strings.TrimSpace(key.Text)+".", false)
			ui.report("Record not found", false)
			ui.refreshDashboard()
			return
		}
		setStatus(message, fmt.Sprintf("Key: %q  ·  Record ID: %d  ·  storage location: %d\nName: %s\nInformation: %s",
			record.Key, record.ID, location, record.Name, record.Data), true)
		ui.report("Found record "+record.Key, true)
		ui.refreshDashboard()
	})
	search.Importance = widget.HighImportance
	ui.searchButton = search
	key.OnSubmitted = func(string) { search.OnTapped() }
	clear := widget.NewButton("Clear", func() {
		key.SetText("")
		message.Text = ""
		message.Refresh()
	})
	clear.Importance = widget.LowImportance
	ui.searchClear = clear
	keyCard := pagePanel(container.NewVBox(
		widget.NewLabelWithStyle("Find a record", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
		widget.NewForm(widget.NewFormItem("Key", key)),
		container.NewHBox(
			search,
			clear,
		),
		message,
	))
	return container.NewVBox(keyCard)
}

func (ui *desktopUI) deleteScreen() fyne.CanvasObject {
	key := field("Delete key", "Enter the exact key")
	ui.deleteKey = key
	message := statusLabel()
	ui.deleteStatus = message
	remove := widget.NewButtonWithIcon("Delete record", theme.DeleteIcon(), func() {
		keyValue := strings.TrimSpace(key.Text)
		if keyValue == "" {
			setStatus(message, "Enter a key before requesting deletion.", false)
			return
		}
		ui.deleteConfirm = dialog.NewConfirm("Delete record", "Permanently remove record \""+keyValue+"\"?", func(confirmed bool) {
			if !confirmed {
				return
			}
			record, err := ui.service.Delete(keyValue)
			if err != nil {
				setStatus(message, "No record found for key "+keyValue+".", false)
				ui.report("Record not found", false)
				return
			}
			key.SetText("")
			setStatus(message, "Deleted "+record.Key+" from storage and index.", true)
			ui.report("Deleted record "+record.Key, true)
			ui.refreshData()
		}, ui.window)
		ui.deleteConfirm.Show()
	})
	remove.Importance = widget.DangerImportance
	key.OnSubmitted = func(string) { remove.OnTapped() }
	ui.deleteButton = remove
	return pagePanel(container.NewVBox(
		widget.NewLabelWithStyle("Remove a record", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
		widget.NewForm(widget.NewFormItem("Key", key)),
		remove,
		message,
	))
}

func (ui *desktopUI) recordsScreen() fyne.CanvasObject {
	ui.recordTable = widget.NewTable(
		func() (int, int) { return len(ui.records) + 1, 4 },
		func() fyne.CanvasObject { return widget.NewLabel("") },
		func(id widget.TableCellID, object fyne.CanvasObject) {
			label := object.(*widget.Label)
			label.SetText(recordCellText(id.Row, ui.records, id.Col))
			label.TextStyle.Bold = id.Row == 0
		},
	)
	ui.recordTable.SetColumnWidth(0, 160)
	ui.recordTable.SetColumnWidth(1, 100)
	ui.recordTable.SetColumnWidth(2, 220)
	ui.recordTable.SetColumnWidth(3, 100)

	importButton := widget.NewButtonWithIcon("Import CSV", theme.FolderOpenIcon(), ui.openCSVImport)
	exportButton := widget.NewButtonWithIcon("Export CSV", theme.DocumentSaveIcon(), ui.openCSVExport)
	clearAllButton := widget.NewButtonWithIcon("Delete all records", theme.DeleteIcon(), ui.requestClearAll)
	clearAllButton.Importance = widget.DangerImportance
	ui.clearAllButton = clearAllButton
	refreshButton := widget.NewButton("Refresh", func() {
		ui.records = ui.service.Records()
		ui.recordTable.Refresh()
		ui.report("Record table refreshed", true)
	})
	refreshButton.Importance = widget.LowImportance
	ui.recordRefresh = refreshButton
	tableArea := container.NewBorder(
		container.NewVBox(
			widget.NewLabelWithStyle("Current records", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
			widget.NewLabel("Record ID is assigned by the app. Storage location and hash-table slot are different; see Index Visualization for slots."),
			container.NewHBox(importButton, exportButton, clearAllButton, layout.NewSpacer(), refreshButton)),
		nil, nil, nil, ui.recordTable,
	)
	return pagePanel(tableArea)
}

func (ui *desktopUI) requestClearAll() {
	count := ui.service.Count()
	if count == 0 {
		ui.report("There are no records to delete.", true)
		return
	}

	pin := widget.NewPasswordEntry()
	pin.SetPlaceHolder("Enter PIN 1234")
	pin.Validator = func(value string) error {
		if value != clearAllConfirmationPIN {
			return errors.New("Enter PIN 1234 to delete all records.")
		}
		return nil
	}
	ui.clearAllPIN = pin
	warning := widget.NewLabel(fmt.Sprintf(
		"Are you sure? This permanently deletes all %d records, resets the index and lookup counts, and restarts record IDs. The PIN is an extra confirmation, not account security.",
		count,
	))
	warning.Wrapping = fyne.TextWrapWord
	ui.clearAllDialog = dialog.NewForm(
		"Delete all records?",
		"Delete all",
		"Cancel",
		[]*widget.FormItem{
			widget.NewFormItem("", warning),
			widget.NewFormItem("PIN", pin),
		},
		func(confirmed bool) {
			if !confirmed {
				return
			}
			if pin.Text != clearAllConfirmationPIN {
				ui.report("Incorrect PIN. No records were deleted.", false)
				return
			}
			if err := ui.service.Clear(); err != nil {
				ui.report("Could not delete all records: "+err.Error(), false)
				return
			}
			ui.refreshData()
			ui.report("All records deleted. Index reset.", true)
		},
		ui.window,
	)
	ui.clearAllDialog.Show()
}

func (ui *desktopUI) openCSVImport() {
	fileDialog := dialog.NewFileOpen(func(reader fyne.URIReadCloser, err error) {
		if err != nil {
			ui.report("Could not open CSV: "+err.Error(), false)
			return
		}
		if reader == nil {
			return
		}
		count, importErr := ui.service.ImportCSVFrom(reader)
		closeErr := reader.Close()
		importErr = errors.Join(importErr, closeErr)
		if importErr != nil {
			ui.report(fmt.Sprintf("Imported %d rows before error: %s", count, importErr), false)
			ui.refreshData()
			return
		}
		ui.report(fmt.Sprintf("Imported %d records", count), true)
		ui.refreshData()
	}, ui.window)
	fileDialog.SetFilter(storage.NewExtensionFileFilter([]string{".csv"}))
	fileDialog.Show()
}

func (ui *desktopUI) openCSVExport() {
	fileDialog := dialog.NewFileSave(func(writer fyne.URIWriteCloser, err error) {
		if err != nil {
			ui.report("Could not create CSV: "+err.Error(), false)
			return
		}
		if writer == nil {
			return
		}
		exportErr := ui.service.ExportCSVTo(writer)
		closeErr := writer.Close()
		exportErr = errors.Join(exportErr, closeErr)
		if exportErr != nil {
			ui.report("CSV export failed: "+exportErr.Error(), false)
			return
		}
		ui.report("Records exported to CSV", true)
	}, ui.window)
	fileDialog.SetFileName("indexvault-records.csv")
	fileDialog.SetFilter(storage.NewExtensionFileFilter([]string{".csv"}))
	fileDialog.Show()
}

func (ui *desktopUI) visualizationScreen() fyne.CanvasObject {
	explanation := widget.NewLabel("Keys are text. A hash picks a starting table slot; if it is taken, the table checks nearby slots. Robin Hood hashing shares out long searches. Storage location points to the record and is different from the table slot.")
	explanation.Wrapping = fyne.TextWrapWord
	header := container.NewGridWithColumns(5,
		widget.NewLabelWithStyle("Table slot", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
		widget.NewLabelWithStyle("State", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
		widget.NewLabelWithStyle("Key", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
		widget.NewLabelWithStyle("Probe distance", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
		widget.NewLabelWithStyle("Storage location", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
	)
	ui.slotList = widget.NewList(
		func() int { return len(ui.slots) },
		func() fyne.CanvasObject {
			return container.NewGridWithColumns(5, widget.NewLabel(""), widget.NewLabel(""),
				widget.NewLabel(""), widget.NewLabel(""), widget.NewLabel(""))
		},
		func(id widget.ListItemID, object fyne.CanvasObject) {
			row := object.(*fyne.Container)
			slot := ui.slots[id]
			values := []string{fmt.Sprintf("%d", id), "Empty", "—", "—", "—"}
			if slot.Occupied {
				values[1] = "Occupied"
				values[2] = slot.Key
				values[3] = fmt.Sprintf("%d", slot.ProbeDistance)
				values[4] = fmt.Sprintf("%d", slot.Location)
			}
			for i, child := range row.Objects {
				child.(*widget.Label).SetText(values[i])
			}
		},
	)
	legend := widget.NewLabel("Probe distance is how many slots a key moved from its first choice. Deletion shifts nearby entries back to keep searches working.")
	subtleText(legend)
	return pagePanel(container.NewBorder(
		container.NewVBox(explanation, header, widget.NewSeparator()),
		legend, nil, nil, ui.slotList,
	))
}

func (ui *desktopUI) aboutScreen() fyne.CanvasObject {
	logo := brandLockup()
	description := widget.NewLabel("A Go desktop application for indexing records in memory. A custom open-addressed table maps unique keys to record locations; the separate storage layer retains record details.")
	description.Wrapping = fyne.TextWrapWord
	algorithm := widget.NewLabel("Keys are treated as text. FNV-1a turns a key into a starting table slot. Robin Hood hashing handles collisions, and backward-shift deletion keeps the remaining keys searchable. The table starts with 16 slots and doubles when an insertion reaches 70% full.")
	algorithm.Wrapping = fyne.TextWrapWord
	team := widget.NewLabel("Team responsibilities\n1. Hash table and index structure\n2. Record storage\n3. Insertion and duplicate prevention\n4. Lookup\n5. Deletion and backward shifting\n6. Desktop GUI and user experience\n7. Integration, tests, benchmarks, and documentation")
	team.Wrapping = fyne.TextWrapWord
	tech := widget.NewLabel("Built with Go, Fyne, and Go's testing and benchmarking tools.")
	persistence := widget.NewLabel("Records are automatically saved to your user configuration folder and restored when IndexVault starts.")
	return pagePanel(container.NewVBox(
		logo,
		widget.NewSeparator(),
		widget.NewLabelWithStyle("Project", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
		description,
		persistence,
		widget.NewLabelWithStyle("Implementation", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
		algorithm,
		widget.NewLabelWithStyle("Technology", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
		tech,
		widget.NewLabelWithStyle("Team responsibilities", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
		team,
	))
}

func friendlyError(err error) string {
	switch {
	case errors.Is(err, index.ErrDuplicate):
		return "That key already exists. Keys must be unique."
	case errors.Is(err, service.ErrInvalidInput):
		return "Both key and record name are required."
	default:
		return "Operation failed: " + err.Error()
	}
}
