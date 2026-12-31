package chamber

// Chord represents one bar's harmonic foundation and compatible pitch scale.
type Chord struct {
	Name  string
	Bass  int32
	Cello int32
	Viola int32
	Tones [4]int32 // 4 core chord pitch classes (0..11): root, 3rd, 5th, 7th/9th
	Scale [7]int32 // pitch classes (0..11) for musical quantization
}

var (
	scaleDMinor  = [7]int32{2, 4, 5, 7, 9, 10, 0} // D E F G A Bb C
	scaleFMinor  = [7]int32{5, 7, 8, 10, 0, 1, 3} // F G Ab Bb C Db Eb
	scaleDMajor  = [7]int32{2, 4, 6, 7, 9, 11, 1} // D E F# G A B C#
	scaleBbMajor = [7]int32{10, 0, 2, 3, 5, 7, 9} // Bb C D Eb F G A
	scaleGMajor  = [7]int32{7, 9, 11, 0, 2, 4, 6} // G A B C D E F#
	scaleCLydian = [7]int32{0, 2, 4, 6, 7, 9, 11} // C D E F# G A B
	scaleEDorian = [7]int32{4, 6, 7, 9, 11, 1, 2} // E F# G A B C# D
)

// TropicalChords returns an 8-bar sunlit calypso/bossa progression for Level 8.
// Even phraseHalf = G major A-section; odd phraseHalf = C Lydian breeze B-section.
func TropicalChords(phraseHalf int) [8]Chord {
	if phraseHalf%2 == 1 {
		return [8]Chord{
			{"Cmaj7", 36, 55, 64, [4]int32{0, 4, 7, 11}, scaleCLydian},
			{"D/C", 36, 54, 66, [4]int32{2, 6, 9, 0}, scaleCLydian},
			{"Bm7", 35, 54, 62, [4]int32{11, 2, 6, 9}, scaleGMajor},
			{"Em7", 40, 55, 62, [4]int32{4, 7, 11, 2}, scaleGMajor},
			{"Am7", 33, 55, 60, [4]int32{9, 0, 4, 7}, scaleGMajor},
			{"D7sus4", 38, 55, 62, [4]int32{2, 7, 9, 0}, scaleGMajor},
			{"Gmaj7", 43, 54, 62, [4]int32{7, 11, 2, 6}, scaleGMajor},
			{"D7", 38, 54, 60, [4]int32{2, 6, 9, 0}, scaleGMajor},
		}
	}
	return [8]Chord{
		{"Gmaj7", 43, 54, 62, [4]int32{7, 11, 2, 6}, scaleGMajor},
		{"Em9", 40, 54, 62, [4]int32{4, 7, 11, 2}, scaleGMajor},
		{"Cmaj7", 36, 55, 64, [4]int32{0, 4, 7, 11}, scaleGMajor},
		{"D6", 38, 54, 59, [4]int32{2, 6, 9, 11}, scaleGMajor},
		{"Bm7", 35, 54, 62, [4]int32{11, 2, 6, 9}, scaleGMajor},
		{"Em7", 40, 55, 62, [4]int32{4, 7, 11, 2}, scaleGMajor},
		{"Am9", 33, 52, 59, [4]int32{9, 0, 4, 7}, scaleGMajor},
		{"D9", 38, 54, 64, [4]int32{2, 6, 9, 0}, scaleGMajor},
	}
}

