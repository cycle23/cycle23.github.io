package main

import (
	"encoding/binary"
	"github.com/hajimehoshi/ebiten/v2/audio"
	"io"
	"math"
	"math/rand"
	"sync"
)

const sampleRate = 44100

type pendingSwirl struct {
	delayTicks int
	variant    int
}

type musicTrack struct {
	label  string
	path   string
	stream *varSpeedPCMStream
	player *audio.Player
}

// trophyAudioRate maps visual fast-forward scale logarithmically onto music rate [1.0..2.0]:
// 1x -> 1.00x, 5x -> ~1.70x, 10x..50x -> 2.00x.
func trophyAudioRate(visualSpeed float64) float64 {
	if visualSpeed <= 1.0 {
		return 1.0
	}
	r := 1.0 + math.Log10(visualSpeed)
	if r > 2.0 {
		return 2.0
	}
	return r
}

// trophyVoiceRate maps power-of-2 visual zoom stages (1, 2, 4, 8, 16, 32, 64, 128)
// onto the 8 voice playback speeds: 1.0, 1.2, 1.4, 1.6, 1.8, 2.0, 2.5, 3.0.
var trophyVoiceTable = [8]float64{1.0, 1.2, 1.4, 1.6, 1.8, 2.0, 2.5, 3.0}

func trophyVoiceRate(visualSpeed float64) float64 {
	if visualSpeed <= 1.0 {
		return 1.0
	}
	k := math.Log2(visualSpeed)
	if k >= 7.0 {
		return trophyVoiceTable[7]
	}
	i := int(k)
	frac := k - float64(i)
	return trophyVoiceTable[i] + frac*(trophyVoiceTable[i+1]-trophyVoiceTable[i])
}

// varSpeedPCMStream linearly interpolates 44.1 kHz stereo 16-bit PCM with smooth ~35ms rate slew
// so live transitions between 1x / 1.7x / 2.0x sound like a tape fast-forward with zero clicks.
type varSpeedPCMStream struct {
	mu         sync.Mutex
	data       []byte
	pos        float64
	rate       float64
	targetRate float64
	loop       bool
	done       bool
}

func newVarSpeedPCMStream(data []byte, rate float64, loop bool) *varSpeedPCMStream {
	if rate <= 0 {
		rate = 1.0
	}
	return &varSpeedPCMStream{
		data:       data,
		rate:       rate,
		targetRate: rate,
		loop:       loop,
	}
}

func (s *varSpeedPCMStream) SetTargetRate(rate float64) {
	if rate < 0.25 {
		rate = 0.25
	} else if rate > 5.5 {
		rate = 5.5
	}
	s.mu.Lock()
	s.targetRate = rate
	s.mu.Unlock()
}

func (s *varSpeedPCMStream) Seek(offset int64, whence int) (int64, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	inFrames := len(s.data) / 4
	var target int64
	switch whence {
	case io.SeekStart:
		target = offset / 4
	case io.SeekCurrent:
		target = int64(s.pos) + offset/4
	case io.SeekEnd:
		target = int64(inFrames) + offset/4
	}
	if target < 0 {
		target = 0
	}
	if inFrames > 0 && target >= int64(inFrames) {
		if s.loop {
			target %= int64(inFrames)
		} else {
			target = int64(inFrames)
		}
	}
	s.pos = float64(target)
	s.done = false
	return target * 4, nil
}

