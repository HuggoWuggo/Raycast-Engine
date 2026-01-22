package main

import (
	// Mis Libs
	"image/color"
	"log"
	"math"

	// Custom Libs
	"github.com/HuggoWuggo/GoGame/maps"
	"github.com/HuggoWuggo/GoGame/player"
	"github.com/HuggoWuggo/GoGame/raycaster"

	// Text Ebiten
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

const (
	SCREEN_WIDTH  = 1024
	SCREEN_HEIGHT = 512
	MIDDLE_W      = SCREEN_WIDTH / 2
	MIDDLE_H      = SCREEN_HEIGHT / 2
)

var (
	player_s player.Player
)

type Game struct {
	keys []ebiten.Key
}

func (g *Game) Update() error {
	// Get Pressed Keys
	g.keys = inpututil.AppendPressedKeys(g.keys[:0])

	// Check Keys
	for _, k := range g.keys {
		if k == ebiten.KeyW {
			player_s.Move(&[2]int{0, 1})
		} else if k == ebiten.KeyA {
			player_s.Move(&[2]int{-1, 0})
		} else if k == ebiten.KeyS {
			player_s.Move(&[2]int{0, -1})
		} else if k == ebiten.KeyD {
			player_s.Move(&[2]int{1, 0})
		}
	}

	return nil
}

func (g *Game) Draw(screen *ebiten.Image) {
	// Fill Screen
	screen.Fill(color.RGBA{0x00, 0xFF, 0xFF, 0xFF})
	maps.DrawMap2D(screen)
	raycaster.DrawRays2D(screen, &player_s, maps.MAP_1)
	player_s.Draw(screen)
}

func (g *Game) Layout(outsideWidth, outsideHeight int) (screenWidth, screenHeight int) {
	return SCREEN_WIDTH, SCREEN_HEIGHT
}

func init() {
	// var err error

	// Init player_s
	player_s = player.Player{
		Px:  300,
		Py:  300,
		W:   8,
		H:   8,
		Pdx: float32(math.Cos(0)) * 5,
		Pdy: float32(math.Sin(0)) * 5,
	}
}

func main() {
	ebiten.SetWindowSize(SCREEN_WIDTH, SCREEN_HEIGHT)
	ebiten.SetWindowTitle("Hello, World!")
	ebiten.SetWindowResizingMode(ebiten.WindowResizingModeDisabled)
	ebiten.SetWindowSizeLimits(SCREEN_WIDTH, SCREEN_HEIGHT, SCREEN_WIDTH, SCREEN_HEIGHT)
	if err := ebiten.RunGame(&Game{}); err != nil {
		log.Fatal(err)
	}
}
