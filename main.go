package main

import (
	"flag"
	"fmt"
	"log"
	"math/rand"
	"time"

	"github.com/gdamore/tcell/v2"
)

const (
	infoAreaWidth    = 67
	defaultBoidCount = 100
	defaultFPS       = 30
	maxBoids         = 1000
	minWidth         = 80
	minHeight        = 10
)

// version is set at build time, e.g. -ldflags "-X main.version=v0.1.0".
var version = "dev"

func main() {
	boidCount := flag.Int("n", defaultBoidCount, "starting number of boids")
	flag.IntVar(boidCount, "boids", defaultBoidCount, "starting number of boids (same as -n)")
	fps := flag.Int("fps", defaultFPS, "simulation frames per second")
	showVersion := flag.Bool("version", false, "print version and exit")
	flag.BoolVar(showVersion, "v", false, "print version and exit (same as --version)")
	flag.Parse()

	if *showVersion {
		fmt.Println(version)
		return
	}

	switch {
	case *boidCount < 0:
		*boidCount = 0
	case *boidCount > maxBoids:
		*boidCount = maxBoids
	}
	if *fps < 1 {
		*fps = defaultFPS
	}

	screen, err := tcell.NewScreen()
	if err != nil {
		log.Fatalf("Failed to create screen: %v", err)
	}
	if err := screen.Init(); err != nil {
		log.Fatalf("Failed to initialize screen: %v", err)
	}
	defer screen.Fini()

	screen.EnableMouse()
	info := GatherInfo()

	width, height := screen.Size()
	boidPaneWidth := width - infoAreaWidth

	spawnWidth := boidPaneWidth
	if spawnWidth < 10 {
		spawnWidth = 10
	}

	var flock []*Boid
	for range *boidCount {
		b := &Boid{
			Position: Vector2D{X: rand.Float64() * float64(spawnWidth), Y: rand.Float64() * float64(height)},
			Velocity: Vector2D{X: (rand.Float64() * 2) - 1, Y: (rand.Float64() * 2) - 1},
			Type:     NormalBoid,
		}
		flock = append(flock, b)
	}

	eventChan := make(chan tcell.Event)
	go func() {
		for {
			eventChan <- screen.PollEvent()
		}
	}()

	ticker := time.NewTicker(time.Second / time.Duration(*fps))
	defer ticker.Stop()

	infoTicker := time.NewTicker(dynamicInfoRefresh)
	defer infoTicker.Stop()

	hasUi := true
	paused := false

	for {
		select {
		case ev := <-eventChan:
			switch ev := ev.(type) {
			case *tcell.EventKey:
				if ev.Key() == tcell.KeyEscape || ev.Key() == tcell.KeyCtrlC {
					return
				}

				if ev.Key() == tcell.KeyRune && (ev.Rune() == 'q' || ev.Rune() == 'Q') {
					return
				}

				if ev.Key() == tcell.KeyRune && (ev.Rune() == 'p' || ev.Rune() == 'P' || ev.Rune() == ' ') {
					paused = !paused
				}

				if ev.Key() == tcell.KeyRune && ev.Rune() == 'r' {
					flock = nil
					for range *boidCount {
						b := &Boid{
							Position: Vector2D{X: rand.Float64() * float64(boidPaneWidth), Y: rand.Float64() * float64(height)},
							Velocity: Vector2D{X: (rand.Float64() * 2) - 1, Y: (rand.Float64() * 2) - 1},
							Type:     NormalBoid,
						}
						flock = append(flock, b)
					}
				}

				if ev.Key() == tcell.KeyRune && ev.Rune() == 'h' {
					hasUi = !hasUi
				}

			case *tcell.EventMouse:
				x, y := ev.Position()
				button := ev.Buttons()
				if x > boidPaneWidth {
					continue
				}

				if len(flock) >= maxBoids {
					continue
				}

				relX := x
				if button == tcell.Button1 {
					newBoid := &Boid{
						Position: Vector2D{X: float64(relX), Y: float64(y)},
						Velocity: Vector2D{X: (rand.Float64() * 2) - 1, Y: (rand.Float64() * 2) - 1},
					}

					flock = append(flock, newBoid)
				}

				if button == tcell.Button2 {
					newBoid := &Boid{
						Position: Vector2D{X: float64(relX), Y: float64(y)},
						Velocity: Vector2D{X: (rand.Float64() * 2) - 1, Y: (rand.Float64() * 2) - 1},
						Type:     PredatorBoid,
					}

					flock = append(flock, newBoid)
				}
			}

		case <-infoTicker.C:
			RefreshDynamicInfo(info)

		case <-ticker.C:
			screen.Clear()
			width, height = screen.Size()
			boidPaneWidth = width - infoAreaWidth

			if width < minWidth || height < minHeight {
				warnStyle := tcell.StyleDefault.Foreground(tcell.ColorRed).Bold(true)
				msg := fmt.Sprintf("Terminal too small (%dx%d). Need at least %dx%d.", width, height, minWidth, minHeight)
				msgX := max(0, width/2-len(msg)/2)
				DrawText(screen, msgX, height/2, warnStyle, msg)
				hint := "Resize terminal to continue."
				hintX := max(0, width/2-len(hint)/2)
				if height/2+1 < height {
					DrawText(screen, hintX, height/2+1, tcell.StyleDefault.Foreground(tcell.ColorWhite), hint)
				}
				screen.Show()
				continue
			}

			for _, b := range flock {
				if b.IsDead {
					continue
				}

				if !paused {
					b.Update(boidPaneWidth, height, flock)
				}
				b.Draw(screen)
			}

			var survivors []*Boid
			for _, b := range flock {
				if !b.IsDead {
					survivors = append(survivors, b)
				}
			}
			flock = survivors

			drawInfo(screen, info, width-infoAreaWidth, height)

			if hasUi {
				uiStyle := tcell.StyleDefault.Foreground(tcell.ColorYellow)
				count := fmt.Sprintf("Normal Boids: %v | Predators: %v", getNormalCount(flock), len(flock)-getNormalCount(flock))
				if paused {
					count += " | PAUSED"
				}
				DrawText(screen, 1, 0, uiStyle, count)
				controls := "Left Click: Spawn Boid | Right Click: Spawn Predator | space: Pause | r: Reset | h: hide ui | q: Quit"
				DrawText(screen, 1, height-1, uiStyle, controls)
			}

			screen.Show()
		}
	}
}

func drawInfo(screen tcell.Screen, info []InfoLine, width, height int) {
	labelStyle := tcell.StyleDefault.Foreground(tcell.ColorYellow).Bold(true)
	valueStyle := tcell.StyleDefault.Foreground(tcell.ColorWhite)

	row := height/2 - len(info)/2
	if row < 0 {
		row = 0
	}

	for _, line := range info {
		DrawText(screen, width+4, row, labelStyle, line.Label)
		DrawText(screen, width+16, row, valueStyle, line.Value)
		row++
	}
}

func DrawText(screen tcell.Screen, x, y int, style tcell.Style, text string) {
	for i, char := range text {
		screen.SetContent(x+i, y, char, nil, style)
	}
}

func getNormalCount(flock []*Boid) (normalCount int) {
	for _, b := range flock {
		if b.Type == NormalBoid {
			normalCount++
		}
	}
	return
}
