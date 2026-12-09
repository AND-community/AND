//go:build wasip1

package wasmsdk

import (
	"encoding/json"
	"errors"
	"fmt"
	"runtime"
	"unsafe"
)

//go:wasmimport and api_cagir
func hostAPICagir(reqPtr, reqLen uint32) int32

//go:wasmimport and api_oku
func hostAPIOku(bufPtr, bufLen uint32) int32

type hostIstek struct {
	Method string `json:"method"`
	Path   string `json:"path"`
	Body   string `json:"body,omitempty"`
}

type hostYanit struct {
	Status int    `json:"status"`
	Body   string `json:"body"`
	Error  string `json:"error,omitempty"`
}

func cagirHost(method, path string, body []byte) (int, []byte, error) {
	reqBytes, err := json.Marshal(hostIstek{
		Method: method,
		Path:   path,
		Body:   string(body),
	})
	if err != nil {
		return 0, nil, err
	}
	if len(reqBytes) == 0 {
		return 0, nil, errors.New("wasmsdk: boş istek")
	}
	reqPtr := uint32(uintptr(unsafe.Pointer(unsafe.SliceData(reqBytes))))
	n := hostAPICagir(reqPtr, uint32(len(reqBytes)))
	runtime.KeepAlive(reqBytes)
	if n < 0 {
		return 0, nil, fmt.Errorf("wasmsdk: host API çağrısı başarısız (kod %d)", n)
	}
	if n == 0 {
		return 0, nil, errors.New("wasmsdk: host boş yanıt döndü")
	}
	buf := make([]byte, int(n))
	bufPtr := uint32(uintptr(unsafe.Pointer(unsafe.SliceData(buf))))
	ok := hostAPIOku(bufPtr, uint32(len(buf)))
	runtime.KeepAlive(buf)
	if ok < 0 {
		return 0, nil, fmt.Errorf("wasmsdk: host yanıtı okunamadı (kod %d)", ok)
	}
	var resp hostYanit
	if err := json.Unmarshal(buf[:ok], &resp); err != nil {
		return 0, nil, fmt.Errorf("wasmsdk: host yanıtı çözülemedi: %w", err)
	}
	if resp.Error != "" && resp.Status == 0 {
		return 0, nil, errors.New(resp.Error)
	}
	return resp.Status, []byte(resp.Body), nil
}
