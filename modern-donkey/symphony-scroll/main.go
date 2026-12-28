package main

import (
	"bytes"
	_ "embed"
	"encoding/binary"
	"fmt"
	"image/color"
	"log"
	"math"
	"os"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/audio"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/sinshu/go-meltysynth/meltysynth"
	"modern-donkey/chamber"
)

//go:embed GeneralUser-GS.sf2
var sf2Bytes []byte

const (
	screenW    = 1280
	screenH    = 720
	playheadX  = 200.0
	scrollVX   = -185.0
	sampleRate = chamber.SampleRate
)

type nSpec struct {
	step int
	dur  int // 0=16th, 1=8th, 2=quarter, 3=half, 4=whole
}

var quartetScore = [][]nSpec{
	// M0-3: Intimate Solo Cello exposition
	{{7, 4}, {4, 0}, {5, 0}, {-1, 1}, {7, 0}, {5, 0}, {4, 0}, {9, 4}},
	{{-1, 1}, {9, 4}, {4, 0}, {5, 0}, {7, 0}, {-1, 0}, {5, 0}, {7, 0}, {11, 3}},
	{{10, 4}, {3, 0}, {5, 0}, {7, 0}, {5, 0}, {-1, 1}, {3, 0}, {5, 0}, {12, 3}},
	{{11, 4}, {-1, 1}, {4, 0}, {6, 0}, {8, 0}, {6, 0}, {4, 0}, {14, 4}},
	// M4-7: Dark velvety Viola answers with Cello resonant pedal + pizzicato heartbeat
	{{14, 3}, {12, 1}, {11, 1}, {10, 3}, {-1, 1}, {9, 1}, {7, 1}, {9, 4}},
	{{11, 3}, {10, 1}, {9, 1}, {7, 3}, {-1, 1}, {5, 0}, {4, 0}, {7, 4}},
	{{9, 0}, {10, 0}, {11, 0}, {12, 0}, {14, 3}, {-1, 1}, {12, 1}, {11, 1}, {9, 3}},
	{{11, 3}, {9, 1}, {7, 1}, {6, 3}, {-1, 2}, {4, 2}, {7, 4}},
	// M8-15: Singing 8-measure Solo Violin
	{{7, 3}, {9, 1}, {11, 2}, {10, 2}, {9, 3}, {-1, 1}},
	{{11, 2}, {12, 1}, {14, 2}, {12, 1}, {11, 2}, {9, 4}},
	{{7, 2}, {8, 1}, {9, 1}, {11, 3}, {9, 1}, {7, 2}, {6, 3}},
	{{4, 2}, {6, 1}, {7, 1}, {9, 2}, {11, 2}, {12, 3}, {-1, 1}},
	{{14, 3}, {12, 1}, {11, 1}, {10, 2}, {9, 2}, {11, 4}},
	{{12, 2}, {11, 1}, {9, 1}, {7, 2}, {5, 2}, {4, 4}},
	{{6, 2}, {7, 1}, {9, 1}, {11, 2}, {9, 1}, {7, 1}, {6, 3}},
	{{7, 4}, {-1, 2}, {9, 2}, {11, 4}},
	// M16-25: Quartet build (Violin rests M18-21)
	{{4, 0}, {5, 0}, {7, 0}, {5, 0}, {4, 0}, {5, 0}, {7, 1}, {9, 2}},
	{{5, 0}, {7, 0}, {9, 0}, {7, 0}, {5, 0}, {7, 0}, {9, 1}, {11, 2}},
	{{7, 0}, {9, 0}, {11, 0}, {9, 0}, {7, 0}, {9, 0}, {11, 1}, {12, 2}},
	{{9, 1}, {11, 1}, {12, 2}, {14, 2}, {12, 1}, {11, 1}, {9, 3}},
	{{7, 0}, {9, 0}, {10, 0}, {11, 0}, {12, 2}, {11, 1}, {9, 1}, {7, 3}},
	{{11, 2}, {12, 1}, {14, 1}, {12, 2}, {11, 1}, {9, 1}, {11, 3}},
	{{9, 0}, {11, 0}, {12, 0}, {14, 0}, {12, 1}, {11, 1}, {9, 2}, {7, 2}},
	{{11, 3}, {12, 1}, {14, 2}, {11, 2}, {9, 4}},
	{{7, 1}, {9, 1}, {11, 1}, {12, 1}, {14, 3}, {12, 1}, {11, 2}},
	{{9, 2}, {11, 1}, {12, 1}, {14, 4}, {-1, 1}},
	// M26-33: Full String Quartet climax
	{{14, 0}, {12, 0}, {14, 0}, {12, 0}, {11, 1}, {12, 1}, {14, 3}, {11, 2}},
	{{12, 0}, {11, 0}, {12, 0}, {11, 0}, {9, 1}, {11, 1}, {12, 3}, {9, 2}},
	{{14, 1}, {12, 1}, {11, 1}, {9, 1}, {11, 0}, {12, 0}, {14, 0}, {12, 0}, {14, 4}},
	{{11, 2}, {14, 2}, {12, 1}, {11, 1}, {9, 2}, {7, 3}},
	{{9, 0}, {11, 0}, {12, 0}, {14, 0}, {12, 1}, {14, 1}, {11, 2}, {9, 2}},
	{{14, 3}, {12, 1}, {11, 1}, {9, 2}, {7, 2}, {11, 4}},
	{{12, 2}, {11, 1}, {9, 1}, {7, 2}, {6, 2}, {4, 3}},
	{{7, 4}, {9, 2}, {11, 2}, {14, 4}},
	// M34-39: Lyrical wind-down (Violin rests M34-37)
	{{11, 3}, {9, 2}, {7, 3}, {-1, 1}},
	{{9, 3}, {7, 2}, {6, 3}, {-1, 1}},
	{{7, 4}, {4, 3}, {-1, 2}},
	{{6, 3}, {4, 3}, {2, 4}},
	{{4, 4}, {-1, 2}, {0, 4}},
	{{0, 4}, {-1, 3}},
	// M40-42: Lonely solo Violin walk-down (A4 -> Ab4 -> G4) with G4 -> F4 finger slide on M42
	{{7, 4}, {-1, 4}},
	{{7, 4}, {-1, 4}},
	{{7, 4}, {-1, 4}},
	// M43-56: F-minor reprise & grand quartet crescendo (Violin rests M47-51)
	{{4, 2}, {5, 1}, {7, 1}, {9, 3}, {7, 1}, {5, 1}, {4, 2}},
	{{5, 1}, {7, 1}, {9, 2}, {11, 2}, {9, 1}, {7, 1}, {5, 3}},
	{{7, 0}, {9, 0}, {11, 0}, {9, 0}, {7, 2}, {5, 1}, {4, 1}, {7, 3}},
	{{9, 2}, {11, 1}, {12, 1}, {14, 3}, {12, 1}, {11, 1}, {9, 2}},
	{{11, 0}, {12, 0}, {14, 0}, {12, 0}, {11, 1}, {9, 1}, {7, 2}, {5, 2}},
	{{7, 3}, {9, 1}, {11, 1}, {12, 2}, {11, 2}, {9, 3}},
	{{4, 0}, {5, 0}, {7, 0}, {5, 0}, {4, 1}, {7, 1}, {9, 2}, {11, 2}},
	{{12, 2}, {11, 1}, {9, 1}, {7, 2}, {6, 2}, {4, 3}},
	{{9, 1}, {11, 1}, {12, 2}, {14, 2}, {12, 1}, {11, 1}, {9, 3}},
	{{14, 0}, {12, 0}, {11, 0}, {9, 0}, {11, 2}, {9, 2}, {7, 3}},
	{{7, 2}, {9, 1}, {11, 1}, {12, 3}, {11, 1}, {9, 1}, {7, 2}},
	{{11, 3}, {9, 2}, {7, 1}, {5, 1}, {4, 3}, {-1, 1}},
	{{4, 0}, {5, 0}, {7, 0}, {9, 0}, {11, 2}, {12, 2}, {14, 3}},
	{{12, 1}, {11, 1}, {9, 2}, {7, 2}, {5, 1}, {4, 1}, {7, 3}},
	// M57-64: Intimate, lushly sustained solo Violin ending
	{{9, 2}, {11, 1}, {12, 1}, {14, 3}, {11, 2}, {9, 2}},
	{{11, 3}, {9, 1}, {7, 1}, {5, 2}, {4, 2}, {2, 3}},
	{{4, 3}, {5, 2}, {7, 3}, {-1, 1}},
	{{7, 3}, {4, 2}, {2, 3}, {-1, 1}},
	{{4, 4}, {0, 4}, {-1, 2}},
	{{0, 4}, {-1, 4}},
	{{2, 4}, {0, 4}, {-1, 2}},
	{{0, 4}, {-1, 4}},
}

