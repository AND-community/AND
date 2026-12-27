//go:build olcum

package network

// olcum_linux_test.go — olcum_test.go'nun süreç ölçümleri; Rust'la aynı
// kaynaklar (getrusage, /proc/self/status).

import (
	"os"
	"strconv"
	"strings"
	"syscall"
	"time"
)

func islemciSn() float64 {
	var k syscall.Rusage
	if syscall.Getrusage(syscall.RUSAGE_SELF, &k) != nil {
		return 0
	}
	return float64(k.Utime.Nano()+k.Stime.Nano()) / 1e9
}

// tepeBellekMB, VmHWM'yi okur. getrusage'ın ru_maxrss'i kullanılmaz: exec'ten
// önceki sürecin (ör. testi başlatan go komutunun) tepesini de taşıyabilir.
func tepeBellekMB() float64 {
	b, err := os.ReadFile("/proc/self/status")
	if err != nil {
		return 0
	}
	for satir := range strings.Lines(string(b)) {
		if deger, ok := strings.CutPrefix(satir, "VmHWM:"); ok {
			kb, err := strconv.ParseFloat(strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(deger), "kB")), 64)
			if err != nil {
				return 0
			}
			return kb / 1024
		}
	}
	return 0
}

var olcumBasi = time.Now()

// hassasAn, tekdüze saatin şimdiki değeridir (nanosaniye).
func hassasAn() int64 { return time.Since(olcumBasi).Nanoseconds() }