func (s *varSpeedPCMStream) Read(p []byte) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	inFrames := len(s.data) / 4
	if inFrames < 2 || (!s.loop && s.done) {
		return 0, io.EOF
	}
	outFrames := len(p) / 4
	if outFrames == 0 {
		return 0, nil
	}
	const slew = 1.0 / (0.035 * float64(sampleRate))
	written := 0
	for i := 0; i < outFrames; i++ {
		if !s.loop && s.pos >= float64(inFrames-1) {
			s.done = true
			if written == 0 {
				return 0, io.EOF
			}
			return written, nil
		}
		if s.loop {
			for s.pos >= float64(inFrames) {
				s.pos -= float64(inFrames)
			}
			for s.pos < 0 {
				s.pos += float64(inFrames)
			}
		}
		idx := int(s.pos)
		frac := s.pos - float64(idx)
		idx1 := idx + 1
		if s.loop {
			if idx1 >= inFrames {
				idx1 = 0
			}
		} else if idx1 >= inFrames {
			idx1 = inFrames - 1
		}
		off0 := idx * 4
		off1 := idx1 * 4
		l0 := int16(binary.LittleEndian.Uint16(s.data[off0:]))
		r0 := int16(binary.LittleEndian.Uint16(s.data[off0+2:]))
		l1 := int16(binary.LittleEndian.Uint16(s.data[off1:]))
		r1 := int16(binary.LittleEndian.Uint16(s.data[off1+2:]))
		ol := int16(float64(l0)*(1-frac) + float64(l1)*frac)
		or := int16(float64(r0)*(1-frac) + float64(r1)*frac)
		binary.LittleEndian.PutUint16(p[written:], uint16(ol))
		binary.LittleEndian.PutUint16(p[written+2:], uint16(or))
		written += 4
		s.rate += (s.targetRate - s.rate) * slew
		s.pos += s.rate
	}
	return written, nil
}

func stopPlayer(p **audio.Player) {
	if *p != nil {
		(*p).Pause()
		*p = nil
	}
}

func (a *gameAudio) stopJumpAudio() {
	if a == nil {
		return
	}
	stopPlayer(&a.jumpPlayer)
	stopPlayer(&a.jumpVOPlayer)
}

func (a *gameAudio) stopAllVO() {
	if a == nil {
		return
	}
	a.pendingCoinVO = nil
	a.pendingLevelClearVO = nil
	stopPlayer(&a.coinVOPlayer)
	stopPlayer(&a.activeVOPlayer)
	a.activeVOStream = nil
	stopPlayer(&a.roosterCrowPlayer)
	for _, p := range a.goatPileSounds {
		if p != nil {
			p.Pause()
		}
	}
	a.goatPileSounds = nil
}

func (a *gameAudio) anyGoatPileSoundPlaying() bool {
	if a == nil {
		return false
	}
	for _, p := range a.goatPileSounds {
		if p != nil && p.IsPlaying() {
			return true
		}
	}
	return false
}

func (a *gameAudio) anyVOPlaying() bool {
	if a == nil {
		return false
	}
	for _, p := range []*audio.Player{a.roosterCrowPlayer, a.coinVOPlayer, a.jumpVOPlayer, a.activeVOPlayer} {
		if p != nil && p.IsPlaying() {
			return true
		}
	}
	return false
}

func (a *gameAudio) pausePlayback() {
	if a == nil {
		return
	}
	a.pausedPlayers = a.pausedPlayers[:0]
	add := func(p *audio.Player) {
		if p != nil && p.IsPlaying() {
			p.Pause()
			a.pausedPlayers = append(a.pausedPlayers, p)
		}
	}
	add(a.activeMusic())
	add(a.activeAmbience())
	if a.quartet != nil {
		add(a.quartet.player)
	}
	add(a.jumpPlayer)
	add(a.jumpVOPlayer)
	add(a.roosterCrowPlayer)
	add(a.coinVOPlayer)
	add(a.activeVOPlayer)
	for _, p := range a.activeSwirls {
		add(p)
	}
	for _, p := range a.goatPileSounds {
		add(p)
	}
}

func (a *gameAudio) resumePlayback() {
	if a == nil {
		return
	}
	for _, p := range a.pausedPlayers {
		if p != nil {
			p.Play()
		}
	}
	a.pausedPlayers = a.pausedPlayers[:0]
}

