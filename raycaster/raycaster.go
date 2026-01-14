package raycaster

import (
	"image/color"
	"math"

	"github.com/HuggoWuggo/GoGame/maps"
	"github.com/HuggoWuggo/GoGame/player"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

const P2 = math.Pi / 2
const P3 = 3 * math.Pi / 2
const DR = math.Pi / 180
const RAYS = 120
const FOV = 60 * DR

func dist(ax, ay, bx, by, ang float64) float32 {
	return float32(math.Sqrt((bx-ax)*(bx-ax) + (by-ay)*(by-ay)))
}

func DrawRays2D(screen *ebiten.Image, player_v *player.Player, map_v []int) {
	var r, mx, my, mp, dof int
	var rx, ry, ra, xo, yo, disT float32

	// ra = player_v.Pa - DR*30
	ra = player_v.Pa - FOV/2

	if ra < 0 {
		ra += 2 * math.Pi
	}
	if ra > 2*math.Pi {
		ra -= 2 * math.Pi
	}

	for r = 0; r < RAYS; r++ {
		// Check Horizontal Lines
		dof = 0
		var disH = float32(1000000000)
		var hx = float32(player_v.Px)
		var hy = float32(player_v.Py)
		aTan := -1 / math.Tan(float64(ra))

		// Looking Up
		if ra > math.Pi {
			ry = float32(((int(player_v.Py) >> 6) << 6)) - float32(0.0001)
			rx = (player_v.Py-ry)*float32(aTan) + player_v.Px
			yo = -64
			xo = -yo * float32(aTan)
		}

		// Looking Down
		if ra < math.Pi {
			ry = float32(((int(player_v.Py) >> 6) << 6)) + float32(64)
			rx = (player_v.Py-ry)*float32(aTan) + player_v.Px
			yo = 64
			xo = -yo * float32(aTan)
		}

		// Looking Straight, Left or Right
		if ra == 0 || ra == math.Pi {
			rx = player_v.Px
			ry = player_v.Py
			dof = 8
		}

		for dof < 8 {
			mx = int(rx) >> 6
			my = int(ry) >> 6
			mp = my*maps.MAP_X + mx

			// Hit Wall
			if mp > 0 && mp < maps.MAP_X*maps.MAP_Y && map_v[mp] > 0 {
				hx = rx
				hy = ry
				disH = dist(float64(player_v.Px), float64(player_v.Py), float64(hx), float64(hy), float64(ra))
				dof = 8
			} else { // Next Line
				rx += xo
				ry += yo
				dof += 1
			}
		}

		// Check Vertical Lines
		dof = 0
		var disV = float32(1000000000)
		var vx = float32(player_v.Px)
		var vy = float32(player_v.Py)
		nTan := -math.Tan(float64(ra))

		// Looking Left
		if ra > P2 && ra < P3 {
			rx = float32(((int(player_v.Px) >> 6) << 6)) - float32(0.0001)
			ry = (player_v.Px-rx)*float32(nTan) + player_v.Py
			xo = -64
			yo = -xo * float32(nTan)
		}

		// Looking Right
		if ra < P2 || ra > P3 {
			rx = float32(((int(player_v.Px) >> 6) << 6)) + float32(64)
			ry = (player_v.Px-rx)*float32(nTan) + player_v.Py
			xo = 64
			yo = -xo * float32(nTan)
		}

		// Looking Straight, Up or Down
		if ra == 0 || ra == math.Pi {
			rx = player_v.Px
			ry = player_v.Py
			dof = 8
		}

		for dof < 8 {
			mx = int(rx) >> 6
			my = int(ry) >> 6
			mp = my*maps.MAP_X + mx

			// Hit Wall
			if mp > 0 && mp < maps.MAP_X*maps.MAP_Y && map_v[mp] > 0 {
				vx = rx
				vy = ry
				disV = dist(float64(player_v.Px), float64(player_v.Py), float64(vx), float64(vy), float64(ra))
				dof = 8
			} else { // Next Line
				rx += xo
				ry += yo
				dof += 1
			}
		}

		// Which wall is closer

		col := color.RGBA{255, 0, 0, 255}
		if disV < disH {
			rx = vx
			ry = vy
			disT = disV
		}
		if disH < disV {
			rx = hx
			ry = hy
			disT = disH
			col = color.RGBA{150, 0, 0, 255}
		}

		// Draw Viewing Lines
		vector.StrokeLine(screen, player_v.Px+4, player_v.Py+4, rx, ry, 1, color.RGBA{0xFF, 0x00, 0x00, 0xFF}, false)

		// Draw 3d Walls
		var ca float32 = player_v.Pa - ra
		if ca < 0 {
			ca += 2 * math.Pi
		}
		if ca > 2*math.Pi {
			ca -= 2 * math.Pi
		}

		// Fix Fisheye
		disT = disT * float32(math.Cos(float64(ca)))

		var lineH float32 = (maps.MAP_S * 320) / disT

		if lineH > 320 {
			lineH = 320
		}

		var lineO float32 = 160 - lineH/2

		sliceW := float32(480) / float32(RAYS) // pick your screen width
		x := float32(r)*sliceW + 530

		vector.StrokeLine(
			screen,
			x,
			lineO,
			x,
			lineH+lineO,
			sliceW,
			col,
			false,
		)

		// ra += DR
		ra += FOV / float32(RAYS)
		if ra < 0 {
			ra += 2 * math.Pi
		}
		if ra > 2*math.Pi {
			ra -= 2 * math.Pi
		}
	}
}
