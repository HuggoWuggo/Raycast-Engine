package player

import (
	"image/color"
	"log"
	"math"

	"github.com/HuggoWuggo/GoGame/maps"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

type Player struct {
	Px, Py, Pdx, Pdy, Pa, W, H float32
}

func (player *Player) Draw(screen *ebiten.Image) {
	vector.FillRect(screen, player.Px, player.Py, player.W, player.H, color.RGBA{0xFF, 0xFF, 0x00, 0xFF}, false)

	vector.StrokeLine(screen, player.Px+4, player.Py+4, player.Px+4+player.Pdx*5, player.Py+4+player.Pdy*5, 3, color.RGBA{0xFF, 0xFF, 0x00, 0xFF}, false)
}

func (player *Player) Move(dir *[2]int) {
	switch *dir {
	// Right (D)
	case [2]int{1, 0}:
		player.Pa += 0.1
		if player.Pa > 2*math.Pi {
			player.Pa -= 2 * math.Pi
		}
		player.Pdx = float32(math.Cos(float64(player.Pa))) * 5
		player.Pdy = float32(math.Sin(float64(player.Pa))) * 5

	// Left (A)
	case [2]int{-1, 0}:
		player.Pa -= 0.1
		if player.Pa < 0 {
			player.Pa += 2 * math.Pi
		}
		player.Pdx = float32(math.Cos(float64(player.Pa))) * 5
		player.Pdy = float32(math.Sin(float64(player.Pa))) * 5

	// Up (W)
	case [2]int{0, 1}:
		// player.Px += player.Pdx
		// player.Py += player.Pdy
		nx := player.Px + player.Pdx
		ny := player.Py + player.Pdy

		if player.canMove(nx, player.Py) {
			player.Px = nx
		}
		if player.canMove(player.Px, ny) {
			player.Py = ny
		}

	// Down (S)
	case [2]int{0, -1}:
		// player.Px -= player.Pdx
		// player.Py -= player.Pdy
		nx := player.Px - player.Pdx
		ny := player.Py - player.Pdy

		if player.canMove(nx, player.Py) {
			player.Px = nx
		}
		if player.canMove(player.Px, ny) {
			player.Py = ny
		}

	default:
		log.Fatal("INVALID DIRECTION")
	}
}

func (p *Player) canMove(x, y float32) bool {
	corners := [][2]float32{
		{x, y},                     // top-left
		{x + p.W - 1, y},           // top-right
		{x, y + p.H - 1},           // bottom-left
		{x + p.W - 1, y + p.H - 1}, // bottom-right
	}

	for _, c := range corners {
		tx := int(c[0] / 64)
		ty := int(c[1] / 64)

		idx := ty*maps.MAP_X + tx
		if idx < 0 || idx >= len(maps.MAP_1) {
			return false
		}

		if maps.MAP_1[idx] != 0 {
			return false
		}
	}

	return true
}
