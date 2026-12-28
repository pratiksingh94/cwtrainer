package cwtrainer

import (
	"math"
	"sort"
	"strings"
)

type run struct {
	on     bool
	blocks int
}

func goertzelMag(block []float64, sampleRate int, targetHz float64) float64 {
	n := len(block)
	if n == 0 {
		return 0
	}

	omega := 2.0 * math.Pi * targetHz / float64(sampleRate)
	coeff := 2.0 * math.Cos(omega)

	var s1, s2 float64
	for _, x := range block {
		s0 := x + coeff*s1 - s2
		s2 = s1
		s1 = s0
	}

	power := s1*s1 + s2*s2 - coeff*s1*s2
	if power < 0 {
		power = 0
	}

	return math.Sqrt(power) / float64(n)
}

func DecodeSamplesToText(samples []float64, sampleRate int, toneHz, wpm float64) (string, string) {
	blockSize := int(math.Round(0.005 * float64(sampleRate)))
	if blockSize < 16 {
		blockSize = 16
	}

	numBlocks := len(samples) / blockSize
	if numBlocks == 0 {
		return "", ""
	}

	mags := make([]float64, numBlocks)
	maxMag := 0.0

	for i := 0; i < numBlocks; i++ {
		start := i * blockSize

		m := goertzelMag(samples[start:start+blockSize], sampleRate, toneHz)
		mags[i] = m

		if m > maxMag {
			maxMag = m
		}
	}

	if maxMag < 1e-4 {
		return "", ""
	}

	thresh := maxMag * 0.35
	var runs []run

	curOn := mags[0] >= thresh
	curLen := 1
	for i := 1; i < numBlocks; i++ {
		isOn := mags[i] >= thresh
		if isOn == curOn {
			curLen++
		} else {
			runs = append(runs, run{on: curOn, blocks: curLen})
			curOn = isOn
			curLen = 1
		}
	}

	runs = append(runs, run{on: curOn, blocks: curLen})

	//
	//
	//
	// glitches fix
	ditBlocks := 0.0
	if wpm > 0 {
		ditBlocks = (DitDurationSec(wpm) * float64(sampleRate)) / float64(blockSize)
	} else {
		var onLens []int
		for _, r := range runs {
			if r.on && r.blocks >= 2 {
				onLens = append(onLens, r.blocks)
			}
		}

		if len(onLens) == 0 {
			return "", ""
		}

		sort.Ints(onLens)
		idx := len(onLens) / 10
		ditBlocks = float64(onLens[idx])
	}

	var morseOut strings.Builder
	var textOut strings.Builder
	var curSymbol strings.Builder

	flushChar := func() {
		if curSymbol.Len() == 0 {
			return
		}

		code := curSymbol.String()
		morseOut.WriteString(code)

		if ch, ok := morseToChar[code]; ok {
			textOut.WriteRune(ch)
		} else {
			textOut.WriteRune('?')
		}

		curSymbol.Reset()

	}

	for _, r := range runs {
		units := float64(r.blocks) / ditBlocks
		if r.on {
			if units < 2.0 {
				curSymbol.WriteByte('.')
			} else {
				curSymbol.WriteByte('-')
			}
		} else {
			if units >= 5.0 {
				flushChar()

				if morseOut.Len() > 0 && !strings.HasSuffix(morseOut.String(), " / ") {
					morseOut.WriteString(" / ")
					textOut.WriteByte(' ')
				}
			} else if units >= 2.0 {
				flushChar()

				if morseOut.Len() > 0 && !strings.HasSuffix(morseOut.String(), " ") {
					morseOut.WriteByte(' ')
				}
			}
		}
	}

	flushChar()

	return strings.TrimSpace(textOut.String()), strings.TrimSpace(morseOut.String())
}