type noteEvt struct {
	x, y          float64
	ch            chamber.InstrumentID
	midi          int32
	dur           int
	vel           int32
	slurred       bool
	isRestRelease bool
	scale         float64
	played        bool
	hit           bool
	flash         int
	soloWalk      bool
	pitchDropM41  bool
}

type app struct {
	ctx       *audio.Context
	player    *audio.Player
	ens       *chamber.Ensemble
	stream    []noteEvt
	measure   int
	paused    bool
	finished  bool
	elapsed   float64
	fadeGain  float64
	restGap   float64
	dropTicks int
	dropping  bool
}

func (a *app) spawnMeasure() {
	melodyMidi := [15]int32{57, 59, 60, 62, 64, 65, 67, 69, 71, 72, 74, 76, 77, 79, 81}
	durGap := [5]float64{34, 54, 82, 118, 158}
	durScale := [5]float64{0.62, 0.82, 1.02, 1.26, 1.50}
	durTicks := [5]int{24, 38, 56, 86, 128}
	durVel := [5]int32{82, 86, 90, 95, 98}

	xr := 0.0
	for _, nt := range a.stream {
		if nt.x > xr {
			xr = nt.x
		}
	}
	if a.measure >= len(quartetScore) && len(a.stream) == 0 {
		if a.fadeGain == 0 {
			a.fadeGain = 1.0
		}
		a.fadeGain -= 1.0 / 210.0
		if a.fadeGain <= 0 {
			a.fadeGain = 0
			a.finished = true
			if a.player != nil {
				a.player.SetVolume(0)
				a.player.Pause()
			}
			a.ens.HardStopAll()
		} else if a.player != nil {
			a.player.SetVolume(a.fadeGain)
		}
		return
	}
	if a.measure >= len(quartetScore) {
		return
	}

	curX := math.Max(screenW+40, xr+24+a.restGap)
	if xr == 0 {
		curX = playheadX + 46
	}
	a.restGap = 0
	m := a.measure
	a.measure++

	// Dynamic arc across 65 measures
	if m >= 43 && m <= 56 {
		vol := int32(112 + (m - 43))
		if vol > 127 {
			vol = 127
		}
		for ch := chamber.InstrumentID(0); ch < 4; ch++ {
			a.ens.SetVolume(ch, vol)
		}
	} else if m >= 26 && m <= 33 {
		for ch := chamber.InstrumentID(0); ch < 4; ch++ {
			a.ens.SetVolume(ch, 122)
		}
	} else {
		a.ens.SetVolume(chamber.InstViolin, 118)
		a.ens.SetVolume(chamber.InstViola, 116)
		a.ens.SetVolume(chamber.InstCello, 118)
		a.ens.SetVolume(chamber.InstContrabass, 118)
	}

	if m >= 40 && m <= 42 {
		walkMidi := [3]int32{69, 68, 67}
		hold := 160
		if m == 42 {
			hold = 220
		}
		a.stream = append(a.stream, noteEvt{
			x: curX, y: 270 + float64(m-40)*18, ch: chamber.InstViolin, midi: walkMidi[m-40],
			dur: hold, vel: 94, scale: 1.7, soloWalk: true, pitchDropM41: m == 42,
		})
		a.restGap = 320
		if m == 42 {
			a.restGap = 420
		}
		return
	}

	leadCh := chamber.InstViolin
	switch {
	case m <= 3:
		leadCh = chamber.InstCello
	case m <= 7:
		leadCh = chamber.InstViola
	case m >= 18 && m <= 21:
		leadCh = chamber.InstCello
	case m >= 34 && m <= 37:
		leadCh = chamber.InstViola
	case m >= 47 && m <= 51:
		leadCh = chamber.InstCello
	}

	section := 0
	keyShift := int32(0)
	if m >= 43 && m < 50 {
		section = 1
		keyShift = -2
	} else if m >= 50 && m < 57 {
		section = 2
		keyShift = +2
	}
	chd := chamber.Progression(section)[m%8]

	afterRest := true
	prevStep := -1

	for k, ns := range quartetScore[m] {
		if ns.step < 0 {
			a.stream = append(a.stream, noteEvt{x: curX, y: 360, ch: leadCh, isRestRelease: true})
			curX += durGap[ns.dur] * 0.85
			afterRest = true
			continue
		}

		midi := melodyMidi[ns.step] + keyShift
		switch leadCh {
		case chamber.InstCello:
			midi -= 14
		case chamber.InstViola:
			midi -= 7
			if midi > 72 {
				midi -= 12
			}
		case chamber.InstViolin:
			if midi > 81 {
				midi -= 12
			}
		}

		slurred := !afterRest && prevStep >= 0 && math.Abs(float64(ns.step-prevStep)) <= 3 && ns.dur <= 2
		vel := durVel[ns.dur]
		if k == 0 {
			slurred = false
			vel += 4
		}
		if m >= 57 {
			vel -= 8
		}
		hold := durTicks[ns.dur]
		if m >= 57 {
			hold += 55
		}

		a.stream = append(a.stream, noteEvt{
			x: curX, y: 440 - float64(ns.step)*24.0, ch: leadCh, midi: midi,
			dur: hold, vel: vel, slurred: slurred, scale: durScale[ns.dur],
		})

		if m >= 4 && m <= 7 && k == 0 {
			a.stream = append(a.stream, noteEvt{
				x: curX, y: 530 - float64(m%8)*10.0, ch: chamber.InstCello, midi: chd.Bass + 12,
				dur: 210, vel: 86, scale: 1.35,
			})
		}
		if m >= 4 && m <= 7 && k%2 == 1 {
			a.stream = append(a.stream, noteEvt{
				x: curX, y: 470, ch: chamber.InstPizzicato, midi: chd.Viola,
				dur: 32, vel: 84, scale: 0.55,
			})
		}

		if m >= 16 && m <= 56 && !(m >= 40 && m <= 42) {
			if leadCh == chamber.InstViolin && (k == 0 || (k%3 == 0 && ns.dur >= 1)) && m < 56 {
				violaMidi := chd.Viola
				if k > 0 && midi > chd.Viola+5 {
					violaMidi = chd.Viola + 3
				} else if k > 0 && midi < chd.Viola {
					violaMidi = chd.Viola - 2
				}
				if violaMidi < 55 {
					violaMidi += 12
				}
				if violaMidi > 71 {
					violaMidi -= 12
				}
				a.stream = append(a.stream, noteEvt{
					x: curX, y: 430 - float64(ns.step)*14.0, ch: chamber.InstViola, midi: violaMidi,
					dur: durTicks[3], vel: 84, slurred: k > 0, scale: 0.95,
				})
			}

			if k%2 == 0 && m < 56 {
				bassNote := chd.Bass
				if k%4 == 2 {
					bassNote += 7
					if bassNote > 50 {
						bassNote -= 12
					}
				}
				celloNote := chd.Cello
				if k%4 == 2 {
					celloNote += 3
					if m >= 26 && m <= 33 {
						celloNote += 4
					}
				}
				a.stream = append(a.stream, noteEvt{
					x: curX, y: 590 - float64(m%8)*14.0, ch: chamber.InstContrabass, midi: bassNote,
					dur: durTicks[3] + 24, vel: 106, slurred: k > 0, scale: 1.25,
				})
				a.stream = append(a.stream, noteEvt{
					x: curX, y: 510 - float64(m%8)*14.0, ch: chamber.InstCello, midi: celloNote,
					dur: durTicks[2] + 24, vel: 92, slurred: k > 0, scale: 1.1,
				})
			}

			if ((m >= 16 && m <= 25) || (m >= 34 && m <= 37) || (m >= 46 && m <= 52)) && k%2 == 1 {
				a.stream = append(a.stream, noteEvt{
					x: curX, y: 470, ch: chamber.InstPizzicato, midi: chd.Viola,
					dur: 32, vel: 88, scale: 0.55,
				})
			}
		}

		if k == 0 && m >= 47 && m <= 55 {
			echoCh := chamber.InstrumentID(1 + (m-47)/3)
			echoMidi := int32(62-(m-47)%3) - int32(echoCh-1)*12
			if echoCh == chamber.InstContrabass && echoMidi < 31 {
				echoMidi += 12
			}
			a.stream = append(a.stream, noteEvt{
				x: curX, y: 360 + float64(echoCh)*64, ch: echoCh, midi: echoMidi,
				dur: 120, vel: 98, scale: 1.4,
			})
		}

		lilt := 1.0
		if ns.dur <= 1 {
			if k%2 == 0 {
				lilt = 1.05
			} else {
				lilt = 0.95
			}
		}
		curX += durGap[ns.dur] * lilt
		afterRest = false
		prevStep = ns.step
	}
	curX += 14
}

