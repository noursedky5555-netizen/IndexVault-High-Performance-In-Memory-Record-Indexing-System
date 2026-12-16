package main

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/theme"
)

var (
	colorNavy       = color.NRGBA{R: 20, G: 43, B: 74, A: 255}
	colorBlue       = color.NRGBA{R: 109, G: 145, B: 184, A: 255}
	colorBackground = color.NRGBA{R: 245, G: 247, B: 250, A: 255}
	colorPaper      = color.NRGBA{R: 255, G: 255, B: 255, A: 255}
	colorText       = color.NRGBA{R: 43, G: 51, B: 61, A: 255}
	colorMuted      = color.NRGBA{R: 112, G: 123, B: 135, A: 255}
	colorBorder     = color.NRGBA{R: 221, G: 227, B: 233, A: 255}
	colorSuccess    = color.NRGBA{R: 49, G: 118, B: 88, A: 255}
	colorError      = color.NRGBA{R: 168, G: 73, B: 73, A: 255}
	colorEmptySlot  = color.NRGBA{R: 229, G: 234, B: 239, A: 255}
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
		return color.NRGBA{R: 222, G: 232, B: 243, A: 255}
	case theme.ColorNamePressed:
		return color.NRGBA{R: 205, G: 220, B: 238, A: 255}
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