func (a *gameAudio) tick() {
	if a == nil || a.muted {
		return
	}
	if len(a.pendingSwirls) > 0 {
		rem := a.pendingSwirls[:0]
		for _, ps := range a.pendingSwirls {
			ps.delayTicks--
			if ps.delayTicks <= 0 {
				if p := a.playOneShot(a.pwSwirlBank[ps.variant%len(a.pwSwirlBank)], 0.58); p != nil {
					a.activeSwirls = append(a.activeSwirls, p)
				}
			} else {
				rem = append(rem, ps)
			}
		}
		a.pendingSwirls = rem
	}
	if a.swirlFading && len(a.activeSwirls) > 0 {
		kept := a.activeSwirls[:0]
		for _, p := range a.activeSwirls {
			if p == nil || !p.IsPlaying() {
				continue
			}
			v := p.Volume() * 0.88
			if v < 0.02 {
				p.Pause()
				continue
			}
			p.SetVolume(v)
			kept = append(kept, p)
		}
		a.activeSwirls = kept
		if len(a.activeSwirls) == 0 {
			a.swirlFading = false
		}
	}
	if len(a.pendingCoinVO) > 0 {
		if a.roosterCrowPlayer != nil && a.roosterCrowPlayer.IsPlaying() {
			return
		}
		vo := a.pendingCoinVO
		a.pendingCoinVO = nil
		a.coinVOPlayer = a.playOneShot(vo, 0.88)
		return
	}
	if len(a.pendingLevelClearVO) > 0 && !a.anyVOPlaying() {
		vo := a.pendingLevelClearVO
		a.pendingLevelClearVO = nil
		a.activeVOPlayer = a.playOneShot(vo, 0.90)
	}
}

func (a *gameAudio) activeAmbience() *audio.Player {
	if a == nil || len(a.ambience) == 0 {
		return nil
	}
	return a.ambience[a.musicIdx%len(a.ambience)].player
}

func (a *gameAudio) toggleMute() {
	if a == nil {
		return
	}
	a.muted = !a.muted
	if a.muted {
		a.stopJumpAudio()
		a.stopAllVO()
	}
	if p := a.activeMusic(); p != nil {
		if a.muted {
			p.SetVolume(0)
		} else {
			duck := 1.0
			if a.meditationDuck {
				duck = 0.28
			}
			p.SetVolume(0.22 * a.masterVolume() * duck)
		}
	}
	if amb := a.activeAmbience(); amb != nil {
		if a.muted {
			amb.SetVolume(0)
		} else {
			amb.SetVolume(0.14 * a.masterVolume())
		}
	}
	if a.quartet != nil && a.quartet.player != nil {
		if a.muted {
			a.quartet.player.SetVolume(0)
		} else {
			a.quartet.player.SetVolume(1.15 * a.masterVolume())
		}
	}
}

func wrapIdx(idx, delta, n int) int {
	return ((idx+delta)%n + n) % n
}

func (a *gameAudio) setTrophyAudioSpeed(musicRate, voiceRate float64) {
	if a == nil {
		return
	}
	if musicRate < 1.0 {
		musicRate = 1.0
	} else if musicRate > 2.0 {
		musicRate = 2.0
	}
	if voiceRate < 1.0 {
		voiceRate = 1.0
	} else if voiceRate > 5.0 {
		voiceRate = 5.0
	}
	a.trophySpeed = musicRate
	a.trophyVoiceSpeed = voiceRate
	if len(a.music) > 0 {
		if st := a.music[a.musicIdx%len(a.music)].stream; st != nil {
			st.SetTargetRate(musicRate)
		}
	}
	if len(a.ambience) > 0 {
		if st := a.ambience[a.musicIdx%len(a.ambience)].stream; st != nil {
			st.SetTargetRate(musicRate)
		}
	}
	if a.activeVOStream != nil {
		a.activeVOStream.SetTargetRate(voiceRate)
	}
}

