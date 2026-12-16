package main

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/theme"
)

var (
	colorNavy       = color.NRGBA{R: 20, G: 43, B: 74, A: 255}
	colorBlue       = color.NRGBA{R: 83, G: 119, B: 159, A: 255}
	colorBackground = color.NRGBA{R: 244, G: 246, B: 249, A: 255}
	colorPaper      = color.NRGBA{R: 255, G: 255, B: 255, A: 255}
	colorText       = color.NRGBA{R: 32, G: 43, B: 58, A: 255}
	colorMuted      = color.NRGBA{R: 83, G: 98, B: 117, A: 255}
	colorBorder     = color.NRGBA{R: 202, G: 212, B: 224, A: 255}
	colorSuccess    = color.NRGBA{R: 35, G: 101, B: 72, A: 255}
	colorError      = color.NRGBA{R: 158, G: 55, B: 61, A: 255}
	colorEmptySlot  = color.NRGBA{R: 226, G: 232, B: 239, A: 255}
)

type indexVaultTheme struct{}

func (indexVaultTheme) Color(name fyne.ThemeColorName, variant fyne.ThemeVariant) color.Color {
	switch name {
	case theme.ColorNamePrimary:
		return colorNavy
	case theme.ColorNameBackground:
		return colorBackground
	case theme.ColorNameForeground:
		return colorText
	case theme.ColorNameButton, theme.ColorNameInputBackground:
		return colorPaper
	case theme.ColorNameHover:
		return color.NRGBA{R: 226, G: 235, B: 245, A: 255}
	case theme.ColorNamePressed:
		return color.NRGBA{R: 210, G: 224, B: 239, A: 255}
	case theme.ColorNameFocus:
		return colorBlue
	case theme.ColorNameSeparator:
		return colorBorder
	case theme.ColorNameDisabled:
		return colorMuted
	case theme.ColorNameForegroundOnPrimary:
		return colorPaper
	}
	return theme.DefaultTheme().Color(name, variant)
}

func (indexVaultTheme) Font(style fyne.TextStyle) fyne.Resource {
	return theme.DefaultTheme().Font(style)
}

func (indexVaultTheme) Icon(name fyne.ThemeIconName) fyne.Resource {
	return theme.DefaultTheme().Icon(name)
}

func (indexVaultTheme) Size(name fyne.ThemeSizeName) float32 {
	return theme.DefaultTheme().Size(name)
}
