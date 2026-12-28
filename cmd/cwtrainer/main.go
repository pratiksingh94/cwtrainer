package main

import (
	"bufio"
	"cwtrainer"
	"flag"
	"fmt"
	"os"
	"os/exec"
)

func main() {
	// fmt.Println("hi")

	if len(os.Args) < 2 {
		printHelp()
		os.Exit(1)
	}

	switch os.Args[1] {
	case "help", "-h", "--help":
		printHelp()
	case "encode":
		fs := flag.NewFlagSet("encode", flag.ExitOnError)
		text := fs.String("text", "", "text to encode")
		out := fs.String("out", "", "output WAV file")
		wpm := fs.Float64("wpm", 20, "speed in words per minute")
		tone := fs.Float64("tone", 700, "CW tone frequency in Hz")
		rate := fs.Int("rate", 44100, "sample rate in Hz")
		_ = fs.Parse(os.Args[2:])

		if *text == "" || *out == "" {
			fmt.Fprintf(os.Stderr, "missing -text or -out flag: use --help dumbo :3\n")
			os.Exit(1)
		}

		samples := cwtrainer.EncodeTextToSamples(*text, *wpm, *tone, *rate)
		if err := cwtrainer.WriteWAV(*out, samples, *rate); err != nil {
			fmt.Fprintf(os.Stderr, "error writing WAV: %v\n", err)
			os.Exit(1)
		}

		fmt.Printf("Morse: %s\n", cwtrainer.TextToMorse(*text))
		fmt.Printf("Wrote %s (%.2fs, %.0f WPM. %.0f Hz)\n", *out, float64(len(samples))/float64(*rate), *wpm, *tone)

	case "decode":
		fs := flag.NewFlagSet("decode", flag.ExitOnError)
		in := fs.String("in", "", "input WAV file")
		tone := fs.Float64("tone", 700, "expected CW tone frequency in Hz")
		wpm := fs.Float64("wpm", 0, "WPM (0 = auto-detect)")
		_ = fs.Parse(os.Args[2:])

		if *in == "" {
			fmt.Fprintf(os.Stderr, "missing -in flag: use --help dumbo :3\n")
			os.Exit(1)
		}

		samples, rate, err := cwtrainer.ReadWAV(*in)
		if err != nil {
			fmt.Fprintf(os.Stderr, "error reading WAV: %v\n", err)
			os.Exit(1)
		}

		text, morse := cwtrainer.DecodeSamplesToText(samples, rate, *tone, *wpm)
		fmt.Printf("Morse: %s\n", morse)
		fmt.Printf("Text: %s\n", text)

	case "practice":
		fs := flag.NewFlagSet("practice", flag.ExitOnError)
		mode := fs.String("mode", "words", "training mode: words | callsign | groups")
		count := fs.Int("count", 5, "number of items to generate")
		wpm := fs.Float64("wpm", 15, "speed in words per minute")
		tone := fs.Float64("tone", 700, "CW tone frequency in Hz")
		rate := fs.Int("rate", 44100, "sample rate in Hz")
		out := fs.String("out", "", "output WAV file")
		play := fs.Bool("play", true, "try to auto-play audio")
		_ = fs.Parse(os.Args[2:])

		if *out == "" {
			fmt.Fprintf(os.Stderr, "missing -out flag: use --help dumbo :3\n")
			os.Exit(1)
		}

		target := cwtrainer.GeneratePracticeText(*mode, *count)
		samples := cwtrainer.EncodeTextToSamples(target, *wpm, *tone, *rate)

		if err := cwtrainer.WriteWAV(*out, samples, *rate); err != nil {
			fmt.Fprintf(os.Stderr, "error writing WAV: %v\n", err)
			os.Exit(1)
		}

		fmt.Printf("Generated %s (%s, %d items, %.0f WPM, %.0f Hz)\n", *out, *mode, *count, *wpm, *tone)

		if *play {
			playAudio(*out)
		}

		fmt.Print("Type what you copied: ")
		reader := bufio.NewReader(os.Stdin)
		input, _ := reader.ReadString('\n')

		correct, total, acc := cwtrainer.ScoreCopy(target, input)
		// fmt.Println(correct, total, acc)

		fmt.Printf("\nExpected: %s\n", target)
		fmt.Printf("Morse: %s\n", cwtrainer.TextToMorse(target))
		fmt.Printf("Score: %d/%d (%.1f%%)\n", correct, total, acc)

	default:
		fmt.Fprintf(os.Stderr, "unknown subcommand: %s\n", os.Args[1])
		printHelp()
		os.Exit(1)
	}

}

func printHelp() {
	fmt.Print(`cwtrainer - Morse / CW encoder & decoder (and trainer in future) CLI

Usage:
	cwtrainer <command> [flags]

Commands:
	encode   - Encode text into a CW (morse) 16-bit mono WAV file
	decode   - Decode a CW WAV file back to morse and text
	practice - Practice a lil (different modes)
	help     - Show this help message

Encode flags:
	-text string    Text to encode
	-out  string 	Output WAV file
	-wpm  float 	Speed in words per minute (default 20)
	-tone float 	CW tone frequency in Hz (default 700)
	-rate int	Sample rate in Hz (default 44100)
Decode flags:
	-in   string 	Input WAV file
	-tone float 	Expected CW tone freq in Hz (default 700)
	-wpm  float 	WPM, 0 = auto-detect (default 0)
Practice flags:
	-mode  string 	training mode: words | callsign | groups (default words)
	-count int	number of items to generate
	-wpm   float 	Speed in words per minute (default 15)
	-tone  float 	CW tone frequency in Hz (default 700)
	-rate  int	Sample rate in Hz (default 44100)
	-out   string 	Output WAV file
	-play  bool 	Play the file automatically
`)
}

func playAudio(path string) {
	players := [][]string{
		{"aplay", "-q", path},
		{"mpv", "--no-video", "--really-quiet", path},
		{"ffplay", "-nodisp", "-autoexit", "-loglevel", "quiet", path},
	}

	for _, p := range players {
		if _, err := exec.LookPath(p[0]); err == nil {
			cmd := exec.Command(p[0], p[1:]...)

			if err := cmd.Run(); err == nil {
				return

			}
		}
	}

	fmt.Printf("no audio player found, play %s manually\n", path)
}