// SpaceRockChords returns an 8-bar cosmic Moog space-rock progression for Level 9.
// Even phraseHalf = E Dorian/Minor A-section; odd phraseHalf = Nebula Drift B-section.
func SpaceRockChords(phraseHalf int) [8]Chord {
	if phraseHalf%2 == 1 {
		return [8]Chord{
			{"Cmaj7", 36, 55, 64, [4]int32{0, 4, 7, 11}, scaleEDorian},
			{"D6", 38, 54, 59, [4]int32{2, 6, 9, 11}, scaleEDorian},
			{"Em7", 40, 55, 62, [4]int32{4, 7, 11, 2}, scaleEDorian},
			{"Bm7", 35, 54, 62, [4]int32{11, 2, 6, 9}, scaleEDorian},
			{"Cmaj7", 36, 55, 64, [4]int32{0, 4, 7, 11}, scaleEDorian},
			{"Am7", 33, 52, 60, [4]int32{9, 0, 4, 7}, scaleEDorian},
			{"Fmaj7", 41, 52, 60, [4]int32{5, 9, 0, 4}, scaleEDorian},
			{"B7", 35, 51, 59, [4]int32{11, 3, 6, 9}, scaleEDorian},
		}
	}
	return [8]Chord{
		{"Em9", 40, 54, 62, [4]int32{4, 7, 11, 2}, scaleEDorian},
		{"Cmaj7", 36, 55, 64, [4]int32{0, 4, 7, 11}, scaleEDorian},
		{"Am9", 33, 52, 59, [4]int32{9, 0, 4, 7}, scaleEDorian},
		{"B7sus4", 35, 52, 57, [4]int32{11, 4, 6, 9}, scaleEDorian},
		{"Em9", 40, 54, 62, [4]int32{4, 7, 11, 2}, scaleEDorian},
		{"Gmaj7", 43, 54, 62, [4]int32{7, 11, 2, 6}, scaleEDorian},
		{"Dadd9", 38, 54, 64, [4]int32{2, 6, 9, 4}, scaleEDorian},
		{"Cmaj7", 36, 55, 64, [4]int32{0, 4, 7, 11}, scaleEDorian},
	}
}

// MovementSpec defines one of the 5 distinct movements in the interactive symphony.
type MovementSpec struct {
	Name        string
	Roman       string
	ScrollSpeed float64
	Chords      [8]Chord
}

