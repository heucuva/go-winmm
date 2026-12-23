package winmm

import (
	"testing"
	"unsafe"

	"golang.org/x/sys/windows"
)

func TestPCMFormat(t *testing.T) {
	pcmSubtype, err := windows.GUIDFromString("{00000001-0000-0010-8000-00AA00389B71}")
	if err != nil {
		t.Fatal(err)
	}

	for _, test := range []struct {
		channels, bits int
		extensible     bool
		mask           uint32
	}{
		{1, 8, false, 0}, {2, 8, false, 0},
		{1, 16, false, 0}, {2, 16, false, 0},
		{1, 24, true, 0}, {2, 24, true, 0},
		{1, 32, true, 0}, {2, 32, true, 0},
		{3, 16, true, 0}, {4, 16, true, 0x33},
		{5, 16, true, 0}, {6, 16, true, 0x3f},
		{7, 16, true, 0}, {8, 16, true, 0x63f},
		{6, 24, true, 0x3f}, {8, 32, true, 0x63f},
	} {
		header := PCMFormat(test.channels, 48000, test.bits)
		format := (*extensiblePCM)(unsafe.Pointer(header))
		align := test.channels * (test.bits / 8)
		if unsafe.Sizeof(*format) != 40 || unsafe.Offsetof(format.validBits) != 18 || format.mask != test.mask ||
			header.NBlockAlign != uint16(align) || header.NAvgBytesPerSec != uint32(align*48000) || header.WBitsPerSample != uint16(test.bits) {
			t.Errorf("unexpected PCM layout for %+v: %+v",
				test,
				format)
		}

		if !test.extensible {
			if header.WFormatTag != WAVE_FORMAT_PCM || header.CbSize != 0 {
				t.Errorf("expected legacy PCM for %+v: %+v",
					test,
					header)
			}
		} else if header.WFormatTag != 0xfffe || header.CbSize != 22 || format.validBits != uint16(test.bits) ||
			unsafe.Offsetof(format.subformat) != 24 || format.subformat != pcmSubtype {
			t.Errorf("expected extensible PCM for %d channels at %d bits: %+v",
				test.channels,
				test.bits,
				format)
		}
	}
}
