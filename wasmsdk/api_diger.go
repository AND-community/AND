//go:build !wasip1

package wasmsdk

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"
)

var yerelHTTP = &http.Client{Timeout: 35 * time.Second}

func cagirHost(method, path string, body []byte) (int, []byte, error) {
	addr := strings.TrimSpace(os.Getenv("AND_API_ADDR"))
	token := strings.TrimSpace(os.Getenv("AND_API_TOKEN"))
	if addr == "" || token == "" {
		return 0, nil, fmt.Errorf("AND_API_ADDR veya AND_API_TOKEN tanımlı değil")
	}
	var bodyReader io.Reader
	if len(body) > 0 {
		bodyReader = bytes.NewReader(body)
	}
	req, err := http.NewRequest(method, "http://"+addr+path, bodyReader)
	if err != nil {
		return 0, nil, err
	}
	req.Header.Set("X-And-Token", token)
	if len(body) > 0 {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := yerelHTTP.Do(req)
	if err != nil {
		return 0, nil, err
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return resp.StatusCode, nil, err
	}
	return resp.StatusCode, data, nil
}