// Movement returns one of the 5 distinct musical movements (0..4):
// I Prelude (Dm), II Awakening (Fm), III Festival Dance (Bb), IV Tempest (Dm), V Grand Finale (D major).
func Movement(idx int) MovementSpec {
	if idx < 0 {
		idx = 0
	} else if idx > 4 {
		idx = 4
	}
	switch idx {
	case 1:
		return MovementSpec{
			Name:        "AWAKENING",
			Roman:       "II",
			ScrollSpeed: 190,
			Chords: [8]Chord{
				{"Fm", 41, 53, 60, [4]int32{5, 8, 0, 3}, scaleFMinor},
				{"Db", 37, 53, 61, [4]int32{1, 5, 8, 0}, scaleFMinor},
				{"Bbm7", 34, 53, 62, [4]int32{10, 1, 5, 8}, scaleFMinor},
				{"C7", 36, 52, 64, [4]int32{0, 4, 7, 10}, scaleFMinor},
				{"Fm", 41, 56, 65, [4]int32{5, 8, 0, 3}, scaleFMinor},
				{"Eb", 39, 55, 63, [4]int32{3, 7, 10, 2}, scaleFMinor},
				{"Db", 37, 56, 65, [4]int32{1, 5, 8, 0}, scaleFMinor},
				{"C7", 36, 55, 64, [4]int32{0, 4, 7, 10}, scaleFMinor},
			},
		}
	case 2:
		return MovementSpec{
			Name:        "FESTIVAL DANCE",
			Roman:       "III",
			ScrollSpeed: 212,
			Chords: [8]Chord{
				{"Bb", 34, 53, 62, [4]int32{10, 2, 5, 9}, scaleBbMajor},
				{"F", 41, 53, 65, [4]int32{5, 9, 0, 2}, scaleBbMajor},
				{"Gm", 31, 55, 62, [4]int32{7, 10, 2, 5}, scaleBbMajor},
				{"Eb", 39, 55, 63, [4]int32{3, 7, 10, 2}, scaleBbMajor},
				{"Bb", 34, 58, 62, [4]int32{10, 2, 5, 9}, scaleBbMajor},
				{"C", 36, 55, 64, [4]int32{0, 4, 7, 10}, scaleBbMajor},
				{"F7", 41, 51, 65, [4]int32{5, 9, 0, 3}, scaleBbMajor},
				{"Bb", 34, 53, 62, [4]int32{10, 2, 5, 9}, scaleBbMajor},
			},
		}
	case 3:
		return MovementSpec{
			Name:        "TEMPEST",
			Roman:       "IV",
			ScrollSpeed: 224,
			Chords: [8]Chord{
				{"Dm", 38, 53, 62, [4]int32{2, 5, 9, 0}, scaleDMinor},
				{"Gm", 31, 55, 62, [4]int32{7, 10, 2, 5}, scaleDMinor},
				{"Bb", 34, 53, 62, [4]int32{10, 2, 5, 9}, scaleDMinor},
				{"A7", 33, 52, 61, [4]int32{9, 1, 4, 7}, scaleDMinor},
				{"Dm", 38, 57, 65, [4]int32{2, 5, 9, 0}, scaleDMinor},
				{"E7", 40, 56, 62, [4]int32{4, 8, 11, 2}, scaleDMinor},
				{"Gm", 31, 55, 62, [4]int32{7, 10, 2, 5}, scaleDMinor},
				{"A7", 33, 55, 61, [4]int32{9, 1, 4, 7}, scaleDMinor},
			},
		}
	case 4:
		return MovementSpec{
			Name:        "GRAND FINALE",
			Roman:       "V",
			ScrollSpeed: 196,
			Chords: [8]Chord{
				{"D", 38, 54, 62, [4]int32{2, 6, 9, 1}, scaleDMajor},
				{"G", 31, 55, 62, [4]int32{7, 11, 2, 6}, scaleDMajor},
				{"A", 33, 52, 61, [4]int32{9, 1, 4, 7}, scaleDMajor},
				{"D", 38, 57, 66, [4]int32{2, 6, 9, 1}, scaleDMajor},
				{"Bm", 35, 54, 62, [4]int32{11, 2, 6, 9}, scaleDMajor},
				{"G", 31, 55, 62, [4]int32{7, 11, 2, 6}, scaleDMajor},
				{"A7", 33, 55, 64, [4]int32{9, 1, 4, 7}, scaleDMajor},
				{"D", 38, 57, 66, [4]int32{2, 6, 9, 1}, scaleDMajor},
			},
		}
	default:
		return MovementSpec{
			Name:        "PRELUDE",
			Roman:       "I",
			ScrollSpeed: 175,
			Chords: [8]Chord{
				{"Dm", 38, 53, 62, [4]int32{2, 5, 9, 0}, scaleDMinor},
				{"Bb", 34, 53, 62, [4]int32{10, 2, 5, 9}, scaleDMinor},
				{"Gm", 31, 55, 62, [4]int32{7, 10, 2, 5}, scaleDMinor},
				{"A7", 33, 52, 61, [4]int32{9, 1, 4, 7}, scaleDMinor},
				{"Dm", 38, 53, 65, [4]int32{2, 5, 9, 0}, scaleDMinor},
				{"F", 41, 53, 65, [4]int32{5, 9, 0, 2}, scaleDMinor},
				{"Gm7", 31, 53, 62, [4]int32{7, 10, 2, 5}, scaleDMinor},
				{"A7", 33, 55, 61, [4]int32{9, 1, 4, 7}, scaleDMinor},
			},
		}
	}
}

