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
	"sort"
	"sync"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/audio"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/sinshu/go-meltysynth/meltysynth"
)

//go:embed q_d804_2.mid
var midiBytes []byte

const (
	screenW    = 1280
	screenH    = 720
	playheadX  = 200.0
	pxPerSec   = 140.0
	sampleRate = 44100
)

type synthStream struct {
	mu    sync.Mutex
	synth *meltysynth.Synthesizer
	left  []float32
	right []float32
}

func (s *synthStream) Read(p []byte) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	frames := len(p) / 4
	if cap(s.left) < frames {
		s.left = make([]float32, frames)
		s.right = make([]float32, frames)
	} else {
		s.left = s.left[:frames]
		s.right = s.right[:frames]
	}
	s.synth.Render(s.left, s.right)
	for i := 0; i < frames; i++ {
		l := int16(math.Max(-1, math.Min(1, float64(s.left[i])*1.15)) * 32767)
		r := int16(math.Max(-1, math.Min(1, float64(s.right[i])*1.15)) * 32767)
		binary.LittleEndian.PutUint16(p[i*4:], uint16(l))
		binary.LittleEndian.PutUint16(p[i*4+2:], uint16(r))
	}
	return frames * 4, nil
}

type midiEvent struct {
	tSec float64
	ch   int32
	midi int32
	vel  int32
	on   bool
	y    float64
	hit  bool
	done bool
}

func readVLQ(b []byte, pos *int) int {
	val := 0
	for *pos < len(b) {
		c := b[*pos]
		*pos++
		val = (val << 7) | int(c&0x7F)
		if c&0x80 == 0 {
			break
		}
	}
	return val
}

func parseSMF(data []byte) ([]midiEvent, float64) {
	if len(data) < 14 || string(data[0:4]) != "MThd" {
		log.Fatal("invalid MIDI header")
	}
	nTracks := int(binary.BigEndian.Uint16(data[10:12]))
	ppq := float64(binary.BigEndian.Uint16(data[12:14]))
	type rawEvt struct {
		tick int
		ch   int32
		midi int32
		vel  int32
		on   bool
		uspb int // tempo if > 0
	}
	var raw []rawEvt
	pos := 14
	for tr := 0; tr < nTracks && pos+8 <= len(data); tr++ {
		if string(data[pos:pos+4]) != "MTrk" {
			break
		}
		trLen := int(binary.BigEndian.Uint32(data[pos+4 : pos+8]))
		pos += 8
		end := pos + trLen
		if end > len(data) {
			end = len(data)
		}
		tick := 0
		var running byte
		for pos < end {
			tick += readVLQ(data, &pos)
			if pos >= end {
				break
			}
			st := data[pos]
			if st&0x80 != 0 {
				running = st
				pos++
			} else {
				st = running
			}
			hi := st & 0xF0
			ch := int32(st & 0x0F)
			if ch > 3 {
				ch = int32(tr % 4)
			}
			switch hi {
			case 0x80, 0x90:
				if pos+1 >= end {
					pos = end
					break
				}
				note := int32(data[pos])
				vel := int32(data[pos+1])
				pos += 2
				on := hi == 0x90 && vel > 0
				raw = append(raw, rawEvt{tick: tick, ch: ch, midi: note, vel: vel, on: on})
			case 0xA0, 0xB0, 0xE0:
				pos += 2
			case 0xC0, 0xD0:
				pos += 1
			case 0xF0:
				if st == 0xFF {
					if pos >= end {
						break
					}
					meta := data[pos]
					pos++
					mlen := readVLQ(data, &pos)
					if meta == 0x51 && mlen == 3 && pos+3 <= end {
						us := int(data[pos])<<16 | int(data[pos+1])<<8 | int(data[pos+2])
						raw = append(raw, rawEvt{tick: tick, uspb: us})
					}
					pos += mlen
				} else {
					slen := readVLQ(data, &pos)
					pos += slen
				}
			}
		}
		pos = end
	}
	sort.SliceStable(raw, func(i, j int) bool { return raw[i].tick < raw[j].tick })
	uspb := 500000.0 // 120 BPM default
	lastTick := 0
	curSec := 0.0
	var out []midiEvent
	for _, r := range raw {
		curSec += float64(r.tick-lastTick) * (uspb / 1e6) / ppq
		lastTick = r.tick
		if r.uspb > 0 {
			uspb = float64(r.uspb)
			continue
		}
		yBase := [4]float64{180, 310, 440, 570}[r.ch%4]
		out = append(out, midiEvent{
			tSec: curSec,
			ch:   r.ch % 4,
			midi: r.midi,
			vel:  r.vel,
			on:   r.on,
			y:    yBase - float64(r.midi-60)*2.2,
		})
	}
	return out, curSec
}

