package main

import (
	"fmt"
	"image"
	"image/png"
	"log"
	"os"
	"runtime"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/qbradq/ultimatum/internal/command"
)

const (
	screenWidth  = 640
	screenHeight = 360
)

type Game struct {
	windowScale     int
	showMetrics     bool
	offscreen       *ebiten.Image
	takeScreenshot  bool
	startupCommands []string
}

func NewGame() *Game {
	return &Game{
		windowScale:     1,
		offscreen:       ebiten.NewImage(screenWidth, screenHeight),
		startupCommands: []string{"echo Hello, Command Line!", "quit"},
	}
}

func (g *Game) Update() error {
	// Execute startup commands
	if len(g.startupCommands) > 0 {
		cmdLine := g.startupCommands[0]
		g.startupCommands = g.startupCommands[1:]
		if err := command.ParseAndExecute(cmdLine); err != nil {
			if err == command.ErrQuit {
				return ebiten.Termination
			}
			log.Printf("command error: %v", err)
		}
		// If we still have startup commands, we might want to run them all in one frame
		// or spread them out. The user asked to run them "When the program is done initializing".
		// Running one per frame is fine, or we can loop here.
		// Given "quit" is likely last, one per frame is safe enough for visual feedback if echo prints to console.
		// However, to ensure they all run before "quit" potentially closes the details,
		// let's run all of them if the first one wasn't quit.
		for len(g.startupCommands) > 0 {
			cmdLine = g.startupCommands[0]
			g.startupCommands = g.startupCommands[1:]
			if err := command.ParseAndExecute(cmdLine); err != nil {
				if err == command.ErrQuit {
					return ebiten.Termination
				}
				log.Printf("command error: %v", err)
			}
		}
	}

	// Window scaling
	if inpututil.IsKeyJustPressed(ebiten.KeyF9) {
		if g.windowScale > 1 {
			g.windowScale--
			ebiten.SetWindowSize(screenWidth*g.windowScale, screenHeight*g.windowScale)
		}
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyF11) {
		if g.windowScale < 6 {
			g.windowScale++
			ebiten.SetWindowSize(screenWidth*g.windowScale, screenHeight*g.windowScale)
		}
	}

	// Fullscreen toggle
	if inpututil.IsKeyJustPressed(ebiten.KeyF10) {
		ebiten.SetFullscreen(!ebiten.IsFullscreen())
	}

	// Metrics toggle
	if inpututil.IsKeyJustPressed(ebiten.KeyF12) {
		g.showMetrics = !g.showMetrics
	}

	// Screenshot
	if inpututil.IsKeyJustPressed(ebiten.KeyPrintScreen) {
		g.takeScreenshot = true
	}

	return nil
}

func (g *Game) saveScreenshot() error {
	for i := 0; i < 1000; i++ {
		filename := fmt.Sprintf("screenshot-%03d.png", i)
		if _, err := os.Stat(filename); os.IsNotExist(err) {
			f, err := os.Create(filename)
			if err != nil {
				return err
			}
			defer f.Close()

			// Read pixels from offscreen image
			bounds := g.offscreen.Bounds()
			width, height := bounds.Dx(), bounds.Dy()
			rgba := image.NewRGBA(image.Rect(0, 0, width, height))
			g.offscreen.ReadPixels(rgba.Pix)

			return png.Encode(f, rgba)
		}
	}
	return fmt.Errorf("too many screenshots")
}

func (g *Game) Draw(screen *ebiten.Image) {
	// Clear the offscreen image
	g.offscreen.Clear()

	// Draw metrics if enabled
	if g.showMetrics {
		var m runtime.MemStats
		runtime.ReadMemStats(&m)
		msg := fmt.Sprintf(` FPS   %0.2f
 TPS  %0.2f
ALLOC %0.2f
TOTAL %0.2f
SYSTM  %0.2f
`, ebiten.ActualFPS(), ebiten.ActualTPS(), float64(m.Alloc)/1024/1024, float64(m.TotalAlloc)/1024/1024, float64(m.Sys)/1024/1024)
		ebitenutil.DebugPrint(g.offscreen, msg)
	}

	// Draw offscreen to screen
	screen.DrawImage(g.offscreen, nil)

	// Handle screenshot
	if g.takeScreenshot {
		if err := g.saveScreenshot(); err != nil {
			log.Printf("failed to save screenshot: %v", err)
		}
		g.takeScreenshot = false
	}
}

func (g *Game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return screenWidth, screenHeight
}

func main() {
	ebiten.SetWindowSize(screenWidth, screenHeight)
	ebiten.SetWindowTitle("Ultimatum")
	if err := ebiten.RunGame(NewGame()); err != nil {
		log.Fatal(err)
	}
}
