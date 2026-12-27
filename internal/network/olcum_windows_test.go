//go:build olcum

package network

// olcum_windows_test.go — olcum_test.go'nun süreç ölçümleri; Rust'la aynı
// Windows çağrıları (GetProcessTimes, GetProcessMemoryInfo).

import (
	"sync"
	"syscall"
	"unsafe"
)

func islemciSn() float64 {
	var olus, cikis, cekirdek, kullanici syscall.Filetime
	h, err := syscall.GetCurrentProcess()
	if err != nil || syscall.GetProcessTimes(h, &olus, &cikis, &cekirdek, &kullanici) != nil {
		return 0
	}
	sn := func(f syscall.Filetime) float64 {
		return float64(uint64(f.HighDateTime)<<32|uint64(f.LowDateTime)) / 1e7
	}
	return sn(cekirdek) + sn(kullanici)
}

type bellekSayaclari struct {
	cb                         uint32
	pageFaultCount             uint32
	peakWorkingSetSize         uintptr
	workingSetSize             uintptr
	quotaPeakPagedPoolUsage    uintptr
	quotaPagedPoolUsage        uintptr
	quotaPeakNonPagedPoolUsage uintptr
	quotaNonPagedPoolUsage     uintptr
	pagefileUsage              uintptr
	peakPagefileUsage          uintptr
}

var bellekBilgisi = syscall.NewLazyDLL("psapi.dll").NewProc("GetProcessMemoryInfo")

func tepeBellekMB() float64 {
	h, err := syscall.GetCurrentProcess()
	if err != nil {
		return 0
	}
	var s bellekSayaclari
	s.cb = uint32(unsafe.Sizeof(s))
	if r, _, _ := bellekBilgisi.Call(uintptr(h), uintptr(unsafe.Pointer(&s)), uintptr(s.cb)); r == 0 {
		return 0
	}
	return float64(s.peakWorkingSetSize) / (1024 * 1024)
}

// Go'nun time.Now()'u Windows'ta kaba çözünürlüklüdür (art arda iki çağrı
// çoğu zaman aynı değeri verir); Rust'ın Instant'ı gibi QueryPerformanceCounter
// kullanılır.
var (
	kernel32         = syscall.NewLazyDLL("kernel32.dll")
	qpcSayac         = kernel32.NewProc("QueryPerformanceCounter")
	qpcSiklik        = kernel32.NewProc("QueryPerformanceFrequency")
	qpcSiklikDegeri  int64
	qpcSiklikBirKere sync.Once
)

// hassasAn, yüksek çözünürlüklü sayacın şimdiki değeridir (nanosaniye).
func hassasAn() int64 {
	qpcSiklikBirKere.Do(func() { qpcSiklik.Call(uintptr(unsafe.Pointer(&qpcSiklikDegeri))) })
	var v int64
	qpcSayac.Call(uintptr(unsafe.Pointer(&v)))
	return int64(float64(v) * 1e9 / float64(qpcSiklikDegeri))
}
