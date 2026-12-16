package main

import (
	"crypto/rand"
	"crypto/subtle"
	_ "embed"
	"encoding/json"
	"fmt"
	"github.com/alirezasj7/lucx-ui-xhttp/internal/xray"
	"log"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"regexp"
	"strings"
	"sync"
	"time"
)

//go:embed index.html
var page []byte

type M = map[string]any
type User struct {
	Name, ID string
	Enabled  bool
}
type State struct {
	Host                  string
	Port, Public          int
	Path, Enc, Dec, Token string
	Users                 []User
}

const flow = "xtls-rprx-vision"
const file = "state.json"

var core = "/opt/lucx-xhttp/xray"

func id() string {
	var v [16]byte
	rand.Read(v[:])
	v[6] = v[6]&15 | 64
	v[8] = v[8]&63 | 128
	return fmt.Sprintf("%x-%x-%x-%x-%x", v[:4], v[4:6], v[6:8], v[8:10], v[10:])
}
func must(e error) {
	if e != nil {
		log.Fatal(e)
	}
}
func pack(v any) []byte { b, e := json.Marshal(v); must(e); return b }
func valid(s State) bool {
	return (net.ParseIP(s.Host) != nil || regexp.MustCompile("^[a-zA-Z0-9][a-zA-Z0-9.-]{0,252}$").MatchString(s.Host)) && s.Port >= 1024 && s.Port <= 65535 && s.Public > 0 && s.Public <= 65535
}
func (s State) server() xray.Config {
	users := []M{}
	for _, u := range s.Users {
		if u.Enabled {
			users = append(users, M{"id": u.ID, "flow": flow})
		}
	}
	return xray.Config{InboundConfigs: []xray.InboundConfig{{Listen: "0.0.0.0", Port: s.Port, Protocol: "vless", Tag: "xhttp", Settings: M{"clients": users, "decryption": s.Dec}, StreamSettings: M{"network": "xhttp", "xhttpSettings": M{"path": s.Path, "mode": "auto"}}}}, OutboundConfigs: []map[string]string{{"protocol": "freedom"}}}
}
func (s State) export(u User) M {
	extra := M{"scMaxEachPostBytes": 24576, "scMinPostsIntervalMs": 10, "xmux": M{"cMaxReuseTimes": 1, "hMaxRequestTimes": 1, "maxConcurrency": 1}}
	q := url.Values{"type": {"xhttp"}, "mode": {"packet-up"}, "path": {s.Path}, "security": {"none"}, "flow": {flow}, "encryption": {s.Enc}, "extra": {string(pack(extra))}}
	link := "vless://" + u.ID + "@" + net.JoinHostPort(s.Host, fmt.Sprint(s.Public)) + "?" + q.Encode() + "#" + url.PathEscape(u.Name)
	stream := M{"network": "xhttp", "xhttpSettings": M{"mode": "packet-up", "path": s.Path, "extra": extra}}
	peer := M{"address": s.Host, "port": s.Public, "users": []M{{"id": u.ID, "flow": flow, "encryption": s.Enc}}}
	profile := M{"inbounds": []M{{"listen": "127.0.0.1", "port": 29857, "protocol": "socks", "settings": M{"auth": "noauth"}}, {"listen": "127.0.0.1", "port": 29859, "protocol": "http"}}, "outbounds": []M{{"protocol": "vless", "settings": M{"vnext": []M{peer}}, "streamSettings": stream}}}
	return M{"name": u.Name, "id": u.ID, "enabled": u.Enabled, "link": link, "profile": profile}
}
func save(s State) error {
	if err := os.WriteFile(file+".new", pack(s), 0600); err != nil {
		return err
	}
	return os.Rename(file+".new", file)
}
func generate(s *State) {
	data, err := exec.Command(core, "vlessenc").Output()
	must(err)
	keys := regexp.MustCompile(`"(decryption|encryption)"\s*:\s*"([^"]+)"`).FindAllSubmatch(data, -1)
	if len(keys) != 4 || !strings.HasPrefix(string(keys[2][2]), "mlkem768x25519plus.native.600s.") || !strings.HasPrefix(string(keys[3][2]), "mlkem768x25519plus.native.0rtt.") {
		log.Fatal("unexpected Xray key format")
	}
	s.Dec = string(keys[2][2])
	s.Enc = string(keys[3][2])
	s.Path = "/" + id()
	s.Token = id() + id()
	s.Users = []User{{"User-1", id(), true}}
}

var child *exec.Cmd
var done chan struct{}

