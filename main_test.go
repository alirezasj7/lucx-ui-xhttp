package main

import (
	"encoding/json"
	"net/http/httptest"
	"net/url"
	"os"
	"os/exec"
	"strings"
	"testing"
)

func TestProfile(t *testing.T) {
	s := State{Host: "example.org", Public: 9443, Port: 6374, Enc: "public", Dec: "never-export", Path: "/example", Users: []User{{"A", id(), true}, {"B", id(), false}}}
	a := s.server().InboundConfigs[0]
	if a.Port != 6374 || len(a.Settings["clients"].([]M)) != 1 {
		t.Fatal("users")
	}
	p := s.export(s.Users[0])
	l, e := url.Parse(p["link"].(string))
	if e != nil || l.Port() != "9443" || l.Query().Get("mode") != "packet-up" || !strings.Contains(l.Query().Get("extra"), "24576") || strings.Contains(string(pack(p)), s.Dec) {
		t.Fatal("profile")
	}
}
func TestAuth(t *testing.T) {
	state.Token = id()
	w := httptest.NewRecorder()
	api(w, httptest.NewRequest("POST", "/api", nil))
	if w.Code != 401 {
		t.Fatal(w.Code)
	}
}
func TestRealCore(t *testing.T) {
	if os.Getenv("XRAY_BIN") == "" {
		t.Skip("set XRAY_BIN")
	}
	core = os.Getenv("XRAY_BIN")
	t.Chdir(t.TempDir())
	s := State{Host: "127.0.0.1", Port: 34567, Public: 34567}
	generate(&s)
	if e := save(s); e != nil {
		t.Fatal(e)
	}
	data, _ := os.ReadFile(file)
	var restored State
	if json.Unmarshal(data, &restored) != nil || string(pack(restored)) != string(pack(s)) {
		t.Fatal("reload")
	}
	for _, cfg := range []any{s.server(), s.export(s.Users[0])["profile"]} {
		os.WriteFile("check.json", pack(cfg), 0600)
		if b, e := exec.Command(core, "run", "-test", "-c", "check.json").CombinedOutput(); e != nil {
			t.Fatalf("%v %s", e, b)
		}
	}
	if err := launch(s); err != nil {
		t.Fatal(err)
	}
	defer stop()
	state = s
	for _, req := range []string{`{"action":"add","name":"B"}`, `{"action":"toggle","id":"` + s.Users[0].ID + `"}`, `{"action":"delete","id":"` + s.Users[0].ID + `"}`} {
		w := httptest.NewRecorder()
		r := httptest.NewRequest("POST", "/api", strings.NewReader(req))
		r.Header.Set("Authorization", "Bearer "+s.Token)
		api(w, r)
		if w.Code != 200 {
			t.Fatal(w.Code)
		}
	}
	if len(state.Users) != 1 || state.Users[0].Name != "B" {
		t.Fatal("CRUD")
	}
}
