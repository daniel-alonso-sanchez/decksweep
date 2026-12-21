package ui

import (
	"fmt"
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/widget"
)

// CalculateProportions computes normalized 0.0 - 1.0 segment widths.
func CalculateProportions(total, games, shaders, compat, free int64) (pGames, pShaders, pCompat, pFree float32) {
	if total <= 0 {
		return 0, 0, 0, 0
	}

	fTotal := float32(total)
	pGames = float32(games) / fTotal
	pShaders = float32(shaders) / fTotal
	pCompat = float32(compat) / fTotal
	pFree = float32(free) / fTotal

	// Clamp to 0..1
	clamp := func(val float32) float32 {
		if val < 0 {
			return 0
		}
		if val > 1 {
			return 1
		}
		return val
	}

	return clamp(pGames), clamp(pShaders), clamp(pCompat), clamp(pFree)
}

// StorageBarWidget displays a horizontal segmented bar representing storage usage.
type StorageBarWidget struct {
	widget.BaseWidget
	TotalBytes   int64
	GamesBytes   int64
	ShadersBytes int64
	CompatBytes  int64
	FreeBytes    int64
}

// NewStorageBarWidget creates a new storage bar widget.
func NewStorageBarWidget() *StorageBarWidget {
	bar := &StorageBarWidget{}
	bar.ExtendBaseWidget(bar)
	return bar
}

// UpdateUsage updates the storage data and refreshes the canvas.
func (s *StorageBarWidget) UpdateUsage(total, games, shaders, compat, free int64) {
	s.TotalBytes = total
	s.GamesBytes = games
	s.ShadersBytes = shaders
	s.CompatBytes = compat
	s.FreeBytes = free
	s.Refresh()
}

// FormatBytes formats bytes into human-readable GB or MB.
func FormatBytes(bytes int64) string {
	const gb = 1024 * 1024 * 1024
	const mb = 1024 * 1024

	if bytes >= gb {
		return fmt.Sprintf("%.2f GB", float64(bytes)/float64(gb))
	}
	return fmt.Sprintf("%.1f MB", float64(bytes)/float64(mb))
}

// CreateRenderer creates the Fyne canvas renderer for StorageBarWidget.
func (s *StorageBarWidget) CreateRenderer() fyne.WidgetRenderer {
	bgRect := canvas.NewRectangle(ColorSurface)
	bgRect.CornerRadius = 6

	gamesRect := canvas.NewRectangle(ColorGames)
	shadersRect := canvas.NewRectangle(ColorShaders)
	compatRect := canvas.NewRectangle(ColorCompat)
	freeRect := canvas.NewRectangle(ColorFree)

	return &storageBarRenderer{
		widget:      s,
		bgRect:      bgRect,
		gamesRect:   gamesRect,
		shadersRect: shadersRect,
		compatRect:  compatRect,
		freeRect:    freeRect,
		objects:     []fyne.CanvasObject{bgRect, gamesRect, shadersRect, compatRect, freeRect},
	}
}

type storageBarRenderer struct {
	widget      *StorageBarWidget
	bgRect      *canvas.Rectangle
	gamesRect   *canvas.Rectangle
	shadersRect *canvas.Rectangle
	compatRect  *canvas.Rectangle
	freeRect    *canvas.Rectangle
	objects     []fyne.CanvasObject
}

func (r *storageBarRenderer) Destroy() {}

func (r *storageBarRenderer) Layout(size fyne.Size) {
	r.bgRect.Resize(size)
	r.bgRect.Move(fyne.NewPos(0, 0))

	pGames, pShaders, pCompat, pFree := CalculateProportions(
		r.widget.TotalBytes,
		r.widget.GamesBytes,
		r.widget.ShadersBytes,
		r.widget.CompatBytes,
		r.widget.FreeBytes,
	)

	totalWidth := size.Width
	curX := float32(0)

	setSegment := func(rect *canvas.Rectangle, prop float32, col color.Color) {
		w := totalWidth * prop
		if w > 0 {
			rect.Hidden = false
			rect.FillColor = col
			rect.Resize(fyne.NewSize(w, size.Height))
			rect.Move(fyne.NewPos(curX, 0))
			curX += w
		} else {
			rect.Hidden = true
		}
	}

	setSegment(r.gamesRect, pGames, ColorGames)
	setSegment(r.shadersRect, pShaders, ColorShaders)
	setSegment(r.compatRect, pCompat, ColorCompat)
	setSegment(r.freeRect, pFree, ColorFree)
}

func (r *storageBarRenderer) MinSize() fyne.Size {
	return fyne.NewSize(200, 18)
}

func (r *storageBarRenderer) Objects() []fyne.CanvasObject {
	return r.objects
}

func (r *storageBarRenderer) Refresh() {
	r.Layout(r.widget.Size())
	canvas.Refresh(r.widget)
}
