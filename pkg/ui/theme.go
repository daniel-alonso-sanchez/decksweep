package ui

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/theme"
)

// Custom colors for Steam Deck dark UI
var (
	ColorBackground = color.NRGBA{R: 0x1a, G: 0x1b, B: 0x26, A: 0xff} // #1a1b26
	ColorSurface    = color.NRGBA{R: 0x24, G: 0x28, B: 0x3b, A: 0xff} // #24283b
	ColorGames      = color.NRGBA{R: 0x7a, G: 0xa2, B: 0xf7, A: 0xff} // #7aa2f7 (Blue)
	ColorShaders    = color.NRGBA{R: 0xf7, G: 0x76, B: 0x8e, A: 0xff} // #f7768e (Red/Pink)
	ColorCompat     = color.NRGBA{R: 0xbb, G: 0x9a, B: 0xf7, A: 0xff} // #bb9af7 (Purple)
	ColorFree       = color.NRGBA{R: 0x41, G: 0x48, B: 0x68, A: 0xff} // #414868 (Dark gray)
	ColorText       = color.NRGBA{R: 0xc0, G: 0xca, B: 0xf5, A: 0xff} // #c0caf5
	ColorSuccess    = color.NRGBA{R: 0x9e, G: 0xce, B: 0x6a, A: 0xff} // #9ece6a (Green)
	ColorWarning    = color.NRGBA{R: 0xe0, G: 0xaf, B: 0x68, A: 0xff} // #e0af68 (Amber)
)

// SteamDeckTheme implements fyne.Theme customized for DeckSweep.
type SteamDeckTheme struct{}

// NewSteamDeckTheme returns a new SteamDeckTheme instance.
func NewSteamDeckTheme() fyne.Theme {
	return &SteamDeckTheme{}
}

func (t *SteamDeckTheme) Color(name fyne.ThemeColorName, variant fyne.ThemeVariant) color.Color {
	switch name {
	case theme.ColorNameBackground:
		return ColorBackground
	case theme.ColorNameInputBackground:
		return ColorSurface
	case theme.ColorNameForeground:
		return ColorText
	case theme.ColorNamePrimary:
		return ColorGames
	case theme.ColorNameError:
		return ColorShaders
	case theme.ColorNameButton:
		return ColorSurface
	default:
		return theme.DefaultTheme().Color(name, theme.VariantDark)
	}
}

func (t *SteamDeckTheme) Font(style fyne.TextStyle) fyne.Resource {
	return theme.DefaultTheme().Font(style)
}

func (t *SteamDeckTheme) Icon(name fyne.ThemeIconName) fyne.Resource {
	return theme.DefaultTheme().Icon(name)
}

func (t *SteamDeckTheme) Size(name fyne.ThemeSizeName) float32 {
	return theme.DefaultTheme().Size(name)
}
