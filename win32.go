//go:build windows
// +build windows

package winmm

import (
	"golang.org/x/sys/windows"
)

const (
	// WAVERR_STILLPLAYING defines a value equal to the WAVERR_STILLPLAYING error code from winmm api
	WAVERR_STILLPLAYING = uintptr(33)

	// WAVE_FORMAT_PCM specifies PCM wave format
	WAVE_FORMAT_PCM        = uint16(0x0001)
	WAVE_FORMAT_EXTENSIBLE = uint16(0xfffe)

	KSAUDIO_SPEAKER_QUAD             = uint32(0x33)
	KSAUDIO_SPEAKER_5POINT1          = uint32(0x3f)
	KSAUDIO_SPEAKER_7POINT1_SURROUND = uint32(0x63f)

	// WAVE_MAPPER specifies the system default configured wave device
	WAVE_MAPPER = uint32(0xFFFFFFFF)
)

var KSDATAFORMAT_SUBTYPE_PCM = windows.GUID{
	Data1: uint32(WAVE_FORMAT_PCM),
	Data2: 0x0000,
	Data3: 0x0010,
	Data4: [8]byte{0x80, 0x00, 0x00, 0xaa, 0x00, 0x38, 0x9b, 0x71},
}

// HWAVEOUT is a handle for a WAVEOUT device
type HWAVEOUT windows.Handle

// WAVEHDR is a structure containing the details about a circular buffer of wave data
type WAVEHDR struct {
	LpData          uintptr
	DwBufferLength  uint32
	DwBytesRecorded uint32
	DwUser          uintptr
	DwFlags         uint32
	DwLoops         uint32
	LpNext          uintptr
	Reserved        uintptr
}

// WAVEFORMATEX is a structure containing data about a wave format
type WAVEFORMATEX struct {
	WFormatTag      uint16
	NChannels       uint16
	NSamplesPerSec  uint32
	NAvgBytesPerSec uint32
	NBlockAlign     uint16
	WBitsPerSample  uint16
	CbSize          uint16
}