func launch(s State) error {
	if e := os.WriteFile("core.json", pack(s.server()), 0600); e != nil {
		return e
	}
	cmd := exec.Command(core, "run", "-c", "core.json")
	cmd.Stderr = os.Stderr
	if e := cmd.Start(); e != nil {
		return e
	}
	child = cmd
	done = make(chan struct{})
	go func(d chan struct{}) { cmd.Wait(); close(d) }(done)
	for i := 0; i < 60; i++ {
		time.Sleep(50 * time.Millisecond)
		select {
		case <-done:
			return fmt.Errorf("core exited")
		default:
		}
		c, e := net.DialTimeout("tcp", fmt.Sprintf("127.0.0.1:%d", s.Port), 100*time.Millisecond)
		if e == nil {
			c.Close()
			time.Sleep(150 * time.Millisecond)
			select {
			case <-done:
				return fmt.Errorf("busy port")
			default:
				return nil
			}
		}
	}
	stop()
	return fmt.Errorf("startup timeout")
}
func stop() {
	if child != nil {
		child.Process.Kill()
		<-done
		child = nil
	}
}

var mu sync.Mutex
var state State

func api(w http.ResponseWriter, r *http.Request) {
	mu.Lock()
	defer mu.Unlock()
	if subtle.ConstantTimeCompare([]byte(r.Header.Get("Authorization")), []byte("Bearer "+state.Token)) != 1 {
		http.Error(w, "Unauthorized", 401)
		return
	}
	var p struct{ Action, Name, ID string }
	if r.Method != "POST" || json.NewDecoder(http.MaxBytesReader(w, r.Body, 2048)).Decode(&p) != nil {
		http.Error(w, "Invalid request", 400)
		return
	}
	if p.Action != "list" {
		next := state
		next.Users = append([]User{}, state.Users...)
		idx := -1
		p.Name = strings.TrimSpace(p.Name)
		for i, u := range next.Users {
			if u.ID == p.ID {
				idx = i
			}
			if p.Action == "add" && strings.EqualFold(u.Name, p.Name) {
				http.Error(w, "Duplicate name", 409)
				return
			}
		}
		switch {
		case p.Action == "add" && len(next.Users) < 500 && len(p.Name) > 0 && len(p.Name) <= 80:
			next.Users = append(next.Users, User{p.Name, id(), true})
		case p.Action == "toggle" && idx >= 0:
			next.Users[idx].Enabled = !next.Users[idx].Enabled
		case p.Action == "delete" && idx >= 0:
			next.Users = append(next.Users[:idx], next.Users[idx+1:]...)
		default:
			http.Error(w, "Invalid change", 400)
			return
		}
		stop()
		if launch(next) != nil || save(next) != nil {
			stop()
			must(launch(state))
			http.Error(w, "Change rolled back", 500)
			return
		}
		state = next
	}
	users := []M{}
	for _, u := range state.Users {
		users = append(users, state.export(u))
	}
	w.Header().Set("Content-Type", "application/json")
	w.Write(pack(M{"host": state.Host, "port": state.Public, "users": users}))
}
func main() {
	if v := os.Getenv("XRAY_BIN"); v != "" {
		core = v
	}
	data, e := os.ReadFile(file)
	if os.IsNotExist(e) && len(os.Args) == 5 && os.Args[1] == "init" {
		state.Host = os.Args[2]
		fmt.Sscan(os.Args[3], &state.Port)
		fmt.Sscan(os.Args[4], &state.Public)
		if !valid(state) {
			log.Fatal("invalid address or port")
		}
		generate(&state)
		must(save(state))
		return
	}
	must(e)
	must(json.Unmarshal(data, &state))
	if !valid(state) || state.Token == "" || state.Dec == "" {
		log.Fatal("invalid state")
	}
	if len(os.Args) > 1 {
		if os.Args[1] == "token" {
			fmt.Println(state.Token)
		}
		return
	}
	l, e := net.Listen("tcp", "127.0.0.1:19857")
	must(e)
	must(launch(state))
	go func() {
		for range time.Tick(time.Second) {
			mu.Lock()
			select {
			case <-done:
				log.Fatal("Xray stopped")
			default:
			}
			mu.Unlock()
		}
	}()
	srv := http.Server{ReadTimeout: 8 * time.Second, WriteTimeout: 15 * time.Second, IdleTimeout: 30 * time.Second, MaxHeaderBytes: 8192, Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Referrer-Policy", "no-referrer")
		switch r.URL.Path {
		case "/api":
			api(w, r)
		case "/":
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.Write(page)
		default:
			http.NotFound(w, r)
		}
	})}
	must(srv.Serve(l))
}