// MovementChords returns either the A-section chords (phraseCycle even) or a contrasting
// B-section chord progression (phraseCycle odd) that voice-leads back via dominant pivot.
func MovementChords(mv, phraseCycle int) [8]Chord {
	if phraseCycle%2 == 0 {
		return Movement(mv).Chords
	}
	if mv < 0 {
		mv = 0
	} else if mv > 4 {
		mv = 4
	}
	switch mv {
	case 1: // Fm -> relative Ab major bridge
		return [8]Chord{
			{"Ab", 44, 56, 63, [4]int32{8, 0, 3, 7}, scaleFMinor},
			{"Eb", 39, 55, 63, [4]int32{3, 7, 10, 2}, scaleFMinor},
			{"Fm", 41, 53, 60, [4]int32{5, 8, 0, 3}, scaleFMinor},
			{"Cm", 36, 51, 60, [4]int32{0, 3, 7, 10}, scaleFMinor},
			{"Db", 37, 53, 61, [4]int32{1, 5, 8, 0}, scaleFMinor},
			{"Bbm7", 34, 53, 62, [4]int32{10, 1, 5, 8}, scaleFMinor},
			{"Eb7", 39, 55, 61, [4]int32{3, 7, 10, 1}, scaleFMinor},
			{"C7", 36, 55, 64, [4]int32{0, 4, 7, 10}, scaleFMinor},
		}
	case 2: // Bb -> relative Gm dance episode
		return [8]Chord{
			{"Gm", 31, 55, 62, [4]int32{7, 10, 2, 5}, scaleBbMajor},
			{"Dm", 38, 53, 62, [4]int32{2, 5, 9, 0}, scaleBbMajor},
			{"Eb", 39, 55, 63, [4]int32{3, 7, 10, 2}, scaleBbMajor},
			{"F", 41, 53, 65, [4]int32{5, 9, 0, 2}, scaleBbMajor},
			{"Cm", 36, 51, 60, [4]int32{0, 3, 7, 10}, scaleBbMajor},
			{"Gm", 31, 55, 62, [4]int32{7, 10, 2, 5}, scaleBbMajor},
			{"D7", 38, 54, 60, [4]int32{2, 6, 9, 0}, scaleBbMajor},
			{"F7", 41, 51, 65, [4]int32{5, 9, 0, 3}, scaleBbMajor},
		}
	case 3: // Dm -> heroic Bb/C/F storm development
		return [8]Chord{
			{"Bb", 34, 53, 62, [4]int32{10, 2, 5, 9}, scaleDMinor},
			{"C", 36, 55, 64, [4]int32{0, 4, 7, 10}, scaleDMinor},
			{"Dm", 38, 53, 62, [4]int32{2, 5, 9, 0}, scaleDMinor},
			{"F", 41, 53, 65, [4]int32{5, 9, 0, 2}, scaleDMinor},
			{"Gm", 31, 55, 62, [4]int32{7, 10, 2, 5}, scaleDMinor},
			{"Bb", 34, 58, 62, [4]int32{10, 2, 5, 9}, scaleDMinor},
			{"E7", 40, 56, 62, [4]int32{4, 8, 11, 2}, scaleDMinor},
			{"A7", 33, 55, 61, [4]int32{9, 1, 4, 7}, scaleDMinor},
		}
	case 4: // D -> anthemic Bm/G/Em/F#m bridge
		return [8]Chord{
			{"Bm", 35, 54, 62, [4]int32{11, 2, 6, 9}, scaleDMajor},
			{"G", 31, 55, 62, [4]int32{7, 11, 2, 6}, scaleDMajor},
			{"Em", 40, 55, 64, [4]int32{4, 7, 11, 2}, scaleDMajor},
			{"A", 33, 52, 61, [4]int32{9, 1, 4, 7}, scaleDMajor},
			{"F#m", 42, 54, 61, [4]int32{6, 9, 1, 4}, scaleDMajor},
			{"Bm", 35, 54, 62, [4]int32{11, 2, 6, 9}, scaleDMajor},
			{"G", 31, 55, 62, [4]int32{7, 11, 2, 6}, scaleDMajor},
			{"A7", 33, 55, 64, [4]int32{9, 1, 4, 7}, scaleDMajor},
		}
	default: // Dm -> relative F major lift
		return [8]Chord{
			{"F", 41, 53, 65, [4]int32{5, 9, 0, 2}, scaleDMinor},
			{"C", 36, 55, 64, [4]int32{0, 4, 7, 10}, scaleDMinor},
			{"Dm", 38, 53, 62, [4]int32{2, 5, 9, 0}, scaleDMinor},
			{"Am", 33, 52, 60, [4]int32{9, 0, 4, 7}, scaleDMinor},
			{"Bb", 34, 53, 62, [4]int32{10, 2, 5, 9}, scaleDMinor},
			{"Gm7", 31, 53, 62, [4]int32{7, 10, 2, 5}, scaleDMinor},
			{"E7", 40, 56, 62, [4]int32{4, 8, 11, 2}, scaleDMinor},
			{"A7", 33, 55, 61, [4]int32{9, 1, 4, 7}, scaleDMinor},
		}
	}
}

