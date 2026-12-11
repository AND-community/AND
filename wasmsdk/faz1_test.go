package wasmsdk

import (
	"encoding/json"
	"net/http"
	"testing"
)

func TestFaz1_KVP2PNetVeNotify(t *testing.T) {
	c := &Client{
		cagir: func(method, path string, body []byte) (int, []byte, error) {
			switch {
			case method == http.MethodPost && path == "/api/v1/kv/set":
				return http.StatusOK, []byte(`{"ok":true}`), nil
			case method == http.MethodGet && path == "/api/v1/kv/get?key=anahtar":
				return http.StatusOK, []byte(`{"key":"anahtar","value":"deger","found":true}`), nil
			case method == http.MethodGet && path == "/api/v1/kv/list?prefix=a":
				return http.StatusOK, []byte(`{"keys":[{"key":"anahtar","size":5}]}`), nil
			case method == http.MethodPost && path == "/api/v1/kv/delete":
				return http.StatusOK, []byte(`{"ok":true,"deleted":true}`), nil
			case method == http.MethodPost && path == "/api/v1/p2p/join":
				return http.StatusOK, []byte(`{"ok":true}`), nil
			case method == http.MethodPost && path == "/api/v1/p2p/publish":
				return http.StatusOK, []byte(`{"ok":true}`), nil
			case method == http.MethodPost && path == "/api/v1/p2p/send":
				return http.StatusOK, []byte(`{"ok":true}`), nil
			case method == http.MethodGet && path == "/api/v1/p2p/poll?since=2":
				return http.StatusOK, []byte(`{"messages":[{"seq":3,"id":"id1","channel":"oda","payload":"selam"}],"cursor":3}`), nil
			case method == http.MethodGet && path == "/api/v1/p2p/channels":
				return http.StatusOK, []byte(`{"channels":["oda"]}`), nil
			case method == http.MethodPost && path == "/api/v1/net/fetch":
				return http.StatusOK, []byte(`{"status":200,"body":"{\"ok\":1}"}`), nil
			case method == http.MethodPost && path == "/api/v1/notify":
				var r NotifyReq
				_ = json.Unmarshal(body, &r)
				return http.StatusOK, []byte(`{"id":"b1","shown":true}`), nil
			case method == http.MethodGet && path == "/api/v1/notifications":
				return http.StatusOK, []byte(`[{"id":"b1","title":"Baslik","kind":"info"}]`), nil
			default:
				return http.StatusNotFound, []byte(`{"error":"bulunamadi"}`), nil
			}
		},
	}

	if err := c.KVSet("anahtar", "deger"); err != nil {
		t.Fatalf("KVSet: %v", err)
	}
	if kv, err := c.KVGet("anahtar"); err != nil || !kv.Found || kv.Value != "deger" {
		t.Fatalf("KVGet = %+v err=%v", kv, err)
	}
	if liste, err := c.KVList("a"); err != nil || len(liste) != 1 || liste[0].Key != "anahtar" {
		t.Fatalf("KVList = %+v err=%v", liste, err)
	}
	if sil, err := c.KVDelete("anahtar"); err != nil || !sil {
		t.Fatalf("KVDelete = %v err=%v", sil, err)
	}

	if err := c.P2PJoin("oda"); err != nil {
		t.Fatalf("P2PJoin: %v", err)
	}
	if err := c.P2PPublish("oda", "selam"); err != nil {
		t.Fatalf("P2PPublish: %v", err)
	}
	if err := c.P2PSend("12D3", "oda", "ozel"); err != nil {
		t.Fatalf("P2PSend: %v", err)
	}
	msgs, cur, err := c.P2PPoll(2)
	if err != nil || cur != 3 || len(msgs) != 1 || msgs[0].Payload != "selam" {
		t.Fatalf("P2PPoll = %+v cur=%d err=%v", msgs, cur, err)
	}
	if chs, err := c.P2PChannels(); err != nil || len(chs) != 1 || chs[0] != "oda" {
		t.Fatalf("P2PChannels = %+v err=%v", chs, err)
	}

	if netResp, err := c.NetFetch(NetFetchReq{URL: "https://api.example.org/test"}); err != nil || netResp.Status != 200 {
		t.Fatalf("NetFetch = %+v err=%v", netResp, err)
	}
	if nResp, err := c.Notify(NotifyReq{Title: "Hazir"}); err != nil || !nResp.Shown {
		t.Fatalf("Notify = %+v err=%v", nResp, err)
	}
	if notifs, err := c.ListNotifications(); err != nil || len(notifs) != 1 || notifs[0].ID != "b1" {
		t.Fatalf("ListNotifications = %+v err=%v", notifs, err)
	}
}