func (a *app) Update() error {
	if inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
		return ebiten.Termination
	}
	if inpututil.IsKeyJustPressed(ebiten.KeySpace) {
		a.paused = !a.paused
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyR) {
		a.stream = nil
		a.measure = 0
		a.elapsed = 0
		a.fadeGain = 0
		a.finished = false
		a.dropping = false
		a.dropTicks = 0
		if a.player != nil {
			a.player.SetVolume(1)
			a.player.Play()
		}
		a.ens.HardStopAll()
	}
	if a.paused {
		return nil
	}
	a.elapsed += 1.0 / 60.0

	a.ens.Tick()
	if a.dropping {
		a.dropTicks++
		if a.dropTicks > 40 {
			slew := 0.045
			if a.dropTicks > 56 {
				slew = 0.11
			}
			a.ens.ApplyPitchDrop(chamber.InstViolin, -8192, slew)
			a.ens.SetActiveTargetExpr(chamber.InstViolin, 78)
		}
	}

	xr := 0.0
	for _, nt := range a.stream {
		if nt.x > xr {
			xr = nt.x
		}
	}
	if xr < screenW+240 {
		a.spawnMeasure()
	}

	alive := a.stream[:0]
	for i := range a.stream {
		nt := &a.stream[i]
		nt.x += scrollVX / 60.0
		if !nt.hit && nt.x <= playheadX {
			nt.hit = true
			nt.flash = 14
		}
		if !nt.played && nt.x <= playheadX+8 {
			nt.played = true
			if nt.isRestRelease {
				a.ens.ReleaseSoft(nt.ch)
			} else {
				if nt.soloWalk {
					for oc := chamber.InstrumentID(1); oc < 5; oc++ {
						a.ens.ReleaseSoft(oc)
					}
				}
				if nt.pitchDropM41 {
					for oc := chamber.InstrumentID(1); oc < 5; oc++ {
						a.ens.ReleaseSoft(oc)
					}
					a.dropping = true
					a.dropTicks = 0
				} else if nt.ch == chamber.InstViolin {
					a.dropping = false
				}
				a.ens.Trigger(nt.ch, nt.midi, nt.vel, nt.dur, nt.slurred)
			}
		}
		if nt.flash > 0 {
			nt.flash--
		}
		if nt.x > -80 {
			alive = append(alive, *nt)
		}
	}
	a.stream = alive
	return nil
}

