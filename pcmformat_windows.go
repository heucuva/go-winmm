package winmm

import "unsafe"

type extensiblePCM struct {
	tag, channels                 uint16
	rate, bytesPerSecond          uint32
	align, bits, extra, validBits uint16
	mask                          uint32
	subformat                     [16]byte
}

func PCMFormat(channels, sampleRate, bits int) *WAVEFORMATEX {
	align := channels * bits / 8
	format := &extensiblePCM{
		tag:            WAVE_FORMAT_PCM,
		channels:       uint16(channels),
		rate:           uint32(sampleRate),
		bytesPerSecond: uint32(sampleRate * align),
		align:          uint16(align),
		bits:           uint16(bits),
	}

	switch channels {
	case 4:
		format.mask = 0x33
	case 6:
		format.mask = 0x3f
	case 8:
		format.mask = 0x63f
	}

	if format.mask != 0 {
		format.tag, format.extra, format.validBits = 0xfffe, 22, uint16(bits)
		format.subformat = [16]byte{1, 0, 0, 0, 0, 0, 0x10, 0, 0x80, 0, 0, 0xaa, 0, 0x38, 0x9b, 0x71}
	}

	return (*WAVEFORMATEX)(unsafe.Pointer(format))
}
