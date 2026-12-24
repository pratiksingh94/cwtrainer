package cwtrainer

import (
	"strings"
	"unicode"
)

var charToMorse = map[rune]string{
	'A': ".-",
	'B': "-...",
	'C': "-.-.",
	'D': "-..",
	'E': ".",
	'F': "..-.",
	'G': "--.",
	'H': "....",
	'I': "..",
	'J': ".---",
	'K': "-.-",
	'L': ".-..",
	'M': "--",
	'N': "-.",
	'O': "---",
	'P': ".--.",
	'Q': "--.-",
	'R': ".-.",
	'S': "...",
	'T': "-",
	'U': "..-",
	'V': "...-",
	'W': ".--",
	'X': "-..-",
	'Y': "-.--",
	'Z': "--..",

	'0': "-----",
	'1': ".----",
	'2': "..---",
	'3': "...--",
	'4': "....-",
	'5': ".....",
	'6': "-....",
	'7': "--...",
	'8': "---..",
	'9': "----.",

	'.': ".-.-.-",
	',': "--..--",
	'?': "..--..",
	'/': "-..-.",
	'=': "-...-",
	'-': "-....-",
	'+': ".-.-.",
	'@': ".--.-.",
}

var morseToChar map[string]rune

func init() {
	morseToChar = make(map[string]rune, len(charToMorse))
	for ch, code := range charToMorse {
		morseToChar[code] = ch
	}
}

func TextToMorse(text string) string {
	words := strings.Fields(strings.ToUpper(text))
	var outWords []string

	for _, w := range words {
		var codes []string
		for _, r := range w {
			if code, ok := charToMorse[unicode.ToUpper(r)]; ok {
				codes = append(codes, code)
			}
		}

		if len(codes) > 0 {
			outWords = append(outWords, strings.Join(codes, " "))
		}
	}

	return strings.Join(outWords, " / ")
}

func DitDurationSec(wpm float64) float64 {
	if wpm <= 0 {
		wpm = 20
	}

	return 1.2 / wpm
}