func (a *app) Draw(screen *ebiten.Image) {
	screen.Fill(color.RGBA{244, 238, 222, 255})
	for s := 0; s < 5; s++ {
		y := float32(220 + s*56)
		vector.StrokeLine(screen, 0, y, screenW, y, 1.5, color.RGBA{180, 168, 145, 255}, false)
	}
	vector.StrokeLine(screen, float32(playheadX), 80, float32(playheadX), 660, 4, color.RGBA{180, 48, 36, 200}, false)

	for _, nt := range a.stream {
		if nt.isRestRelease {
			continue
		}
		r := float32(14.0 * nt.scale)
		clr := chamber.Catalog[nt.ch].Color
		if nt.hit {
			clr = color.RGBA{218, 165, 32, 255}
			if nt.flash > 0 {
				r += float32(nt.flash) * 0.6
			}
		}
		vector.DrawFilledCircle(screen, float32(nt.x), float32(nt.y), r, clr, true)
	}
	status := fmt.Sprintf("SYMPHONY SCROLL  |  %.1fs  |  Measure %d/%d  |  SPACE: Pause  R: Restart  ESC: Quit", a.elapsed, a.measure, len(quartetScore))
	if a.measure >= len(quartetScore) && len(a.stream) == 0 {
		status = fmt.Sprintf("SYMPHONY SCROLL  |  %.1fs  |  FINISHED (R: Restart  ESC: Quit)", a.elapsed)
	}
	ebitenutil.DebugPrint(screen, status)
}

