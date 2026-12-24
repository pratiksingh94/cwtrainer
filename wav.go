package cwtrainer

import (
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
)

func WriteWAV(path string, samples []float64, sampleRate int) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()

	numSamples := uint32(len(samples))
	byteRate := uint32(sampleRate * 2)
	dataSize := numSamples * 2
	riffSize := 36 + dataSize

	if _, err := f.Write([]byte("RIFF")); err != nil {
		return err
	}

	if err := binary.Write(f, binary.LittleEndian, riffSize); err != nil {
		return err
	}

	if _, err := f.Write([]byte("WAVE")); err != nil {
		return err
	}

	if _, err := f.Write([]byte("fmt ")); err != nil {
		return err
	}

	if err := binary.Write(f, binary.LittleEndian, uint32(16)); err != nil {
		return err
	}

	if err := binary.Write(f, binary.LittleEndian, uint16(1)); err != nil {
		return err
	}

	if err := binary.Write(f, binary.LittleEndian, uint16(1)); err != nil {
		return err
	}

	if err := binary.Write(f, binary.LittleEndian, uint32(sampleRate)); err != nil {
		return err
	}

	if err := binary.Write(f, binary.LittleEndian, byteRate); err != nil {
		return err
	}

	if err := binary.Write(f, binary.LittleEndian, uint16(2)); err != nil {
		return err
	}

	if err := binary.Write(f, binary.LittleEndian, uint16(16)); err != nil {
		return err
	}

	if _, err := f.Write([]byte("data")); err != nil {
		return err
	}

	if err := binary.Write(f, binary.LittleEndian, dataSize); err != nil {
		return err
	}

	pcm := make([]int16, len(samples))
	for i, s := range samples {
		if s > 1.0 {
			s = 1.0
		} else if s < -1.0 {
			s = -1.0
		}

		pcm[i] = int16(math.Round(s * 32767.0))
	}

	return binary.Write(f, binary.LittleEndian, pcm)
}

func ReadWAV(path string) ([]float64, int, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, 0, err
	}
	defer f.Close()

	var riff [4]byte
	if _, err := io.ReadFull(f, riff[:]); err != nil {
		return nil, 0, err
	}

	if string(riff[:]) != "RIFF" {
		return nil, 0, errors.New("not a RIFF file")
	}

	var riffSize uint32
	if err := binary.Read(f, binary.LittleEndian, &riffSize); err != nil {
		return nil, 0, err
	}

	var wave [4]byte
	if _, err := io.ReadFull(f, wave[:]); err != nil {
		return nil, 0, err
	}

	if string(wave[:]) != "WAVE" {
		return nil, 0, errors.New("not a WAVE file")
	}

	var (
		sampleRate    uint32
		numChannels   uint16
		bitsPerSample uint16
		fmtFound      bool
		rawData       []byte
	)

	for {
		var chunkID [4]byte
		if _, err := io.ReadFull(f, chunkID[:]); err != nil {
			if err == io.EOF {
				break
			}
			return nil, 0, err
		}

		var chunkSize uint32
		if err := binary.Read(f, binary.LittleEndian, &chunkSize); err != nil {
			return nil, 0, err
		}

		switch string(chunkID[:]) {
		case "fmt ":
			var audioFmt uint16
			var byteRate uint32
			var blockAlign uint16

			if err := binary.Read(f, binary.LittleEndian, &audioFmt); err != nil {
				return nil, 0, err
			}

			if err := binary.Read(f, binary.LittleEndian, &numChannels); err != nil {
				return nil, 0, err
			}

			if err := binary.Read(f, binary.LittleEndian, &sampleRate); err != nil {
				return nil, 0, err
			}

			if err := binary.Read(f, binary.LittleEndian, &byteRate); err != nil {
				return nil, 0, err
			}

			if err := binary.Read(f, binary.LittleEndian, &blockAlign); err != nil {
				return nil, 0, err
			}

			if err := binary.Read(f, binary.LittleEndian, &bitsPerSample); err != nil {
				return nil, 0, err
			}

			if audioFmt != 1 || bitsPerSample != 16 {
				return nil, 0, fmt.Errorf("unsupported WAV format: fmt=%d bits=%d (need 16-bit PCM)", audioFmt, bitsPerSample)
			}
			if chunkSize > 16 {
				if _, err := f.Seek(int64(chunkSize-16), io.SeekCurrent); err != nil {
					return nil, 0, err
				}
			}
			fmtFound = true
		case "data":
			rawData = make([]byte, chunkSize)
			if _, err := io.ReadFull(f, rawData); err != nil {
				return nil, 0, err
			}
		default:
			if _, err := f.Seek(int64(chunkSize), io.SeekCurrent); err != nil {
				return nil, 0, err
			}
		}

		if chunkSize%2 == 1 {
			if _, err := f.Seek(1, io.SeekCurrent); err != nil {
				return nil, 0, err
			}
		}
	}

	if !fmtFound || rawData == nil {
		return nil, 0, errors.New("missing fmt or data chunk in WAV")
	}

	bytesPerFrame := int(numChannels) * 2
	numFrames := len(rawData) / bytesPerFrame
	samples := make([]float64, numFrames)

	for i := 0; i < numFrames; i++ {
		var sum float64

		for ch := 0; ch < int(numChannels); ch++ {
			offset := i*bytesPerFrame + ch*2
			val := int16(binary.LittleEndian.Uint16(rawData[offset : offset+2]))
			sum += float64(val) / 32768.0
		}

		samples[i] = sum / float64(numChannels)
	}

	return samples, int(sampleRate), nil
}
