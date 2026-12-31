package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"io"
	"math"
	"strings"
	"testing"

	"github.com/sinshu/go-meltysynth/meltysynth"
	"modern-donkey/chamber"
)

func TestAudioFilesDecode(t *testing.T) {
	files := []string{
		"assets/audio/coldwet.ogg",
		"assets/audio/music_folk.ogg",
		"assets/audio/music_goldrush.ogg",
		"assets/audio/orig_coldwet.ogg",
		"assets/audio/music_ragtime.ogg",
		"assets/audio/music_fiddle_hybrid.ogg",
		"assets/audio/music_polka.ogg",
		"assets/audio/pw_yodel_get.ogg",
		"assets/audio/pw_yodel_hit.ogg",
		"assets/audio/pw_piano_crash.ogg",
		"assets/audio/pw_fiddle_shock.ogg",
		"assets/audio/lvlvo/l6_clear.ogg",
		"assets/audio/lvlvo/l7_clear.ogg",
		"assets/audio/hoof.ogg",
		"assets/audio/coin.ogg",
		"assets/audio/jump.ogg",
		"assets/audio/gameover.ogg",
		"assets/audio/ag_hoof.ogg",
		"assets/audio/ag_coin.ogg",
		"assets/audio/ag_jump.ogg",
		"assets/audio/ag_gameover.ogg",
		"assets/audio/orig_coin.ogg",
		"assets/audio/orig_jump.ogg",
		"assets/audio/orig_gameover.ogg",
		"assets/audio/hyb_hoof.ogg",
		"assets/audio/hyb_coin.ogg",
		"assets/audio/hyb_jump.ogg",
		"assets/audio/hyb_gameover.ogg",
		"assets/audio/toons_hoof.ogg",
		"assets/audio/toons_coin.ogg",
		"assets/audio/toons_jump.ogg",
		"assets/audio/toons_gameover.ogg",
		"assets/audio/lofi_hoof.ogg",
		"assets/audio/lofi_coin.ogg",
		"assets/audio/lofi_jump.ogg",
		"assets/audio/lofi_gameover.ogg",
		"assets/audio/rooster_crow.ogg",
		"assets/audio/jvo_laugh.ogg",
		"assets/audio/jvo_woohoo.ogg",
		"assets/audio/jvo_wee.ogg",
		"assets/audio/jvo_heehaw.ogg",
		"assets/audio/jvo_yeehaw.ogg",
		"assets/audio/f_jump_hup.ogg",
		"assets/audio/f_jump_whoop.ogg",
		"assets/audio/f_jump_yee.ogg",
		"assets/audio/f_coin_1.ogg",
		"assets/audio/f_coin_2.ogg",
		"assets/audio/f_hit_1.ogg",
		"assets/audio/f_hit_2.ogg",
		"assets/audio/f_intro.ogg",
		"assets/audio/f_level_clear.ogg",
		"assets/audio/miner_custom_coin.ogg",
		"assets/audio/miner_custom_jump.ogg",
		"assets/audio/miner_custom_gameover.ogg",
		"assets/audio/miner_algenib_coin.ogg",
		"assets/audio/miner_algenib_jump.ogg",
		"assets/audio/miner_algenib_gameover.ogg",
		"assets/audio/vo_squeak_coin.ogg",
		"assets/audio/vo_squeak_jump.ogg",
		"assets/audio/vo_squeak_gameover.ogg",
		"assets/audio/vo_radio_coin.ogg",
		"assets/audio/vo_radio_jump.ogg",
		"assets/audio/vo_radio_gameover.ogg",
		"assets/audio/vo_fenrir_coin.ogg",
		"assets/audio/vo_fenrir_jump.ogg",
		"assets/audio/vo_fenrir_gameover.ogg",
		"assets/audio/level_announce_9.ogg",
		"assets/audio/level_announce_10.ogg",
	}
	for _, path := range files {
		data := loadVorbisBytes(path)
		if len(data) == 0 {
			t.Fatalf("expected non-empty decoded PCM for %s", path)
		}
	}
}

