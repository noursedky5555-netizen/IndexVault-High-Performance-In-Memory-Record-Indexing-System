package main

import (
	"fmt"
	"math"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"

	"indexvault/internal/benchmark"
)

func (ui *desktopUI) benchmarkScreen() fyne.CanvasObject {
	resultText := widget.NewLabel("No measurements yet. Run the benchmark to measure successful lookups on this machine.")
	resultText.Wrapping = fyne.TextWrapWord
	results := container.NewVBox()
	runButton := widget.NewButton("Run lookup comparison", nil)
	runButton.Importance = widget.HighImportance
	ui.benchmarkRun = runButton
	runButton.OnTapped = func() {
		runButton.Disable()
		resultText.SetText("Running calibrated lookups against 10,000-record datasets...")
		go func() {
			result, err := benchmark.Run(benchmark.DefaultDatasetSize)
			fyne.Do(func() {
				defer runButton.Enable()
				if err != nil {
					resultText.SetText("Benchmark failed: " + err.Error())
					ui.report("Benchmark failed", false)
					return
				}
				resultText.SetText(fmt.Sprintf("%d records  ·  individually calibrated Go benchmarks",
					result.DatasetSize))
				ui.renderBenchmarkResults(results, result)
				ui.report("Benchmark measurements completed on this machine", true)
			})
		}()
	}
	header := container.NewVBox(
		widget.NewLabelWithStyle("Lookup comparison", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
		widget.NewLabel("Each run builds real in-memory datasets and times the same successful key lookups."),
		runButton,
		resultText,
	)
	return pagePanel(container.NewVBox(header, widget.NewSeparator(), results))
}

func (ui *desktopUI) renderBenchmarkResults(target *fyne.Container, result benchmark.Result) {
	target.Objects = nil
	target.Add(widget.NewLabelWithStyle("Implementation                         Average lookup time", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}))
	maxValue := 0.0
	for _, measurement := range result.Measures {
		if measurement.NsPerOp > maxValue {
			maxValue = measurement.NsPerOp
		}
	}
	for _, measurement := range result.Measures {
		value := measurement.NsPerOp
		bar := widget.NewProgressBar()
		if maxValue > 0 {
			bar.SetValue(math.Log10(value+1) / math.Log10(maxValue+1))
		}
		timeLabel := widget.NewLabel(fmt.Sprintf("%.1f ns/op  ·  %d ops", value, measurement.Operations))
		row := container.NewBorder(nil, nil, widget.NewLabel(measurement.Name), timeLabel, bar)
		target.Add(row)
	}
	note := canvas.NewText("Bars use a logarithmic scale so both constant-time and linear-search results remain visible.", colorMuted)
	note.TextSize = 12
	target.Add(note)
	target.Refresh()
}
