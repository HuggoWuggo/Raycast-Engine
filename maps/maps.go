package maps

import (
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

const (
	MAP_X = 8
	MAP_Y = 8
	MAP_S = MAP_X * MAP_Y
)

var MAP_1 []int

func init() {
	// Load Map
	MAP_1 = []int{
		1, 1, 1, 1, 1, 1, 1, 1,
		1, 0, 1, 0, 0, 0, 0, 1,
		1, 0, 1, 0, 0, 0, 0, 1,
		1, 0, 1, 0, 0, 0, 0, 1,
		1, 0, 0, 0, 0, 0, 0, 1,
		1, 0, 0, 0, 0, 1, 0, 1,
		1, 0, 0, 0, 0, 0, 0, 1,
		1, 1, 1, 1, 1, 1, 1, 1,
	}
}

func DrawMap2D(screen *ebiten.Image) {
	var x, y, xo, yo int

	for y = 0; y < MAP_Y; y++ {
		for x = 0; x < MAP_X; x++ {
			var color_v color.Color
			if MAP_1[y*MAP_X+x] == 1 {
				color_v = color.White
			} else {
				color_v = color.Black
			}

			xo = x * MAP_S
			yo = y * MAP_S

			vector.FillRect(screen, float32(xo+1), float32(yo+1), MAP_S-1, MAP_S-1, color_v, false)
		}
	}
}
