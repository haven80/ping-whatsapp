package main

import (
	"errors"
	"syscall"
	"time"
	"unsafe"
)

// decodeAudioPlatform: M4A/AAC e gli altri formati audio con Media Foundation di Windows.
var (
	gMediaTypeAudio  = guid("{73647561-0000-0010-8000-00AA00389B71}")
	gAudioFormatPCM  = guid("{00000001-0000-0010-8000-00AA00389B71}")
	gMTAudioChannels = guid("{37e48bf5-645e-4c5b-89de-ada9e29b696a}")
	gMTAudioRate     = guid("{5faeeae7-0290-4c31-9e8a-c534f68d9dba}")
	gMTAudioBits     = guid("{f2deb57f-40fa-4764-aa33-ed4f2d1ff669}")
)

const firstAudioStream = 0xFFFFFFFD

func decodeAudioPlatform(path string) (clip *audioClip, err error) {
	err = withCOM(func() error {
		var reader unsafe.Pointer
		p, _ := syscall.UTF16PtrFromString(path)
		if hr, _, _ := pMFCreateSourceReaderFromURL.Call(uintptr(unsafe.Pointer(p)), 0, uintptr(unsafe.Pointer(&reader))); failed(hr) {
			return errNoAudioDecoder
		}
		defer release(reader)
		vcall(reader, readerSetStreamSelection, allStreams, 0)
		vcall(reader, readerSetStreamSelection, firstAudioStream, 1)
		// PCM a 16 bit: il decoder di sistema converte; canali e frequenza li si legge dopo
		var mt unsafe.Pointer
		pMFCreateMediaType.Call(uintptr(unsafe.Pointer(&mt)))
		setGUID(mt, &gMTMajorType, &gMediaTypeAudio)
		setGUID(mt, &gMTSubtype, &gAudioFormatPCM)
		setU32(mt, &gMTAudioBits, 16)
		hr := vcall(reader, readerSetCurrentMediaType, firstAudioStream, 0, uintptr(mt))
		release(mt)
		if failed(hr) {
			return errNoAudioDecoder
		}
		var cur unsafe.Pointer
		if failed(vcall(reader, readerGetCurrentMediaType, firstAudioStream, uintptr(unsafe.Pointer(&cur)))) {
			return errNoAudioDecoder
		}
		var ch, rate uint32
		vcall(cur, attrGetUINT32, uintptr(unsafe.Pointer(&gMTAudioChannels)), uintptr(unsafe.Pointer(&ch)))
		vcall(cur, attrGetUINT32, uintptr(unsafe.Pointer(&gMTAudioRate)), uintptr(unsafe.Pointer(&rate)))
		release(cur)
		if ch < 1 || ch > 8 || rate == 0 {
			return errNoAudioDecoder
		}
		limit := int(audioMaxLen/time.Second) * int(rate) * int(ch) * 2
		var raw []byte
		for len(raw) < limit {
			var actual, flags uint32
			var ts int64
			var sample unsafe.Pointer
			hr := vcall(reader, readerReadSample, firstAudioStream, 0,
				uintptr(unsafe.Pointer(&actual)), uintptr(unsafe.Pointer(&flags)), uintptr(unsafe.Pointer(&ts)), uintptr(unsafe.Pointer(&sample)))
			if failed(hr) || flags&0x2 != 0 {
				release(sample)
				break
			}
			if sample == nil {
				continue
			}
			var buf unsafe.Pointer
			if !failed(vcall(sample, sampleConvertToContiguous, uintptr(unsafe.Pointer(&buf)))) {
				var ptr unsafe.Pointer
				var maxLen, curLen uint32
				if !failed(vcall(buf, bufferLock, uintptr(unsafe.Pointer(&ptr)), uintptr(unsafe.Pointer(&maxLen)), uintptr(unsafe.Pointer(&curLen)))) {
					raw = append(raw, unsafe.Slice((*byte)(ptr), curLen)...)
					vcall(buf, bufferUnlock)
				}
				release(buf)
			}
			release(sample)
		}
		if len(raw) == 0 {
			return errors.New("audio vuoto")
		}
		// solo i primi due canali (o uno, raddoppiato)
		n := len(raw) / 2 / int(ch)
		s := make([]int16, 0, n*2)
		for i := 0; i < n; i++ {
			base := i * int(ch) * 2
			l := int16(uint16(raw[base]) | uint16(raw[base+1])<<8)
			r := l
			if ch >= 2 {
				r = int16(uint16(raw[base+2]) | uint16(raw[base+3])<<8)
			}
			s = append(s, l, r)
		}
		clip = &audioClip{pcm: resampleStereo(toStereoBytes(s, 2), int(rate))}
		return nil
	})
	return clip, err
}