func TestLevelVoicesDecode(t *testing.T) {
	for lv := 1; lv <= 7; lv++ {
		bank := loadLevelVO(lv)
		if len(bank.clear) == 0 {
			t.Fatalf("level %d clear voice clip missing/empty", lv)
		}
		for _, pair := range []struct {
			name  string
			clips [][]byte
		}{
			{"jump", bank.jump},
			{"coin", bank.coin},
			{"hit", bank.hit},
		} {
			if len(pair.clips) != 5 {
				t.Fatalf("level %d %s expected 5 clips, got %d", lv, pair.name, len(pair.clips))
			}
			for i, d := range pair.clips {
				if len(d) == 0 {
					t.Fatalf("level %d %s_%02d.ogg missing/empty", lv, pair.name, i+1)
				}
			}
		}
	}
}

func TestVO45DecodeAndLevelPool(t *testing.T) {
	for _, prefix := range []string{"jump", "coin", "hit"} {
		clips := loadVO45(prefix)
		if len(clips) != 15 {
			t.Fatalf("expected 15 %s clips, got %d", prefix, len(clips))
		}
		for i, data := range clips {
			if len(data) == 0 {
				t.Fatalf("expected non-empty decoded PCM for %s_%02d.ogg", prefix, i+1)
			}
		}
		if p1 := levelClipPool(clips, 1); len(p1) != 5 || &p1[0] != &clips[0] {
			t.Fatalf("level 1 pool mismatch: len=%d", len(p1))
		}
		if p2 := levelClipPool(clips, 2); len(p2) != 5 || &p2[0] != &clips[5] {
			t.Fatalf("level 2 pool mismatch: len=%d", len(p2))
		}
		if p3 := levelClipPool(clips, 3); len(p3) != 5 || &p3[0] != &clips[10] {
			t.Fatalf("level 3 pool mismatch: len=%d", len(p3))
		}
		if p4 := levelClipPool(clips, 4); len(p4) != 15 {
			t.Fatalf("level 4+ pool expected 15, got %d", len(p4))
		}
	}
	_ = fmt.Sprintf("ok")
}

func TestAudioBankCycling(t *testing.T) {
	ga := &gameAudio{
		music:  []musicTrack{{label: "Synth"}, {label: "Folk"}, {label: "GoldRush"}},
		sfx:    []sfxSet{{label: "Synth"}, {label: "AudioGen"}},
		voices: []voiceSet{{label: "Off"}, {label: "Miner"}, {label: "Algenib"}},
	}

	if ga.musicLabel() != "Synth" || ga.sfxLabel() != "Synth" || ga.voiceLabel() != "Off" {
		t.Fatalf("unexpected initial labels: %s / %s / %s", ga.musicLabel(), ga.sfxLabel(), ga.voiceLabel())
	}

	ga.cycleMusic(1)
	ga.cycleMusic(1)
	if ga.musicLabel() != "GoldRush" {
		t.Fatalf("expected GoldRush, got %s", ga.musicLabel())
	}
	ga.cycleMusic(-1)
	if ga.musicLabel() != "Folk" {
		t.Fatalf("expected reverse to Folk, got %s", ga.musicLabel())
	}
	ga.cycleMusic(-1)
	ga.cycleMusic(-1)
	if ga.musicLabel() != "GoldRush" {
		t.Fatalf("expected negative wrap to GoldRush, got %s", ga.musicLabel())
	}
	ga.setMusicForLevel(1)
	if ga.musicLabel() != "Synth" {
		t.Fatalf("expected level 1 music Synth, got %s", ga.musicLabel())
	}
	ga.setMusicForLevel(2)
	if ga.musicLabel() != "Folk" {
		t.Fatalf("expected level 2 music Folk, got %s", ga.musicLabel())
	}
	ga.setMusicForLevel(4)
	if ga.musicLabel() != "Synth" {
		t.Fatalf("expected level 4 wrap to Synth, got %s", ga.musicLabel())
	}

	ga.cycleSFX(1)
	if ga.sfxLabel() != "AudioGen" {
		t.Fatalf("expected AudioGen, got %s", ga.sfxLabel())
	}
	ga.cycleSFX(1)
	if ga.sfxLabel() != "Synth" {
		t.Fatalf("expected sfx wrap to Synth, got %s", ga.sfxLabel())
	}

	ga.cycleVoice(1)
	if ga.voiceLabel() != "Miner" {
		t.Fatalf("expected Miner, got %s", ga.voiceLabel())
	}
	ga.cycleVoice(1)
	ga.cycleVoice(1)
	if ga.voiceLabel() != "Off" {
		t.Fatalf("expected voice wrap to Off, got %s", ga.voiceLabel())
	}
}