func (a *gameAudio) playOneShotVariableSpeed(data []byte, volume, rate float64) (*audio.Player, *varSpeedPCMStream) {
	if a == nil || a.ctx == nil || a.muted || len(data) == 0 {
		return nil, nil
	}
	v := volume * a.masterVolume()
	if v <= 0 {
		return nil, nil
	}
	st := newVarSpeedPCMStream(data, rate, false)
	p, err := a.ctx.NewPlayer(st)
	if err != nil {
		return nil, nil
	}
	p.SetVolume(v)
	p.Play()
	return p, st
}

// ensureLeadingSilence prepends 40ms of zero PCM if the first 4ms is not near-silent,
// guarding against mixer startup ramps clipping the very first consonant.
func ensureLeadingSilence(pcm []byte) []byte {
	if len(pcm) < 32 {
		return pcm
	}
	checkFrames := int(math.Round(0.004 * float64(sampleRate)))
	if checkFrames*4 > len(pcm) {
		checkFrames = len(pcm) / 4
	}
	var sumSq float64
	for i := 0; i < checkFrames; i++ {
		s := float64(int16(binary.LittleEndian.Uint16(pcm[i*4:]))) / 32768.0
		sumSq += s * s
	}
	rms := math.Sqrt(sumSq / float64(checkFrames))
	if rms < 0.005 {
		return pcm
	}
	pad := make([]byte, int(0.040*sampleRate)*4)
	return append(pad, pcm...)
}

// playTrophyVO announces a trophy by its exact spoken name if available, otherwise by its level voice.
func (a *gameAudio) playTrophyVO(level int, key string) {
	if a == nil || a.muted {
		return
	}
	stopPlayer(&a.activeVOPlayer)
	a.activeVOStream = nil
	speed := a.trophyVoiceSpeed
	if speed < 1.0 {
		speed = 1.0
	}
	if key != "" {
		if clip, ok := a.trophyVO[key]; ok {
			if len(clip) > 0 {
				a.activeVOPlayer, a.activeVOStream = a.playOneShotVariableSpeed(clip, 1.0, speed)
				return
			}
		} else {
			path := "assets/audio/trophyvo/" + key + ".ogg"
			if f, err := embeddedAssets.Open(path); err == nil {
				_ = f.Close()
				clip := ensureLeadingSilence(loadVorbisBytes(path))
				a.trophyVO[key] = clip
				if len(clip) > 0 {
					a.activeVOPlayer, a.activeVOStream = a.playOneShotVariableSpeed(clip, 1.0, speed)
					return
				}
			} else {
				a.trophyVO[key] = nil
			}
		}
	}
	lvBank := a.levelVO[wrapIdx(level-1, 0, len(a.levelVO))]
	for _, pool := range [][][]byte{lvBank.coin, lvBank.jump} {
		for _, clip := range pool {
			if len(clip) > 0 {
				pick := pool[rand.Intn(len(pool))]
				if len(pick) > 0 {
					a.activeVOPlayer, a.activeVOStream = a.playOneShotVariableSpeed(ensureLeadingSilence(pick), 0.92, speed)
					return
				}
			}
		}
	}
}

func (a *gameAudio) playOneShot(data []byte, volume float64) *audio.Player {
	if a == nil || a.ctx == nil || a.muted || len(data) == 0 {
		return nil
	}
	v := volume * a.masterVolume()
	if v <= 0 {
		return nil
	}
	p := a.ctx.NewPlayerFromBytes(data)
	p.SetVolume(v)
	p.Play()
	return p
}

func (a *gameAudio) setMeditationDuck(on bool) {
	if a == nil || a.meditationDuck == on {
		return
	}
	a.meditationDuck = on
	if p := a.activeMusic(); p != nil {
		if a.muted {
			p.SetVolume(0)
		} else {
			duck := 1.0
			if a.meditationDuck {
				duck = 0.28
			}
			p.SetVolume(0.22 * a.masterVolume() * duck)
		}
	}
}

// buildL4RagSpringSFX synthesizes a bouncy 0.32s 1920s ragtime stride piano arpeggio chord.
