// Adapted from LucX-UI / 3x-ui (GPL-3.0).
package xray

type InboundConfig struct {
	Listen         string         `json:"listen"`
	Port           int            `json:"port"`
	Protocol       string         `json:"protocol"`
	Settings       map[string]any `json:"settings"`
	StreamSettings map[string]any `json:"streamSettings"`
	Tag            string         `json:"tag"`
}
