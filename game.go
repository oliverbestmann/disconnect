package main

import (
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
)

const (
	scale = 2

	screenW = 480 * scale
	screenH = 854 * scale

	tps     = 60.0 * scale
	dt      = 1.0 / tps * scale
	lineGap = 52.0 * scale

	msgSize = 30.0 * scale
	sysSize = 24.0 * scale
	bigSize = 42.0 * scale

	// margin from the screen edge for left/right aligned messages.
	edgeMargin = 40.0 * scale

	// how long an act boundary takes to fade the screen empty.
	clearDur = 0.9 * scale

	// how long the last lines of an act linger before they start fading.
	clearHold = 1.3 * scale

	// composing speed for YOU messages, in characters per second.
	typeSpeed = 20.0 * scale
)

// shownMsg is a message currently drifting on screen.
type shownMsg struct {
	speaker   Speaker
	text      string
	decay     float64
	big       bool
	born      float64 // g.now when it appeared
	fadeStart float64 // g.now when it began fading out (0 = not fading)
}

type Game struct {
	now         float64
	idx         int     // next beat to reveal
	waitElapsed float64 // time spent waiting on the current auto beat

	msgs       []shownMsg
	animOffset float64 // current slide-up animation offset

	clearing   bool    // an act boundary is fading the screen empty
	clearStart float64 // g.now when the current clear began
	clearedIdx int     // beat index already cleared for (avoid re-triggering)

	composing    bool    // a YOU message is being typed out, awaiting send
	composeStart float64 // g.now when composing began

	started bool    // player has tapped at least once
	endTime float64 // g.now when the script finished (0 = not finished)
}

func NewGame() *Game {
	return &Game{clearedIdx: -1}
}

func (g *Game) reset() {
	*g = Game{clearedIdx: -1}
}

// tapped reports a fresh tap or click this frame (mouse or touch).
func (g *Game) tapped() bool {
	if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
		return true
	}
	return len(inpututil.AppendJustPressedTouchIDs(nil)) > 0
}

func (g *Game) reveal(b Beat) {
	if !b.Silent {
		g.msgs = append(g.msgs, shownMsg{
			speaker: b.Speaker,
			text:    b.Text,
			decay:   b.Decay,
			big:     b.Big,
			born:    g.now,
		})
		g.animOffset = lineGap // start the new line low, slide it up
	}
	g.idx++
	g.waitElapsed = 0
}

func (g *Game) Update() error {
	g.now += dt
	g.animOffset += (0 - g.animOffset) * 0.18 // ease toward rest

	tap := g.tapped()
	if tap {
		g.started = true
	}

	// Finished: let the silence sit, then allow a tap to begin again.
	if g.idx >= len(script) {
		if g.endTime == 0 {
			g.endTime = g.now
		}
		if tap && g.now-g.endTime > 2.5 {
			g.reset()
		}
		return nil
	}

	b := script[g.idx]

	// Act boundary: let the last lines linger, then fade out and start fresh.
	if b.Clear && g.clearedIdx != g.idx {
		if !g.clearing {
			g.clearing = true
			g.clearStart = g.now
		}
		if g.now-g.clearStart < clearHold {
			return nil // hold on the moment
		}
		for i := range g.msgs {
			if g.msgs[i].fadeStart == 0 {
				g.msgs[i].fadeStart = g.now
			}
		}
		if g.now-(g.clearStart+clearHold) < clearDur {
			return nil
		}
		g.msgs = g.msgs[:0]
		g.clearing = false
		g.clearedIdx = g.idx
	}

	if b.Tap {
		// A tap that sends nothing (silence) — no composing.
		if b.Silent {
			if tap {
				g.reveal(b)
			}
			return nil
		}

		// Two steps: a tap starts the typing, then a tap sends it.
		if !g.composing {
			if tap {
				g.composing = true
				g.composeStart = g.now
			}
			return nil
		}
		full := len([]rune(b.Text))
		typed := int((g.now - g.composeStart) * typeSpeed)
		if tap {
			if typed < full {
				// still typing: a tap completes it instantly
				g.composeStart = g.now - float64(full)/typeSpeed
			} else {
				// fully typed: send it up into the history
				g.composing = false
				g.reveal(b)
				g.msgs[len(g.msgs)-1].born = g.now - 0.35 // already visible, just slide
			}
		}
		return nil
	}

	// Auto beat: wait, then reveal on its own.
	g.waitElapsed += dt
	if g.waitElapsed >= b.Delay.Seconds() {
		g.reveal(b)
	}
	return nil
}

// progress is 0..1 through the whole script, driving the background blend.
func (g *Game) progress() float64 {
	return clamp01(float64(g.idx) / float64(len(script)))
}

