package main

import (
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"

	"indexvault/internal/service"
)

func TestDesktopRecordWorkflow(t *testing.T) {
	testApp := test.NewApp()
	defer testApp.Quit()
	window := test.NewWindow(widget.NewLabel("IndexVault test"))
	ui := newDesktopUI(window, service.New())
	if ui.capacityValue.Text != "16" || ui.loadValue.Text != "0.0%" {
		t.Fatalf("initial dashboard metrics: capacity=%q load=%q", ui.capacityValue.Text, ui.loadValue.Text)
	}

	ui.navigate("Insert Record")
	ui.insertKey.SetText("student-42")
	ui.insertName.SetText("Alex")
	ui.insertData.SetText("Computer science")
	ui.insertKey.TypedKey(&fyne.KeyEvent{Name: fyne.KeyReturn})
	if ui.service.Count() != 1 || ui.totalValue.Text != "1" || ui.capacityValue.Text != "16" || ui.loadValue.Text == "0.0%" {
		t.Fatalf("insert did not update dashboard metrics: count=%d total=%q capacity=%q load=%q",
			ui.service.Count(), ui.totalValue.Text, ui.capacityValue.Text, ui.loadValue.Text)
	}
	record := ui.service.Records()[0]
	if record.Location < 0 {
		t.Fatal("inserted record was not indexed")
	}

	rows, columns := ui.recordTable.Length()
	if rows != 2 || columns != 4 {
		t.Fatalf("records table dimensions = %dx%d, want 2x4", rows, columns)
	}
	cell := ui.recordTable.CreateCell()
	ui.recordTable.UpdateCell(widget.TableCellID{Row: 1, Col: 0}, cell)
	if got := cell.(*widget.Label).Text; got != "student-42" {
		t.Fatalf("records table rendered key %q", got)
	}
	test.Tap(ui.recordRefresh)

	ui.navigate("Index Visualization")
	_, capacity, _ := ui.service.IndexMetrics()
	if len(ui.slots) == 0 || len(ui.slots) != capacity {
		t.Fatalf("visualization does not reflect table capacity: slots=%d", len(ui.slots))
	}
	foundSlot := false
	for _, slot := range ui.slots {
		if slot.Occupied && slot.Key == "student-42" {
			foundSlot = true
			break
		}
	}
	if !foundSlot {
		t.Fatal("visualization snapshot is missing the inserted key")
	}

	ui.navigate("Search Record")
	ui.searchKey.SetText("student-42")
	ui.searchKey.TypedKey(&fyne.KeyEvent{Name: fyne.KeyReturn})
	if ui.searchStatus.Text == "" || ui.service.Stats().SuccessfulLookups != 1 {
		t.Fatalf("search did not update result or statistics: %q %+v", ui.searchStatus.Text, ui.service.Stats())
	}
	if !containsCanvasObject(ui.pages["Search Record"], ui.searchStatus) {
		t.Fatal("search result feedback is not part of the visible screen")
	}
	ui.searchKey.SetText("missing")
	test.Tap(ui.searchButton)
	if ui.service.Stats().FailedLookups != 1 {
		t.Fatal("missing-key search did not increment failed lookup count")
	}

	ui.navigate("Delete Record")
	ui.deleteKey.SetText("student-42")
	ui.deleteKey.TypedKey(&fyne.KeyEvent{Name: fyne.KeyReturn})
	if ui.deleteConfirm == nil || ui.service.Count() != 1 {
		t.Fatal("delete did not wait for confirmation")
	}
	ui.deleteConfirm.Confirm()
	if ui.service.Count() != 0 || ui.totalValue.Text != "0" {
		t.Fatalf("confirmed delete did not update state: count=%d dashboard=%q", ui.service.Count(), ui.totalValue.Text)
	}
	if _, err := ui.service.Delete("student-42"); err == nil {
		t.Fatal("deleted key remains in index")
	}
}

func TestNavigationAndInsertValidation(t *testing.T) {
	testApp := test.NewApp()
	defer testApp.Quit()
	window := test.NewWindow(widget.NewLabel("IndexVault test"))
	ui := newDesktopUI(window, service.New())
	for _, page := range navigationPages() {
		test.Tap(ui.navigation[page.title])
		if ui.activePage != page.title {
			t.Fatalf("navigation button for %q selected %q", page.title, ui.activePage)
		}
	}
	ui.navigate("Insert Record")
	ui.insertKey.SetText("key")
	test.Tap(ui.insertButton)
	if ui.service.Count() != 0 || ui.insertStatus.Text == "" {
		t.Fatal("invalid insertion was not rejected with feedback")
	}
	ui.insertKey.SetText("key")
	ui.insertName.SetText("Name")
	test.Tap(ui.insertClear)
	if ui.insertKey.Text != "" || ui.insertName.Text != "" {
		t.Fatal("clear button did not clear the form")
	}
	ui.insertKey.SetText("key")
	ui.insertName.SetText("Name")
	ui.insertName.TypedKey(&fyne.KeyEvent{Name: fyne.KeyEnter})
	if ui.service.Count() != 1 {
		t.Fatal("Enter in the name field did not submit the insert form")
	}
}