func TestArtPacksDecodeAndCycle(t *testing.T) {
	paths := []string{
		"assets/orig/clouds.png",
		"assets/orig/map.png",
		"assets/orig/logo.png",
		"assets/orig/rooster.png",
		"assets/orig/goat.png",
		"assets/orig/donkey-dash.png",
		"assets/orig/donkey-jump.png",
		"assets/orig/donkey-oops.png",
		"assets/smooth/donkey-dash.png",
		"assets/smooth/donkey-jump.png",
		"assets/smooth/donkey-oops.png",
		"assets/smooth/goat.png",
		"assets/smooth/rooster.png",
		"assets/levels/bg_l1_folk.png",
		"assets/levels/bg_l2_synth.png",
		"assets/levels/bg_l3_goldrush.png",
		"assets/levels/bg_l4_psyched.png",
		"assets/levels/bg_l5_ragtime.png",
		"assets/levels/bg_l6_fiddle.png",
		"assets/levels/bg_l7_polka.png",
		"assets/donkey-meditate.png",
		"assets/donkey-ski.png",
		"assets/donkey-ski-jump.png",
		"assets/pw_piano.png",
	}
	for _, p := range paths {
		if img := loadEmbeddedPNG(p); img == nil {
			t.Fatalf("expected decoded image for %s", p)
		}
	}

	ga := &gameAssets{packs: []artPack{{label: "Sticker"}, {label: "Original"}, {label: "Smooth"}}}
	ga.applyPack()
	if ga.artLabel() != "Sticker" {
		t.Fatalf("expected Sticker, got %s", ga.artLabel())
	}
	ga.cycleArt(1)
	if ga.artLabel() != "Original" {
		t.Fatalf("expected Original, got %s", ga.artLabel())
	}
	ga.cycleArt(1)
	if ga.artLabel() != "Smooth" {
		t.Fatalf("expected Smooth, got %s", ga.artLabel())
	}
	ga.cycleArt(-1)
	if ga.artLabel() != "Original" {
		t.Fatalf("expected reverse to Original, got %s", ga.artLabel())
	}
	ga.cycleArt(1)
	ga.cycleArt(1)
	if ga.artLabel() != "Sticker" {
		t.Fatalf("expected wrap to Sticker, got %s", ga.artLabel())
	}
}

func TestSmoothDonkeySwitchesOnFinalLevel(t *testing.T) {
	cartoonDash := loadEmbeddedPNG("assets/donkey-dash.png")
	smoothDash := loadEmbeddedPNG("assets/smooth/donkey-dash.png")
	ga := &gameAssets{
		packIdx:          0,
		smoothDonkeyDash: smoothDash,
		themes:           make([]levelTheme, 7),
		packs: []artPack{
			{label: "Smooth", pinkieDash: cartoonDash},
		},
	}
	for lv := 1; lv <= 6; lv++ {
		ga.setLevelTheme(lv)
		if ga.pinkieDash != cartoonDash {
			t.Fatalf("level %d expected cartoon donkey, got smooth original", lv)
		}
	}
	ga.setLevelTheme(7)
	if ga.pinkieDash != smoothDash {
		t.Fatalf("final level 7 expected smooth original donkey")
	}
	ga.setLevelTheme(8)
	if ga.pinkieDash != cartoonDash {
		t.Fatalf("wrapped level 8 (L1) expected cartoon donkey")
	}
}

