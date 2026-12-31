package chamber

import (
	"bytes"
	"encoding/binary"
	"sort"
	"time"

	"github.com/braheezy/shine-mp3/pkg/mp3"
	"github.com/sinshu/go-meltysynth/meltysynth"
)

// RecordedEvent captures one performed note for Trophy Room replay and WAV export.
type RecordedEvent struct {
	Tick     int
	Inst     InstrumentID
	Midi     int32
	Vel      int32
	DurTicks int
	Slurred  bool
}

// Composition stores a player's finished Level 8 piece.
type Composition struct {
	Title      string
	TotalTicks int
	Events     []RecordedEvent
}

// RenderWAV renders comp offline through the shared Ensemble engine into a
// 44.1 kHz 16-bit stereo RIFF WAVE byte slice with a 2.5s fade-out tail.
func RenderWAV(sf *meltysynth.SoundFont, comp Composition) ([]byte, error) {
	ens := NewEnsemble(sf, false)
	events := make([]RecordedEvent, len(comp.Events))
	copy(events, comp.Events)
	sort.SliceStable(events, func(i, j int) bool {
		return events[i].Tick < events[j].Tick
	})

	const tailTicks = 150 // 2.5s @ 60 Hz
	totalTicks := comp.TotalTicks
	if len(events) > 0 && events[0].Tick > 12 {
		leadTrim := events[0].Tick - 12
		for i := range events {
			events[i].Tick -= leadTrim
		}
		totalTicks -= leadTrim
	}
	if len(events) > 0 {
		if last := events[len(events)-1].Tick + events[len(events)-1].DurTicks; last > totalTicks {
			totalTicks = last
		}
	}
	if totalTicks < 60 {
		totalTicks = 60
	}
	totalTicks += tailTicks

	const framesPerTick = SampleRate / 60
	pcmChunk := make([]byte, framesPerTick*4)
	allPCM := make([]byte, 0, totalTicks*len(pcmChunk))

	evIdx := 0
	for tick := 0; tick < totalTicks; tick++ {
		for evIdx < len(events) && events[evIdx].Tick <= tick {
			ev := events[evIdx]
			ens.Trigger(ev.Inst, ev.Midi, ev.Vel, ev.DurTicks, ev.Slurred)
			evIdx++
		}
		if tick >= totalTicks-tailTicks {
			rem := float64(totalTicks-tick) / float64(tailTicks)
			if rem < 0 {
				rem = 0
			}
			ens.SetMasterGain(rem)
		}
		ens.Tick()
		_, _ = ens.Read(pcmChunk)
		allPCM = append(allPCM, pcmChunk...)
	}
	ens.HardStopAll()

	wav := make([]byte, 44+len(allPCM))
	copy(wav[0:4], "RIFF")
	binary.LittleEndian.PutUint32(wav[4:8], uint32(36+len(allPCM)))
	copy(wav[8:16], "WAVEfmt ")
	binary.LittleEndian.PutUint32(wav[16:20], 16)
	binary.LittleEndian.PutUint16(wav[20:22], 1)
	binary.LittleEndian.PutUint16(wav[22:24], 2)
	binary.LittleEndian.PutUint32(wav[24:28], SampleRate)
	binary.LittleEndian.PutUint32(wav[28:32], SampleRate*4)
	binary.LittleEndian.PutUint16(wav[32:34], 4)
	binary.LittleEndian.PutUint16(wav[34:36], 16)
	copy(wav[36:40], "data")
	binary.LittleEndian.PutUint32(wav[40:44], uint32(len(allPCM)))
	copy(wav[44:], allPCM)
	return wav, nil
}

const (
	mp3TailTicks    = 150 // 2.5s @ 60 Hz fade-out tail
	mp3SamplesFrame = mp3.SHINE_MAX_SAMPLES * 2 // 1152 stereo frames = 2304 interleaved int16 samples
)

// MP3Exporter incrementally renders a Composition offline through the shared
// Ensemble engine and encodes 44.1 kHz stereo 128 kbps MP3 frames within a per-call time budget.
type MP3Exporter struct {
	ens        *Ensemble
	enc        *mp3.Encoder
	events     []RecordedEvent
	evIdx      int
	tick       int
	totalTicks int
	pcmChunk   []byte
	pcmRing    []int16
	out        bytes.Buffer
	done       bool
}

