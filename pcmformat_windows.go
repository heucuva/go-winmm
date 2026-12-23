package winmm

import (
	"unsafe"

	"golang.org/x/sys/windows"
)

type extensiblePCM struct {
	tag, channels                 uint16
	rate, bytesPerSecond          uint32
	align, bits, extra, validBits uint16
	mask                          uint32
	subformat                     windows.GUID
}

const pcmExtensionSize = uint16(unsafe.Sizeof(extensiblePCM{}) - unsafe.Offsetof(extensiblePCM{}.validBits))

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
		format.mask = KSAUDIO_SPEAKER_QUAD
	case 6:
		format.mask = KSAUDIO_SPEAKER_5POINT1
	case 8:
		format.mask = KSAUDIO_SPEAKER_7POINT1_SURROUND
	}

	if channels > 2 || bits > 16 {
		format.tag = WAVE_FORMAT_EXTENSIBLE
		format.extra = pcmExtensionSize
		format.validBits = format.bits
		format.subformat = KSDATAFORMAT_SUBTYPE_PCM
	}

	return (*WAVEFORMATEX)(unsafe.Pointer(format))
}