func TestVolumeControlClamp(t *testing.T) {
	ga := &gameAudio{volume: 1.0, volumeInit: true}
	ga.adjustVolume(-0.10)
	if ga.masterVolume() != 0.90 {
		t.Fatalf("expected 0.90, got %v", ga.masterVolume())
	}
	for i := 0; i < 15; i++ {
		ga.adjustVolume(-0.10)
	}
	if ga.masterVolume() != 0.0 {
		t.Fatalf("expected clamp at 0.0, got %v", ga.masterVolume())
	}
	ga.muted = true
	ga.adjustVolume(0.10)
	if ga.muted || ga.masterVolume() != 0.10 {
		t.Fatalf("expected unmute and 0.10, got muted=%v vol=%v", ga.muted, ga.masterVolume())
	}
	for i := 0; i < 15; i++ {
		ga.adjustVolume(0.10)
	}
	if ga.masterVolume() != 1.0 {
		t.Fatalf("expected clamp at 1.0, got %v", ga.masterVolume())
	}
}

func TestTrophyAudioRateLogarithmic(t *testing.T) {
	if r := trophyAudioRate(1.0); r != 1.0 {
		t.Fatalf("1x expected 1.0, got %v", r)
	}
	if r := trophyAudioRate(0.5); r != 1.0 {
		t.Fatalf("0.5x expected 1.0, got %v", r)
	}
	if r := trophyAudioRate(5.0); math.Abs(r-(1.0+math.Log10(5.0))) > 1e-6 {
		t.Fatalf("5x expected %.4f, got %.4f", 1.0+math.Log10(5.0), r)
	}
	if r := trophyAudioRate(10.0); math.Abs(r-2.0) > 1e-6 {
		t.Fatalf("10x expected 2.0, got %v", r)
	}
	if r := trophyAudioRate(20.0); r != 2.0 {
		t.Fatalf("20x expected clamp at 2.0, got %v", r)
	}
}

func TestTrophyVoiceRateAndPowerOfTwoZoom(t *testing.T) {
	cases := []struct {
		speed float64
		want  float64
	}{
		{1.0, 1.0},
		{2.0, 1.2},
		{4.0, 1.4},
		{8.0, 1.6},
		{16.0, 1.8},
		{32.0, 2.0},
		{64.0, 2.5},
		{128.0, 3.0},
		{256.0, 3.0},
	}
	for _, tc := range cases {
		if r := trophyVoiceRate(tc.speed); math.Abs(r-tc.want) > 1e-6 {
			t.Fatalf("trophyVoiceRate(%.0f) = %.4f, want %.4f", tc.speed, r, tc.want)
		}
	}
	pcm := make([]byte, 4000*4)
	st := newVarSpeedPCMStream(pcm, 3.0, false)
	out := make([]byte, 800*4)
	n, err := st.Read(out)
	if err != nil && n == 0 {
		t.Fatalf("expected 3x varSpeedPCMStream to emit samples, n=%d err=%v", n, err)
	}
	g := newGame()
	g.trophyToggleSpeed = 1.0
	want := []float64{2, 4, 8, 16, 32, 64, 128, 1}
	for _, w := range want {
		g.cycleTrophySpeed()
		if g.trophyToggleSpeed != w {
			t.Fatalf("cycleTrophySpeed got %.0f, want %.0f", g.trophyToggleSpeed, w)
		}
	}
}