// Progression returns an 8-bar harmonic progression:
// section 0 = D minor core, section 1 = F minor reprise, section 2 = radiant lift back to D minor.
func Progression(section int) [8]Chord {
	switch section % 3 {
	case 1: // F-minor reprise (via pivot Bb/C7)
		return [8]Chord{
			{"Fm", 41, 56, 65, [4]int32{5, 8, 0, 3}, scaleFMinor},
			{"Db", 37, 53, 61, [4]int32{1, 5, 8, 0}, scaleFMinor},
			{"Bbm7", 34, 53, 62, [4]int32{10, 1, 5, 8}, scaleFMinor},
			{"C7", 36, 52, 64, [4]int32{0, 4, 7, 10}, scaleFMinor},
			{"Fm", 41, 53, 68, [4]int32{5, 8, 0, 3}, scaleFMinor},
			{"Eb", 39, 55, 63, [4]int32{3, 7, 10, 2}, scaleFMinor},
			{"Db", 37, 56, 65, [4]int32{1, 5, 8, 0}, scaleFMinor},
			{"C", 36, 55, 64, [4]int32{0, 4, 7, 10}, scaleFMinor},
		}
	case 2: // Radiant lift returning to D minor
		return [8]Chord{
			{"Bb", 34, 53, 62, [4]int32{10, 2, 5, 9}, scaleDMinor},
			{"C", 36, 55, 64, [4]int32{0, 4, 7, 10}, scaleDMinor},
			{"Dm", 38, 57, 65, [4]int32{2, 5, 9, 0}, scaleDMinor},
			{"A7", 33, 55, 64, [4]int32{9, 1, 4, 7}, scaleDMajor},
			{"Bbmaj7", 34, 58, 65, [4]int32{10, 2, 5, 9}, scaleDMinor},
			{"Gm", 31, 55, 62, [4]int32{7, 10, 2, 5}, scaleDMinor},
			{"A", 33, 52, 61, [4]int32{9, 1, 4, 9}, scaleDMajor},
			{"Dm", 38, 57, 65, [4]int32{2, 5, 9, 0}, scaleDMinor},
		}
	default: // D-minor Baroque-to-Romantic core
		return [8]Chord{
			{"Dm", 38, 53, 62, [4]int32{2, 5, 9, 0}, scaleDMinor},
			{"Bb", 34, 53, 62, [4]int32{10, 2, 5, 9}, scaleDMinor},
			{"Gm", 31, 55, 62, [4]int32{7, 10, 2, 5}, scaleDMinor},
			{"A7", 33, 52, 61, [4]int32{9, 1, 4, 7}, scaleDMinor},
			{"F", 41, 53, 65, [4]int32{5, 9, 0, 2}, scaleDMinor},
			{"C", 36, 55, 64, [4]int32{0, 4, 7, 10}, scaleDMinor},
			{"Gm7", 31, 53, 62, [4]int32{7, 10, 2, 5}, scaleDMinor},
			{"A7", 33, 55, 61, [4]int32{9, 1, 4, 7}, scaleDMinor},
		}
	}
}

