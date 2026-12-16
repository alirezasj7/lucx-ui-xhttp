package service

import (
	"encoding/json"
	"errors"
	"github.com/mhsanaei/3x-ui/v3/internal/database/model"
	"strings"
)

func prepareFrankfurt(i *model.Inbound, create bool) error {
	var st, cfg map[string]any
	if i.Protocol != model.VLESS || json.Unmarshal([]byte(i.StreamSettings), &st) != nil || st["network"] != "xhttp" || (st["security"] != nil && st["security"] != "" && st["security"] != "none") {
		return errors.New("only VLESS XHTTP with native ML-KEM is supported")
	}
	x, ok := st["xhttpSettings"].(map[string]any)
	if !ok || x == nil {
		return errors.New("missing XHTTP settings")
	}
	if path, _ := x["path"].(string); !strings.HasPrefix(path, "/") {
		return errors.New("XHTTP path must start with /")
	}
	x["mode"] = "packet-up"
	if json.Unmarshal([]byte(i.Settings), &cfg) != nil || cfg == nil {
		return errors.New("invalid VLESS settings")
	}
	dec, _ := cfg["decryption"].(string)
	if create && (dec == "" || dec == "none") {
		a, err := new(ServerService).GetNewVlessEnc()
		if err != nil {
			return err
		}
		for _, pair := range a.(map[string]any)["auths"].([]map[string]string) {
			if strings.HasPrefix(pair["decryption"], "mlkem768x25519plus.native.600s.") {
				cfg["decryption"] = pair["decryption"]
				cfg["encryption"] = pair["encryption"]
				break
			}
		}
	}
	dec, _ = cfg["decryption"].(string)
	enc, _ := cfg["encryption"].(string)
	if !strings.HasPrefix(dec, "mlkem768x25519plus.native.600s.") || !strings.HasPrefix(enc, "mlkem768x25519plus.native.0rtt.") {
		return errors.New("missing Frankfurt ML-KEM key pair")
	}
	clients, _ := cfg["clients"].([]any)
	for _, v := range clients {
		if c, ok := v.(map[string]any); ok && c != nil {
			c["flow"] = "xtls-rprx-vision"
		}
	}
	i.DisableFlow = false
	b, _ := json.Marshal(st)
	i.StreamSettings = string(b)
	b, _ = json.Marshal(cfg)
	i.Settings = string(b)
	return nil
}