func TestVarSpeedPCMStream(t *testing.T) {
	pcm := make([]byte, 1000*4)
	for i := 0; i < 1000; i++ {
		v := int16(math.Sin(2*math.Pi*float64(i)/40.0) * 16000)
		binary.LittleEndian.PutUint16(pcm[i*4:], uint16(v))
		binary.LittleEndian.PutUint16(pcm[i*4+2:], uint16(v))
	}
	loop := newVarSpeedPCMStream(pcm, 1.0, true)
	buf := make([]byte, 200*4)
	for _, rate := range []float64{1.0, 1.7, 2.0} {
		loop.SetTargetRate(rate)
		n, err := loop.Read(buf)
		if err != nil || n != len(buf) {
			t.Fatalf("loop read rate=%v: n=%d err=%v", rate, n, err)
		}
		var nonZero int
		for i := 0; i < n; i += 4 {
			if int16(binary.LittleEndian.Uint16(buf[i:])) != 0 {
				nonZero++
			}
		}
		if nonZero == 0 {
			t.Fatalf("loop read rate=%v produced silence", rate)
		}
	}
	if pos, err := loop.Seek(0, io.SeekStart); err != nil || pos != 0 {
		t.Fatalf("Seek(0) failed: pos=%d err=%v", pos, err)
	}
	one := newVarSpeedPCMStream(pcm, 2.0, false)
	total := 0
	for {
		n, err := one.Read(buf)
		total += n
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatalf("one-shot unexpected err: %v", err)
		}
	}
	if total == 0 || total >= len(pcm) {
		t.Fatalf("one-shot 2x expected 0 < total < %d, got %d", len(pcm), total)
	}
}

func TestPowerUpSFXNonEmpty(t *testing.T) {
	for _, tc := range []struct {
		name string
		pcm  []byte
	}{
		{"lasso_bullwhip", buildLassoSFX()},
		{"laser_exaggerated", buildExaggeratedLaserSFX()},
		{"hay_shield", buildHayBaleBounceSFX()},
		{"ice_freeze", buildIceFreezeSFX()},
		{"l8_shield_up", buildL8ShieldUpSFX()},
		{"l8_shield_deflect", buildL8ShieldDeflectSFX()},
		{"l4_rag_spring", buildL4RagSpringSFX()},
		{"l5_zen_bowl", buildL5ZenBowlSFX()},
		{"l6_ski_launch", buildL6SkiLaunchSFX()},
		{"l6_cliff_fall", buildL6CliffFallSFX()},
		{"l8_fail_trumpet_stab", buildL8FailTrumpetStabSFX()},
		{"l8_fail_trumpet_cadence", buildL8FailTrumpetCadenceSFX()},
		{"l8_fail_trumpet_splat", buildL8FailTrumpetSplatSFX()},
		{"l8_goat_laugh_0", buildL8GoatLaughSFX(0)},
		{"l8_goat_laugh_1", buildL8GoatLaughSFX(1)},
	} {
		if len(tc.pcm) < sampleRate {
			t.Fatalf("%s unexpectedly short: %d bytes", tc.name, len(tc.pcm))
		}
		var peak float64
		for i := 0; i+4 <= len(tc.pcm); i += 4 {
			s := math.Abs(float64(int16(binary.LittleEndian.Uint16(tc.pcm[i:])))) / 32768.0
			if s > peak {
				peak = s
			}
		}
		if peak < 0.50 {
			t.Fatalf("%s peak too low: %.3f", tc.name, peak)
		}
	}
}

