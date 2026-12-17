package bitwise

import (
	"time"

	"github.com/gdamore/tcell/v3"
	"github.com/gdamore/tcell/v3/color"
)

type gridStyle struct {
	deadGlyph string
	liveGlyph string
	defStyle  tcell.Style
}

var gs = gridStyle{
	deadGlyph: ".",
	liveGlyph: "◆",
	defStyle: tcell.StyleDefault.
		Background(color.Black).
		Foreground(color.White),
}

type renderer struct {
	screen tcell.Screen
	engine Engine
}

func initScreen() (tcell.Screen, error) {
	screen, err := tcell.NewScreen()
	if err != nil {
		return nil, err
	}
	if err := screen.Init(); err != nil {
		return nil, err
	}
	return screen, nil
}

func newRenderer(e Engine, s tcell.Screen) (*renderer, error) {
	s.EnableMouse()
	s.Clear()

	return &renderer{
		screen: s,
		engine: e,
	}, nil
}

func (r *renderer) cleanup() {
	maybePanic := recover()
	r.screen.Fini()

	if maybePanic != nil {
		panic(maybePanic)
	}
}

func (r *renderer) drawLive(x, y int) {
	r.screen.Put(x, y, gs.liveGlyph, gs.defStyle)
}

func (r *renderer) drawDead(x, y int) {
	r.screen.Put(x, y, gs.deadGlyph, gs.defStyle)
}

func (r *renderer) drawGrid() {
	width, height := r.screen.Size()
	for x := range width {
		for y := range height {
			r.drawDead(x, y)
		}
	}
}

func (r *renderer) initGame() {
	r.drawGrid()
	r.screen.Show()
}

func (r *renderer) drawLiving(data []uint64) {
	for idx, word := range data {
		for bit := range uint64(64) {
			mask := uint64(1) << bit
			x, y := r.engine.revertIndex(idx, bit)
			if word&mask != 0 {
				r.drawLive(x, y)
			} else {
				r.drawDead(x, y)
			}
		}
	}
}

func (r *renderer) eventDispatcher(ls *loopState, ev tcell.Event) bool {
	switch ev := ev.(type) {
	case *tcell.EventKey:
		if ev.Key() == tcell.KeyEscape {
			return true
		}
	case *tcell.EventMouse:
		if ev.Buttons() == tcell.ButtonPrimary {
			now := time.Now()
			x, y := ev.Position()

			if now.Sub(ls.lastClickTime) <= ls.dblClickDelay &&
				(x == ls.lastX && y == ls.lastY) {
				// NOTE: 2d index -> 1d index -> remove cell
				r.engine.setZero(x, y)
				r.drawDead(x, y)
			} else {
				// NOTE: 2d index -> 1d index -> draw cell
				r.engine.setOne(x, y)
				r.drawLive(x, y)
			}
			// r.drawLiving(r.engine.data())
			r.screen.Show()
			ls.lastClickTime = now
			ls.lastX = x
			ls.lastY = y
		}
	}
	return false
}

func (r *renderer) runGameLoop(ls *loopState) {
	for {
		select {
		case <-ls.ticker.C:
			r.handleTick(ls)

		case ev := <-r.screen.EventQ():
			if r.eventDispatcher(ls, ev) {
				return
			}
		}
	}
}

func (r *renderer) handleTick(ls *loopState) {
	if !ls.running {
		return
	}

	next := r.engine.nextGen()
	r.drawLiving(next)
	// TODO: stop when there are no living cells
	r.screen.Show()
}
