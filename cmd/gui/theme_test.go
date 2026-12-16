package main

import (
	"image/color"
	"math"
	"testing"

	"fyne.io/fyne/v2/theme"
)

func TestThemeTextContrast(t *testing.T) {
	appTheme := indexVaultTheme{}
	background := appTheme.Color(theme.ColorNameBackground, theme.VariantLight)
	paper := appTheme.Color(theme.ColorNameButton, theme.VariantLight)
	foreground := appTheme.Color(theme.ColorNameForeground, theme.VariantLight)
	muted := appTheme.Color(theme.ColorNameDisabled, theme.VariantLight)
	primary := appTheme.Color(theme.ColorNamePrimary, theme.VariantLight)
	onPrimary := appTheme.Color(theme.ColorNameForegroundOnPrimary, theme.VariantLight)

	pairs := []struct {
		name       string
		foreground color.Color
		background color.Color
	}{
		{name: "body text on app background", foreground: foreground, background: background},
		{name: "body text on panels", foreground: foreground, background: paper},
		{name: "muted text on app background", foreground: muted, background: background},
		{name: "muted text on panels", foreground: muted, background: paper},
		{name: "success feedback on app background", foreground: colorSuccess, background: background},
		{name: "success feedback on panels", foreground: colorSuccess, background: paper},
		{name: "error feedback on app background", foreground: colorError, background: background},
		{name: "error feedback on panels", foreground: colorError, background: paper},
		{name: "primary button text", foreground: onPrimary, background: primary},
		{name: "brand text on panels", foreground: colorNavy, background: paper},
	}

	for _, pair := range pairs {
		t.Run(pair.name, func(t *testing.T) {
			ratio := contrastRatio(pair.foreground, pair.background)
			if ratio < 4.5 {
				t.Fatalf("contrast ratio = %.2f:1, want at least 4.5:1", ratio)
			}
		})
	}
}

func contrastRatio(foreground, background color.Color) float64 {
	foregroundLuminance := relativeLuminance(foreground)
	backgroundLuminance := relativeLuminance(background)
	if foregroundLuminance < backgroundLuminance {
		foregroundLuminance, backgroundLuminance = backgroundLuminance, foregroundLuminance
	}
	return (foregroundLuminance + 0.05) / (backgroundLuminance + 0.05)
}

func relativeLuminance(c color.Color) float64 {
	r, g, b, _ := c.RGBA()
	linearize := func(value uint32) float64 {
		normalized := float64(value) / 65535
		if normalized <= 0.04045 {
			return normalized / 12.92
		}
		return math.Pow((normalized+0.055)/1.055, 2.4)
	}
	return 0.2126*linearize(r) + 0.7152*linearize(g) + 0.0722*linearize(b)
}