// QuantizeChordTone maps a normalized vertical staff position (0.0 = top/high, 1.0 = bottom/low)
// to a rich chord tone (root, 3rd, 5th, or 7th/9th) inside a comfortable singing sub-band of
// the instrument's register, with a gentle voice-leading bias toward anchorMidi when > 0.
func QuantizeChordTone(inst InstrumentID, normY float64, chd Chord, keyShift int32, anchorMidi int32) int32 {
	if inst < 0 || inst >= NumInstruments {
		inst = InstViolin
	}
	info := Catalog[inst]
	if normY < 0 {
		normY = 0
	} else if normY > 1 {
		normY = 1
	}

	lo, hi := info.MinMidi, info.MaxMidi
	if hi-lo > 16 {
		mid := (lo + hi) / 2
		// Bias slightly warmer/sweeter for high-range melodic instruments.
		switch inst {
		case InstViolin:
			mid = 69
		case InstHarp:
			mid = 66
		case InstPiano:
			mid = 62
		case InstCello:
			mid = 50
		case InstSteelPan:
			mid = 69
		case InstMarimba:
			mid = 62
		case InstUkulele:
			mid = 65
		case InstMoogLead:
			mid = 69
		case InstCosmicArp:
			mid = 66
		case InstSpacePad:
			mid = 58
		}
		lo = mid - 8
		hi = mid + 8
		if lo < info.MinMidi {
			lo = info.MinMidi
			hi = lo + 16
		}
		if hi > info.MaxMidi {
			hi = info.MaxMidi
			lo = hi - 16
		}
		if lo < info.MinMidi {
			lo = info.MinMidi
		}
	}

	raw := float64(hi) - normY*float64(hi-lo) + float64(keyShift)
	target := raw
	if target < float64(info.MinMidi) {
		target = float64(info.MinMidi)
	} else if target > float64(info.MaxMidi) {
		target = float64(info.MaxMidi)
	}

	best := info.MinMidi
	bestScore := 1e9
	found := false
	for m := info.MinMidi; m <= info.MaxMidi; m++ {
		pc := ((m - keyShift) % 12 + 12) % 12
		inChord := false
		for _, t := range chd.Tones {
			if pc == t {
				inChord = true
				break
			}
		}
		if !inChord {
			continue
		}
		dist := float64(m) - target
		if dist < 0 {
			dist = -dist
		}
		score := dist
		if anchorMidi > 0 {
			ad := float64(m - anchorMidi)
			if ad < 0 {
				ad = -ad
			}
			score += 0.22 * ad
		}
		if !found || score < bestScore {
			found = true
			bestScore = score
			best = m
		}
	}
	if !found {
		return QuantizePitch(inst, normY, chd, keyShift)
	}
	return best
}

// QuantizePitch maps a normalized vertical staff position (0.0 = top/high, 1.0 = bottom/low)
// to the nearest scale-compatible MIDI pitch inside the instrument's authentic register.
func QuantizePitch(inst InstrumentID, normY float64, chd Chord, keyShift int32) int32 {
	if inst < 0 || inst >= NumInstruments {
		inst = InstViolin
	}
	info := Catalog[inst]
	if normY < 0 {
		normY = 0
	} else if normY > 1 {
		normY = 1
	}
	raw := float64(info.MaxMidi) - normY*float64(info.MaxMidi-info.MinMidi) + float64(keyShift)
	target := int32(raw + 0.5)
	if target < info.MinMidi {
		target = info.MinMidi
	} else if target > info.MaxMidi {
		target = info.MaxMidi
	}

	best := target
	bestDist := int32(99)
	for m := info.MinMidi; m <= info.MaxMidi; m++ {
		pc := ((m - keyShift) % 12 + 12) % 12
		inScale := false
		for _, s := range chd.Scale {
			if pc == s {
				inScale = true
				break
			}
		}
		if !inScale {
			continue
		}
		d := m - target
		if d < 0 {
			d = -d
		}
		if d < bestDist {
			bestDist = d
			best = m
		}
	}
	return best
}