func TestAllTrophyVOsPresentAndUnclipped(t *testing.T) {
	check := func(key string) {
		path := "assets/audio/trophyvo/" + key + ".ogg"
		pcm := loadVorbisBytes(path)
		if len(pcm) == 0 {
			t.Fatalf("missing or unreadable trophy VO: %s", path)
		}
		frames := len(pcm) / 4
		dur := float64(frames) / float64(sampleRate)
		if dur < 0.35 {
			t.Fatalf("%s too short: %.3fs", key, dur)
		}
		var peak float64
		for i := 0; i < frames; i++ {
			s := math.Abs(float64(int16(binary.LittleEndian.Uint16(pcm[i*4:])))) / 32768.0
			if s > peak {
				peak = s
			}
		}
		if peak < 0.05 {
			t.Fatalf("%s nearly silent: peak=%.4f", key, peak)
		}
		head := int(math.Round(0.004 * float64(sampleRate)))
		if head > frames {
			head = frames
		}
		var sumSq float64
		for i := 0; i < head; i++ {
			s := float64(int16(binary.LittleEndian.Uint16(pcm[i*4:]))) / 32768.0
			sumSq += s * s
		}
		ratio := math.Sqrt(sumSq/float64(head)) / peak
		if ratio >= 0.20 {
			t.Fatalf("%s clipped onset: first4msRMS/peak=%.3f", key, ratio)
		}
	}
	for k := range stickerDisplayNames {
		check(k)
	}
	for _, pal := range levelPalettes {
		for _, s := range pal.signs {
			check(signVoiceKey(s))
		}
	}
	for _, s := range []string{
		"RISING LIFT", "WALTZ SWAY", "DARK DRAMA", "SPICCATO DANCE",
		"VELVET ECHO", "KEY SHIFT +5", "PIZZICATO RUSH",
		"SOLO VIOLIN", "SOLO CELLO", "SOLO BASS",
		"VIOLIN CELLO DUO", "BASS PIZZ DUO", "VIOLIN PIZZ DUO", "CELLO BASS DUO",
	} {
		check(signVoiceKey(s))
	}
	for i := 0; i < len(powerDefs); i++ {
		check(fmt.Sprintf("power_%d", i))
	}
	for _, k := range []string{"heart", "rooster", "l8_orb", "l8_symphony"} {
		check(k)
	}
	for _, orphan := range []string{"sign_mountain_goats", "sign_roaring_twenties"} {
		if f, err := embeddedAssets.Open("assets/audio/trophyvo/" + orphan + ".ogg"); err == nil {
			_ = f.Close()
			t.Fatalf("obsolete orphan trophy VO still present: %s", orphan)
		}
	}
	if got := signVoiceKey("DON'T HARSH MY HOP"); !strings.HasPrefix(got, "sign_don_t") {
		t.Fatalf("unexpected signVoiceKey: %s", got)
	}
}

func TestEmbeddedChamberSF2AllInstrumentsRender(t *testing.T) {
	if len(quartetSF2) == 0 {
		t.Fatalf("expected embedded chamber-gs.sf2 to be non-empty")
	}
	if len(quartetSF2) > 8*1024*1024 {
		t.Fatalf("expected pruned chamber-gs.sf2 < 8 MB, got %.2f MB", float64(len(quartetSF2))/(1024*1024))
	}
	sf, err := meltysynth.NewSoundFont(bytes.NewReader(quartetSF2))
	if err != nil {
		t.Fatalf("parse embedded chamber-gs.sf2: %v", err)
	}
	for id := chamber.InstrumentID(0); id < chamber.NumInstruments; id++ {
		info := chamber.Catalog[id]
		ens := chamber.NewEnsemble(sf, false)
		ens.Trigger(id, (info.MinMidi+info.MaxMidi)/2, info.MaxVel, 36, false)
		pcm := make([]byte, 8192*4)
		_, _ = ens.Read(pcm)
		var peak int16
		for i := 0; i < len(pcm); i += 2 {
			v := int16(binary.LittleEndian.Uint16(pcm[i : i+2]))
			if v < 0 {
				v = -v
			}
			if v > peak {
				peak = v
			}
		}
		if peak < 100 {
			t.Fatalf("instrument %s rendered silent/near-silent PCM (peak=%d)", info.Name, peak)
		}
	}
}