func (g *Game) Draw(screen *ebiten.Image) {
	bg := colBGStart.lerp(colBGEnd, g.progress())
	screen.Fill(bg.nrgba())

	centerY := screenH * 0.46

	// Draw the message stack: newest near center, older drifting up and fading.
	// animOffset is applied to the whole stack so history eases up together.
	for i, m := range g.msgs {
		rel := float64(len(g.msgs) - 1 - i) // 0 = newest
		y := centerY - rel*lineGap + g.animOffset

		alpha := math.Pow(0.4, rel)               // older = dimmer -> few words shown
		alpha *= clamp01((g.now - m.born) / 0.35) // fade in
		if m.fadeStart != 0 {
			alpha *= clamp01(1 - (g.now-m.fadeStart)/clearDur) // act-clear fade out
		}
		if alpha < 0.02 {
			continue
		}

		size := msgSize
		x := screenW / 2.0
		align := text.AlignCenter
		switch m.speaker {
		case You:
			x = screenW - edgeMargin
			align = text.AlignEnd
		case Them:
			x = edgeMargin
			align = text.AlignStart
		case System:
			size = sysSize
			if m.big {
				size = bigSize
			}
		}

		col := speakerColor(m.speaker, m.decay)
		drawText(screen, m.text, face(size), x, y, col, alpha, align)
	}

	g.drawDraft(screen, centerY)
	g.drawTyping(screen, centerY)
	g.drawHint(screen)
}

// drawDraft renders the YOU message as it types out, with a cursor. It sits one
// line below the newest sent message, so sending slides it smoothly into place.
func (g *Game) drawDraft(screen *ebiten.Image, centerY float64) {
	if g.idx >= len(script) || g.clearing {
		return
	}
	b := script[g.idx]
	if !b.Tap || b.Silent {
		return
	}
	full := []rune(b.Text)
	typed := 0
	if g.composing {
		typed = int((g.now - g.composeStart) * typeSpeed)
		if typed > len(full) {
			typed = len(full)
		}
		if typed < 0 {
			typed = 0
		}
	}

	shown := string(full[:typed])
	ready := g.composing && typed >= len(full)

	y := centerY + lineGap
	col := speakerColor(You, b.Decay)
	f := face(msgSize)

	// Reserve a fixed slot for the cursor and draw it separately, so blinking
	// only changes its alpha — the word itself never shifts.
	cw, _ := text.Measure("|", f, 0)
	drawText(screen, shown, f, screenW-edgeMargin-cw, y, col, 1, text.AlignEnd)

	// Blink while inviting the first tap, and again once ready to send;
	// steady while actively typing.
	cursorAlpha := 1.0
	if (!g.composing || ready) && math.Mod(g.now, 0.9) > 0.45 {
		cursorAlpha = 0
	}
	drawText(screen, "|", f, screenW-edgeMargin, y, col, cursorAlpha, text.AlignEnd)
}

// drawTyping shows a pulsing "..." while THEM is (supposedly) replying. It
// appears a moment after the wait begins, and on a long pause fades out again
// before the reply lands — they were typing, then went quiet.
func (g *Game) drawTyping(screen *ebiten.Image, centerY float64) {
	if g.idx >= len(script) {
		return
	}
	b := script[g.idx]
	if b.Tap || b.Speaker != Them {
		return
	}

	delay := b.Delay.Seconds()
	const appear = 0.7 // wait before the dots show
	start := appear
	end := delay - 0.5 // go quiet a little before the reply
	if end > start+2.2 {
		end = start + 2.2 // cap: long pauses fall silent
	}
	if g.waitElapsed < start || g.waitElapsed > end {
		return
	}

	fadeIn := clamp01((g.waitElapsed - start) / 0.3)
	fadeOut := clamp01((end - g.waitElapsed) / 0.4)
	env := math.Min(fadeIn, fadeOut)
	pulse := (0.35 + 0.3*math.Sin(g.now*5)) * env

	y := centerY + lineGap
	drawText(screen, "...", face(msgSize), edgeMargin, y, colThem.lerp(colLost, 0.4), pulse, text.AlignStart)
}

// drawHint nudges the player to tap, before they ever have, and once more at
// the very end.
func (g *Game) drawHint(screen *ebiten.Image) {
	var txt string
	switch {
	case !g.started:
		txt = "tap"
	case g.endTime != 0 && g.now-g.endTime > 3:
		txt = "tap to begin again"
	default:
		return
	}
	pulse := 0.2 + 0.2*math.Sin(g.now*2.5)
	drawText(screen, txt, face(sysSize), screenW/2.0, screenH-70, colLost, pulse, text.AlignCenter)
}

func (g *Game) Layout(int, int) (int, int) {
	return screenW, screenH
}

func drawText(dst *ebiten.Image, s string, f text.Face, x, y float64, col RGB, alpha float64, align text.Align) {
	op := &text.DrawOptions{}
	op.GeoM.Translate(x, y)
	op.PrimaryAlign = align
	op.SecondaryAlign = text.AlignCenter
	c := col.nrgba()
	op.ColorScale.ScaleWithColor(color.NRGBA{R: c.R, G: c.G, B: c.B, A: 255})
	op.ColorScale.ScaleAlpha(float32(clamp01(alpha)))
	text.Draw(dst, s, f, op)
}
