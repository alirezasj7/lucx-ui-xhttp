// Adapted from LucX-UI / 3x-ui (GPL-3.0).
package xray

type Config struct {
	InboundConfigs  []InboundConfig     `json:"inbounds"`
	OutboundConfigs []map[string]string `json:"outbounds"`
}
