package cwtrainer

import (
	"math"
	"strings"
)

const (
	defaultSampleRate = 44100
	rampDurationSec   = 0.005 // 5ms attack / realease to prevent key clicks
	amplitude         = 0.8
)

func EncodeTextToSamples(text string, wpm, toneHz float64, sampleRate int) []float64 {
	if sampleRate <= 0 {
		sampleRate = defaultSampleRate
	}

	ditSec := DitDurationSec(wpm)
	ditSamples := int(math.Round(ditSec * float64(sampleRate)))

	rampSamples := int(math.Round(rampDurationSec * float64(sampleRate)))
	if rampSamples > ditSamples/2 {
		rampSamples = ditSamples / 2
	}

	var samples []float64
	phase := 0.0
	phaseInc := 2.0 * math.Pi * toneHz / float64(sampleRate)

	appendTone := func(units int) {
		n := units * ditSamples
		for i := 0; i < n; i++ {
			env := 1.0
			if rampSamples > 0 {
				if i < rampSamples {
					env = 0.5 * (1.0 - math.Cos(math.Pi*float64(i)/float64(rampSamples)))
				} else if i >= n-rampSamples {
					rem := n - 1 - i
					env = 0.5 * (1.0 - math.Cos(math.Pi*float64(rem)/float64(rampSamples)))
				}
			}

			samples = append(samples, amplitude*env*math.Sin(phase))
			phase += phaseInc
		}
	}

	appendSilence := func(units int) {
		n := units * ditSamples
		for i := 0; i < n; i++ {
			samples = append(samples, 0)
		}
	}

	appendSilence(2)

	words := strings.Fields(strings.ToUpper(text))
	for wi, w := range words {
		if wi > 0 {
			appendSilence(7)
		}

		for li, r := range w {
			code, ok := charToMorse[r]
			if !ok {
				continue
			}

			if li > 0 {
				appendSilence(3)
			}

			for si, sym := range code {
				if si > 0 {
					appendSilence(1)
				}

				if sym == '.' {
					appendTone(1)
				} else if sym == '-' {
					appendTone(3)
				}
			}
		}

	}
	appendSilence(2)
	return samples
}
