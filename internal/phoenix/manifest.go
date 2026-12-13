package phoenix

import (
	"encoding/json"
	"fmt"
	"os"
)

type PluginSpec struct {
	Name    string `json:"name"`
	Runtime string `json:"runtime"`
	Enabled bool   `json:"enabled"`
}

type ClientManifest struct {
	ClientFamily    string       `json:"client_family"`
	Renderer        string       `json:"renderer"`
	Channel         string       `json:"channel"`
	ExperimentsFlag bool         `json:"experiments_flag"`
	Plugins         []PluginSpec `json:"plugins"`
}

func LoadAndCheck(path string) (*ClientManifest, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var m ClientManifest
	if err := json.Unmarshal(raw, &m); err != nil {
		return nil, err
	}
	if m.Renderer != "gpui" {
		return nil, fmt.Errorf("expected native renderer 'gpui', got %q", m.Renderer)
	}
	for _, p := range m.Plugins {
		if p.Enabled && p.Runtime != "sandbox-ts" {
			return nil, fmt.Errorf("plugin %s uses unsupported runtime %q", p.Name, p.Runtime)
		}
	}
	return &m, nil
}
