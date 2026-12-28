package chamber

import (
	"encoding/binary"
	"sort"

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
