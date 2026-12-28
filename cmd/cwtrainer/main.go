package main

import (
	"cwtrainer"
	"flag"
	"fmt"
	"os"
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
`)
}
