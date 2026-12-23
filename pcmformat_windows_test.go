package winmm

import (
	"testing"
	"unsafe"
)

func TestPCMFormat(t *testing.T) {
	for channels, mask := range map[int]uint32{1: 0, 2: 0, 4: 0x33, 6: 0x3f, 8: 0x63f} {
		header := PCMFormat(channels, 48000, 16)
		format := (*extensiblePCM)(unsafe.Pointer(header))
		if unsafe.Sizeof(*format) != 40 || unsafe.Offsetof(format.validBits) != 18 || format.mask != mask || header.NBlockAlign != uint16(channels*2) || header.NAvgBytesPerSec != uint32(channels*96000) {
			t.Fatalf("unexpected PCM layout for %d channels: %+v",
				channels,
				format)
		}

		if mask == 0 {
			if header.WFormatTag != WAVE_FORMAT_PCM || header.CbSize != 0 {
				t.Fatal("invalid PCM header")
			}
		} else if header.WFormatTag != 0xfffe || header.CbSize != 22 || format.validBits != 16 || format.subformat[0] != 1 {
			t.Fatal("invalid extended PCM header")
		}
	}
}