type app struct {
	ctx      *audio.Context
	player   *audio.Player
	streamR  *synthStream
	events   []midiEvent
	totalSec float64
	elapsed  float64
	paused   bool
}

func (a *app) Update() error {
	if inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
		return ebiten.Termination
	}
	if inpututil.IsKeyJustPressed(ebiten.KeySpace) {
		a.paused = !a.paused
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyR) {
		a.elapsed = 0
		for i := range a.events {
			a.events[i].hit = false
			a.events[i].done = false
		}
		a.streamR.mu.Lock()
		for ch := int32(0); ch < 4; ch++ {
			a.streamR.synth.ProcessMidiMessage(ch, 0xB0, 123, 0)
		}
		a.streamR.mu.Unlock()
	}
	if a.paused {
		return nil
	}
	a.elapsed += 1.0 / 60.0
	a.streamR.mu.Lock()
	for i := range a.events {
		ev := &a.events[i]
		if !ev.done && ev.tSec <= a.elapsed+0.08 {
			ev.done = true
			if ev.on {
				a.streamR.synth.NoteOn(ev.ch, ev.midi, ev.vel)
			} else {
				a.streamR.synth.NoteOff(ev.ch, ev.midi)
			}
		}
		if !ev.hit && ev.tSec <= a.elapsed {
			ev.hit = true
		}
	}
	a.streamR.mu.Unlock()
	return nil
}

func (a *app) Draw(screen *ebiten.Image) {
	screen.Fill(color.RGBA{244, 238, 222, 255})
	for _, y := range []float32{180, 310, 440, 570} {
		vector.StrokeLine(screen, 0, y, screenW, y, 2, color.RGBA{70, 66, 58, 120}, false)
	}
	// Draw scrolling 2-second measure grid lines
	for sec := 0.0; sec <= a.totalSec; sec += 2.0 {
		x := playheadX + (sec-a.elapsed)*pxPerSec
		if x >= -20 && x <= screenW+20 {
			vector.StrokeLine(screen, float32(x), 115, float32(x), 625, 1, color.RGBA{100, 94, 84, 90}, false)
		}
	}
	vector.StrokeLine(screen, float32(playheadX), 100, float32(playheadX), 640, 3, color.RGBA{185, 50, 40, 220}, false)
	for i := range a.events {
		ev := &a.events[i]
		if !ev.on {
			continue
		}
		x := playheadX + (ev.tSec-a.elapsed)*pxPerSec
		if x < -20 || x > screenW+20 {
			continue
		}
		clr := color.RGBA{34, 38, 36, 255}
		if ev.hit {
			clr = color.RGBA{218, 165, 32, 255}
		}
		vector.DrawFilledCircle(screen, float32(x), float32(ev.y), 6.5, clr, true)
	}
	ebitenutil.DebugPrint(screen, fmt.Sprintf("SCHUBERT D.804 Mvt II (q_d804_2.mid)  |  %.1fs / %.1fs  |  SPACE: Pause  R: Restart  ESC: Quit", a.elapsed, a.totalSec))
}

func (a *app) Layout(w, h int) (int, int) { return screenW, screenH }

func main() {
	sfData, err := os.ReadFile(`..\symphony-scroll\TimGM6mb.sf2`)
	if err != nil {
		log.Fatal(err)
	}
	sf, err := meltysynth.NewSoundFont(bytes.NewReader(sfData))
	if err != nil {
		log.Fatal(err)
	}
	synth, err := meltysynth.NewSynthesizer(sf, meltysynth.NewSynthesizerSettings(sampleRate))
	if err != nil {
		log.Fatal(err)
	}
	pan := [4]int32{32, 54, 76, 98}
	progs := [4]int32{40, 40, 41, 42}
	for ch := int32(0); ch < 4; ch++ {
		synth.ProcessMidiMessage(ch, 0xC0, progs[ch], 0)
		synth.ProcessMidiMessage(ch, 0xB0, 10, pan[ch])
		synth.ProcessMidiMessage(ch, 0xB0, 91, 44)
	}
	events, totalSec := parseSMF(midiBytes)
	ctx := audio.NewContext(sampleRate)
	sr := &synthStream{synth: synth}
	p, err := ctx.NewPlayer(sr)
	if err != nil {
		log.Fatal(err)
	}
	p.Play()
	ebiten.SetWindowSize(screenW, screenH)
	ebiten.SetWindowTitle("Schubert D.804 Mvt II — Full MIDI Performance")
	if err := ebiten.RunGame(&app{ctx: ctx, player: p, streamR: sr, events: events, totalSec: totalSec}); err != nil && err != ebiten.Termination {
		log.Fatal(err)
	}
}