// NewMP3Exporter prepares an incremental stereo MP3 exporter matching RenderWAV's lead-trim and tail.
func NewMP3Exporter(sf *meltysynth.SoundFont, comp Composition) *MP3Exporter {
	events := make([]RecordedEvent, len(comp.Events))
	copy(events, comp.Events)
	sort.SliceStable(events, func(i, j int) bool {
		return events[i].Tick < events[j].Tick
	})
	totalTicks := comp.TotalTicks
	if len(events) > 0 && events[0].Tick > 12 {
		leadTrim := events[0].Tick - 12
		for i := range events {
			events[i].Tick -= leadTrim
		}
		totalTicks -= leadTrim
	}
	if len(events) > 0 {
		if last := events[len(events)-1].Tick + events[len(events)-1].DurTicks; last > totalTicks {
			totalTicks = last
		}
	}
	if totalTicks < 60 {
		totalTicks = 60
	}
	totalTicks += mp3TailTicks

	return &MP3Exporter{
		ens:        NewEnsemble(sf, false),
		enc:        mp3.NewEncoder(SampleRate, 2),
		events:     events,
		totalTicks: totalTicks,
		pcmChunk:   make([]byte, (SampleRate/60)*4),
		pcmRing:    make([]int16, 0, 4096),
	}
}

// Step advances rendering & MP3 encoding for up to budget (always running >=1 tick per call;
// budget <= 0 runs until completion). Returns true once the MP3 stream is finalized.
func (e *MP3Exporter) Step(budget time.Duration) bool {
	if e.done {
		return true
	}
	start := time.Now()
	for e.tick < e.totalTicks {
		for e.evIdx < len(e.events) && e.events[e.evIdx].Tick <= e.tick {
			ev := e.events[e.evIdx]
			e.ens.Trigger(ev.Inst, ev.Midi, ev.Vel, ev.DurTicks, ev.Slurred)
			e.evIdx++
		}
		if e.tick >= e.totalTicks-mp3TailTicks {
			rem := float64(e.totalTicks-e.tick) / float64(mp3TailTicks)
			if rem < 0 {
				rem = 0
			}
			e.ens.SetMasterGain(rem)
		}
		e.ens.Tick()
		_, _ = e.ens.Read(e.pcmChunk)
		for i := 0; i+1 < len(e.pcmChunk); i += 2 {
			e.pcmRing = append(e.pcmRing, int16(binary.LittleEndian.Uint16(e.pcmChunk[i:])))
		}
		// Encode exact 2304-sample stereo frames directly; do not use shine-mp3 Encoder.Write on stereo.
		for len(e.pcmRing) >= mp3SamplesFrame {
			mp3Bytes, n := e.enc.EncodeBufferInterleaved(e.pcmRing[:mp3SamplesFrame])
			if n > 0 {
				e.out.Write(mp3Bytes[:n])
			}
			rem := copy(e.pcmRing, e.pcmRing[mp3SamplesFrame:])
			e.pcmRing = e.pcmRing[:rem]
		}
		e.tick++
		if budget > 0 && time.Since(start) >= budget {
			break
		}
	}
	if e.tick >= e.totalTicks {
		if len(e.pcmRing) > 0 {
			padded := make([]int16, mp3SamplesFrame)
			copy(padded, e.pcmRing)
			mp3Bytes, n := e.enc.EncodeBufferInterleaved(padded)
			if n > 0 {
				e.out.Write(mp3Bytes[:n])
			}
			e.pcmRing = e.pcmRing[:0]
		}
		// One trailing silent flush frame clears the MDCT subband delay cleanly.
		flushFrame := make([]int16, mp3SamplesFrame)
		mp3Bytes, n := e.enc.EncodeBufferInterleaved(flushFrame)
		if n > 0 {
			e.out.Write(mp3Bytes[:n])
		}
		e.ens.HardStopAll()
		e.done = true
		return true
	}
	return false
}

// Progress returns export completion in [0.0, 1.0].
func (e *MP3Exporter) Progress() float64 {
	if e.done || e.totalTicks <= 0 {
		return 1.0
	}
	p := float64(e.tick) / float64(e.totalTicks)
	if p < 0 {
		return 0
	}
	if p > 1 {
		return 1
	}
	return p
}

// Bytes returns the encoded MP3 byte slice.
func (e *MP3Exporter) Bytes() []byte {
	return e.out.Bytes()
}

// RenderMP3 renders comp offline into a 44.1 kHz 128 kbps stereo MP3 byte slice.
func RenderMP3(sf *meltysynth.SoundFont, comp Composition) ([]byte, error) {
	exp := NewMP3Exporter(sf, comp)
	exp.Step(0)
	return exp.Bytes(), nil
}