func TestNumericKeysAreNotRecordIDsOrLocations(t *testing.T) {
	testApp := test.NewApp()
	defer testApp.Quit()
	window := test.NewWindow(widget.NewLabel("IndexVault test"))
	ui := newDesktopUI(window, service.New())

	for _, entry := range []struct {
		key  string
		name string
	}{
		{key: "key = 1", name: "Text key"},
		{key: "1", name: "Numeric-looking key"},
	} {
		ui.insertKey.SetText(entry.key)
		ui.insertName.SetText(entry.name)
		test.Tap(ui.insertButton)
	}

	records := ui.service.Records()
	if len(records) != 2 {
		t.Fatalf("record count = %d, want 2", len(records))
	}
	if records[0].Key != "key = 1" || records[1].Key != "1" {
		t.Fatalf("keys changed during insertion: %q, %q", records[0].Key, records[1].Key)
	}
	if records[0].ID != 1 || records[1].ID != 2 || records[0].Location != 0 || records[1].Location != 1 {
		t.Fatalf("record IDs and storage locations are not separate: %+v", records)
	}
	if got := recordCellText(0, records, 3); got != "Storage location" {
		t.Fatalf("records table location header = %q", got)
	}

	ui.searchKey.SetText("1")
	test.Tap(ui.searchButton)
	if !strings.Contains(ui.searchStatus.Text, `Key: "1"`) || !strings.Contains(ui.searchStatus.Text, "Record ID: 2") {
		t.Fatalf("search did not distinguish key from record ID: %q", ui.searchStatus.Text)
	}
}

func TestDeleteAllRequiresPINAndResetsApplication(t *testing.T) {
	testApp := test.NewApp()
	defer testApp.Quit()
	window := test.NewWindow(widget.NewLabel("IndexVault test"))
	svc := service.New()
	if _, err := svc.Insert("first", "First", ""); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Insert("second", "Second", ""); err != nil {
		t.Fatal(err)
	}
	if _, _, err := svc.Lookup("first"); err != nil {
		t.Fatal(err)
	}
	ui := newDesktopUI(window, svc)

	test.Tap(ui.clearAllButton)
	if ui.clearAllDialog == nil || ui.service.Count() != 2 {
		t.Fatal("delete-all should ask for confirmation before changing records")
	}
	ui.clearAllPIN.SetText("0000")
	ui.clearAllDialog.Submit()
	if ui.service.Count() != 2 {
		t.Fatal("incorrect PIN deleted records")
	}

	ui.clearAllPIN.SetText(clearAllConfirmationPIN)
	ui.clearAllDialog.Submit()
	if ui.service.Count() != 0 || ui.totalValue.Text != "0" || ui.capacityValue.Text != "16" || ui.loadValue.Text != "0.0%" {
		t.Fatalf("confirmed clear did not reset the dashboard: count=%d total=%q capacity=%q load=%q",
			ui.service.Count(), ui.totalValue.Text, ui.capacityValue.Text, ui.loadValue.Text)
	}
	if stats := ui.service.Stats(); stats.SuccessfulLookups != 0 || stats.FailedLookups != 0 {
		t.Fatalf("clear did not reset lookup statistics: %+v", stats)
	}
	if len(ui.records) != 0 || len(ui.service.IndexSlots()) != 16 {
		t.Fatalf("clear did not refresh records and index: records=%d slots=%d", len(ui.records), len(ui.service.IndexSlots()))
	}
	next, err := ui.service.Insert("fresh", "Fresh start", "")
	if err != nil {
		t.Fatal(err)
	}
	if next.ID != 1 {
		t.Fatalf("record ID after a fresh start = %d, want 1", next.ID)
	}
}

func containsCanvasObject(root, target fyne.CanvasObject) bool {
	if root == target {
		return true
	}
	container, ok := root.(*fyne.Container)
	if !ok {
		return false
	}
	for _, child := range container.Objects {
		if containsCanvasObject(child, target) {
			return true
		}
	}
	return false
}
