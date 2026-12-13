package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/phoenix-tools/discord-phoenix/internal/phoenix"
)

func main() {
	cfgPath := flag.String("config", "configs/sunbird_plugins.json", "Path to Phoenix plugin manifest")
	flag.Parse()

	m, err := phoenix.LoadAndCheck(*cfgPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "phoenix-ctl ERROR: %v\n", err)
		os.Exit(1)
	}
	enabled := 0
	for _, p := range m.Plugins {
		if p.Enabled {
			enabled++
		}
	}
	fmt.Printf("discord-phoenix OK | client=%s | renderer=%s | channel=%s | plugins=%d/%d\n",
		m.ClientFamily, m.Renderer, m.Channel, enabled, len(m.Plugins))
}
