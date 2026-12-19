package main

import (
	"errors"
	"fmt"
	"runtime"
	"strconv"
	"syscall"
	"time"
	"unsafe"
)

var mm = syscall.NewLazyDLL("winmm.dll")
var waveAdd = mm.NewProc("waveInAddBuffer")
var waveReset = mm.NewProc("waveInReset")

type waveFormat struct {
	Tag, Channels      uint16
	Rate, Bps          uint32
	Align, Bits, Extra uint16
}
type waveHdr struct {
	Data           *byte
	Size, Bytes    uint32
	User           uintptr
	Flags, Loops   uint32
	Next, Reserved uintptr
}

func devices() []Device {
	out := []Device{{"default", "Systemets standard"}}
	count, _, _ := mm.NewProc("waveInGetNumDevs").Call()
	for i := uintptr(0); i < count; i++ {
		var caps struct {
			Vendor, Product    uint16
			Version            uint32
			Name               [32]uint16
			Formats            uint32
			Channels, Reserved uint16
		}
		if r, _, _ := mm.NewProc("waveInGetDevCapsW").Call(i, uintptr(unsafe.Pointer(&caps)), unsafe.Sizeof(caps)); r == 0 {
			out = append(out, Device{fmt.Sprint(i), syscall.UTF16ToString(caps.Name[:])})
		}
	}
	return out
}
func record(mic string, stop <-chan struct{}, feed func([]byte)) error {
	var dev uintptr = 0xffffffff
	if mic != "default" {
		i, e := strconv.ParseUint(mic, 10, 32)
		if e != nil {
			return errors.New("Vælg en mikrofon.")
		}
		dev = uintptr(i)
	}
	var h uintptr
	format := waveFormat{1, 1, 16000, 32000, 2, 16, 0}
	if n, _, _ := mm.NewProc("waveInOpen").Call(uintptr(unsafe.Pointer(&h)), dev, uintptr(unsafe.Pointer(&format)), 0, 0, 0); n != 0 {
		return fmt.Errorf("Kan ikke åbne mikrofonen (kode %d). Tjek mikrofonvalg og Windows' adgang til mikrofonen.", n)
	}
	var pin runtime.Pinner
	defer pin.Unpin()
	defer mm.NewProc("waveInClose").Call(h)
	var data [12][1600]byte
	var headers [12]waveHdr
	pin.Pin(&headers)
	pin.Pin(&data)
	size := unsafe.Sizeof(headers[0])
	prepared := 0
	defer func() {
		waveReset.Call(h)
		for i := 0; i < prepared; i++ {
			mm.NewProc("waveInUnprepareHeader").Call(h, uintptr(unsafe.Pointer(&headers[i])), size)
		}
	}()
	for i := range headers {
		b := &headers[i]
		b.Data = &data[i][0]
		b.Size = uint32(len(data[i]))
		if n, _, _ := mm.NewProc("waveInPrepareHeader").Call(h, uintptr(unsafe.Pointer(b)), size); n != 0 {
			return errors.New("Kunne ikke klargøre mikrofonen.")
		}
		prepared++
		if n, _, _ := waveAdd.Call(h, uintptr(unsafe.Pointer(b)), size); n != 0 {
			return errors.New("Mikrofonen modtager ikke lyd.")
		}
	}
	if n, _, _ := mm.NewProc("waveInStart").Call(h); n != 0 {
		return errors.New("Mikrofonen kunne ikke startes.")
	}
	tick := time.NewTicker(20 * time.Millisecond)
	defer tick.Stop()
	i := 0
	last := time.Now()
	for {
		end := false
		select {
		case <-stop:
			end = true
			waveReset.Call(h)
		case <-tick.C:
		}
		for j := 0; j < len(headers); j++ {
			b := &headers[i]
			if b.Flags&1 == 0 {
				break
			}
			if b.Bytes > 0 {
				feed(data[i][:min(int(b.Bytes), len(data[i]))])
				last = time.Now()
			}
			if !end {
				b.Bytes = 0
				if n, _, _ := waveAdd.Call(h, uintptr(unsafe.Pointer(b)), size); n != 0 {
					return errors.New("Forbindelsen til mikrofonen blev afbrudt.")
				}
			}
			i = (i + 1) % len(headers)
		}
		if end {
			return nil
		}
		if time.Since(last) > 4*time.Second {
			return errors.New("Mikrofonen svarer ikke. Prøv en anden enhed.")
		}
	}
}