func (a *app) Layout(w, h int) (int, int) { return screenW, screenH }

func main() {
	sf, err := meltysynth.NewSoundFont(bytes.NewReader(sf2Bytes))
	if err != nil {
		log.Fatal(err)
	}
	ens := chamber.NewEnsemble(sf, false)

	if len(os.Args) >= 3 && os.Args[1] == "--render-wav" {
		g := &app{ens: ens}
		const framesPerTick = sampleRate / 60
		pcmChunk := make([]byte, framesPerTick*4)
		var allPCM []byte
		for !g.finished && g.elapsed < 180.0 {
			_ = g.Update()
			_, _ = ens.Read(pcmChunk)
			if g.fadeGain > 0 {
				for i := 0; i < len(pcmChunk); i += 2 {
					v := int16(float64(int16(binary.LittleEndian.Uint16(pcmChunk[i:]))) * g.fadeGain)
					binary.LittleEndian.PutUint16(pcmChunk[i:], uint16(v))
				}
			}
			allPCM = append(allPCM, pcmChunk...)
		}
		out, err := os.Create(os.Args[2])
		if err != nil {
			log.Fatal(err)
		}
		hdr := make([]byte, 44)
		copy(hdr[0:4], "RIFF")
		binary.LittleEndian.PutUint32(hdr[4:8], uint32(36+len(allPCM)))
		copy(hdr[8:16], "WAVEfmt ")
		binary.LittleEndian.PutUint32(hdr[16:20], 16)
		binary.LittleEndian.PutUint16(hdr[20:22], 1)
		binary.LittleEndian.PutUint16(hdr[22:24], 2)
		binary.LittleEndian.PutUint32(hdr[24:28], sampleRate)
		binary.LittleEndian.PutUint32(hdr[28:32], sampleRate*4)
		binary.LittleEndian.PutUint16(hdr[32:34], 4)
		binary.LittleEndian.PutUint16(hdr[34:36], 16)
		copy(hdr[36:40], "data")
		binary.LittleEndian.PutUint32(hdr[40:44], uint32(len(allPCM)))
		_, _ = out.Write(hdr)
		_, _ = out.Write(allPCM)
		_ = out.Close()
		return
	}

	ctx := audio.NewContext(sampleRate)
	p, err := ctx.NewPlayer(ens)
	if err != nil {
		log.Fatal(err)
	}
	p.SetBufferSize(120 * time.Millisecond)
	p.Play()

	ebiten.SetWindowSize(screenW, screenH)
	ebiten.SetWindowTitle("Symphony Scroll — Shared Chamber Engine")
	g := &app{ctx: ctx, player: p, ens: ens}
	if err := ebiten.RunGame(g); err != nil && err != ebiten.Termination {
		log.Fatal(err)
	}
}
