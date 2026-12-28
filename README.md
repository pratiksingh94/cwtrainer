# CWTrainer
a CLI to encode, decode and practice CW (morse code)

zero-depedency btw

_not the best trainer you want tbh_

## lil AI declaration
> hi, i made this project in just  less than <5 hours, cuz i just wanted to get some extra hours for Phantom by HackClub

> 0% AI was used to write any code in this project, i have done 2 projects with almost same DSP maths so this is very easy for now me (made VU50 and Chud, both uses Goertzel Magnitude or similar DSP maths, and also manual wav reader/writer too)

> ts ez fool



## Installation
first git clone the repo, then in the directory:

```bash
go build -o cwtrainer ./cmd/cwtrainer
```
now copy the binary into your `PATH` if you want, to use anywhere

```bash
# or run directly:
go run ./cmd/cwtrainer/ <command>
```

## Usage & commands
```bash
cwtrainer <command> [flags]
```

help command output cuz i am lazy:
```
cwtrainer - Morse / CW encoder & decoder (and trainer in future) CLI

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
```

## Examples
1. **Encode text to WAV**
```bash
cwtrainer encode -text "CQ CQ DE VU39FW K" -wpm 20 -tone 700 -out cq.wav
```

> note: only `-text` and `-out` flags are required, rest are optional with those values as default

2. **Decode a WAV file (auto-detect WPM)**
```bash
cwtrainer decode -in cq.wav
```

> note: `-in` is required

3. **Practice copying**

```bash
# random callsigns
cwtrainer practice -mode callsigns -count 5 -wpm 15
```

```bash
# common CW words and Q-codes
cwtrainer practice -mode words -count 6 -wpm 18
```

```bash
# random 5-character groups without auto-play
cwtrainer practice -mode groups -play=false
```

> note: only `-mode` is required, rest are optional
