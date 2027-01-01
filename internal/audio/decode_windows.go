package audio

// Декодування M4A/AAC через вбудований у Windows Media Foundation.

import (
	"errors"
	"fmt"
	"runtime"
	"syscall"
	"unsafe"

	"github.com/gopxl/beep/v2"
	"golang.org/x/sys/windows"
)

var (
	mfplat      = windows.NewLazySystemDLL("mfplat.dll")
	mfreadwrite = windows.NewLazySystemDLL("mfreadwrite.dll")

	procStartup         = mfplat.NewProc("MFStartup")
	procShutdown        = mfplat.NewProc("MFShutdown")
	procCreateMediaType = mfplat.NewProc("MFCreateMediaType")
	procCreateReader    = mfreadwrite.NewProc("MFCreateSourceReaderFromURL")

	keyMajorType  = guid("{48eba18e-f8c9-4687-bf11-0a74c9f96a8f}")
	keySubtype    = guid("{f7e34c9a-42e8-4714-b74b-cb29d72c35e5}")
	keyChannels   = guid("{37e48bf5-645e-4c5b-89de-ada9e29b696a}")
	keySampleRate = guid("{5faeeae7-0290-4c31-9e8a-c534f68d9dba}")
	keyBits       = guid("{f2deb57f-40fa-4764-aa33-ed4f2d1ff669}")
	typeAudio     = guid("{73647561-0000-0010-8000-00aa00389b71}")
	formatPCM     = guid("{00000001-0000-0010-8000-00aa00389b71}")
)

const (
	mfVersion        = 0x00020070
	firstAudioStream = 0xFFFFFFFD
	flagEndOfStream  = 0x2

	// номери методів у таблицях COM-інтерфейсів
	methodRelease             = 2
	methodGetUINT32           = 7
	methodSetUINT32           = 21
	methodSetGUID             = 24
	methodGetCurrentMediaType = 6
	methodSetCurrentMediaType = 7
	methodReadSample          = 9
	methodContiguousBuffer    = 41
	methodLock                = 3
	methodUnlock              = 4
)

type comObject struct{ vtbl *[64]uintptr }

func (o *comObject) call(method int, args ...uintptr) error {
	all := append([]uintptr{uintptr(unsafe.Pointer(o))}, args...)
	hr, _, _ := syscall.SyscallN(o.vtbl[method], all...)
	return check(hr)
}

func (o *comObject) release() { o.call(methodRelease) }

func check(hr uintptr) error {
	if int32(hr) < 0 {
		return fmt.Errorf("Media Foundation: 0x%08X", uint32(hr))
	}
	return nil
}

func guid(s string) *windows.GUID {
	g, err := windows.GUIDFromString(s)
	if err != nil {
		panic(err)
	}
	return &g
}

func ptr[T any](p *T) uintptr { return uintptr(unsafe.Pointer(p)) }

func decodeSystem(filePath string) (beep.StreamSeekCloser, beep.Format, error) {
	type result struct {
		data   *pcm
		format beep.Format
		err    error
	}
	done := make(chan result)

	// Окремий потік ОС, щоб не заважати COM у потоці інтерфейсу.
	// Потік не розблоковуємо — Go знищить його після виходу з горутини.
	go func() {
		runtime.LockOSThread()
		data, format, err := readPCM(filePath)
		done <- result{data, format, err}
	}()

	r := <-done
	if r.err != nil {
		return nil, beep.Format{}, r.err
	}
	return r.data, r.format, nil
}

func readPCM(filePath string) (*pcm, beep.Format, error) {
	var none beep.Format

	if err := windows.CoInitializeEx(0, windows.COINIT_MULTITHREADED); err == nil {
		defer windows.CoUninitialize()
	}
	if err := procStartup.Find(); err != nil {
		return nil, none, err
	}
	if hr, _, _ := procStartup.Call(mfVersion, 0); check(hr) != nil {
		return nil, none, check(hr)
	}
	defer procShutdown.Call()

	url, err := windows.UTF16PtrFromString(filePath)
	if err != nil {
		return nil, none, err
	}
	var reader *comObject
	if hr, _, _ := procCreateReader.Call(ptr(url), 0, ptr(&reader)); check(hr) != nil {
		return nil, none, check(hr)
	}
	defer reader.release()

	// Просимо віддавати 16-бітний PCM
	var wanted *comObject
	if hr, _, _ := procCreateMediaType.Call(ptr(&wanted)); check(hr) != nil {
		return nil, none, check(hr)
	}
	defer wanted.release()
	if err := errors.Join(
		wanted.call(methodSetGUID, ptr(keyMajorType), ptr(typeAudio)),
		wanted.call(methodSetGUID, ptr(keySubtype), ptr(formatPCM)),
		wanted.call(methodSetUINT32, ptr(keyBits), 16),
		reader.call(methodSetCurrentMediaType, firstAudioStream, 0, ptr(wanted)),
	); err != nil {
		return nil, none, err
	}

	var actual *comObject
	if err := reader.call(methodGetCurrentMediaType, firstAudioStream, ptr(&actual)); err != nil {
		return nil, none, err
	}
	defer actual.release()
	var channels, rate uint32
	if err := errors.Join(
		actual.call(methodGetUINT32, ptr(keyChannels), ptr(&channels)),
		actual.call(methodGetUINT32, ptr(keySampleRate), ptr(&rate)),
	); err != nil {
		return nil, none, err
	}
	if channels == 0 || rate == 0 {
		return nil, none, errors.New("Media Foundation: невідомий формат звуку")
	}

	data := &pcm{channels: int(channels)}
	for {
		var streamIndex, flags uint32
		var timestamp int64
		var sample *comObject
		if err := reader.call(methodReadSample, firstAudioStream, 0,
			ptr(&streamIndex), ptr(&flags), ptr(&timestamp), ptr(&sample)); err != nil {
			return nil, none, err
		}
		if sample != nil {
			err := appendSample(data, sample)
			sample.release()
			if err != nil {
				return nil, none, err
			}
		}
		if flags&flagEndOfStream != 0 {
			break
		}
	}
	if data.Len() == 0 {
		return nil, none, errors.New("Media Foundation: файл не містить звуку")
	}

	format := beep.Format{SampleRate: beep.SampleRate(rate), NumChannels: min(int(channels), 2), Precision: 2}
	return data, format, nil
}

func appendSample(data *pcm, sample *comObject) error {
	var buffer *comObject
	if err := sample.call(methodContiguousBuffer, ptr(&buffer)); err != nil {
		return err
	}
	defer buffer.release()

	var start *int16
	var length uint32
	if err := buffer.call(methodLock, ptr(&start), 0, ptr(&length)); err != nil {
		return err
	}
	defer buffer.call(methodUnlock)

	data.samples = append(data.samples, unsafe.Slice(start, length/2)...)
	return nil
}
