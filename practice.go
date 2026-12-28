package cwtrainer

import (
	"math/rand"
	"strings"
	"time"
)

var cwWords = []string{
	"CQ", "DE", "K", "AR", "SK", "RST", "QTH", "QSL", "QSO", "QRZ", "QRM", "QRN", "QSB", "OM", "YL", "TNX", "FB", "73", "88", "WX", "ANT", "RIG", "PWR", "NAME", "HR", "TU", "HW", "CPY",
}

const alphaNum = "ABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
const letters = "ABCDEFGHIJKLMNOPQRSTUVWXYZ"
const digits = "0123456789"

func GeneratePracticeText(mode string, count int) string {
	if count <= 0 {
		count = 5
	}

	rng := rand.New(rand.NewSource(time.Now().UnixNano()))
	out := make([]string, 0, count)

	switch strings.ToLower(mode) {
	case "callsigns", "calls":
		prefixes := []string{"VU2", "VU3", "W", "K", "JA", "G", "DL", "VK"}

		for i := 0; i < count; i++ {
			p := prefixes[rng.Intn(len(prefixes))]
			suffixLen := 2 + rng.Intn(2)

			var b strings.Builder
			b.WriteString(p)

			if len(p) <= 2 {
				b.WriteByte(digits[rng.Intn(len(digits))])
			}

			for j := 0; j < suffixLen; j++ {
				b.WriteByte(letters[rng.Intn(len(letters))])
			}

			out = append(out, b.String())
		}

	case "words", "qcodes":
		for i := 0; i < count; i++ {
			out = append(out, cwWords[rng.Intn(len(cwWords))])
		}

	default:
		for i := 0; i < count; i++ {
			var b strings.Builder
			for j := 0; j < 5; j++ {
				b.WriteByte(alphaNum[rng.Intn(len(alphaNum))])
			}

			out = append(out, b.String())
		}
	}

	return strings.Join(out, " ")
}

func ScoreCopy(expected, got string) (int, int, float64) {
	exp := strings.ToUpper(strings.TrimSpace(expected))
	ans := strings.ToUpper(strings.TrimSpace(got))

	exp = strings.Join(strings.Fields(exp), " ")
	ans = strings.Join(strings.Fields(ans), " ")

	if len(exp) == 0 {
		return 0, 0, 0
	}

	correct := 0
	limit := len(exp)

	if len(ans) < limit {
		limit = len(ans)
	}

	for i := 0; i < limit; i++ {
		if exp[i] == ans[i] {
			correct++
		}
		// fmt.Println(correct)
	}

	acc := (float64(correct) / float64(len(exp))) * 100.0
	// fmt.Println(acc)
	return correct, len(exp), acc
}
