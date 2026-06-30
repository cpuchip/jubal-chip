// Command jubal is the jubal-chip CLI. M0: prove the engine can reach REAPER.
package main

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/cpuchip/jubal-chip/internal/bridge"
)

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}
	switch os.Args[1] {
	case "ping":
		c := bridge.New()
		fmt.Fprintf(os.Stderr, "jubal: bridge dir %s\n", c.Dir())
		out, err := c.Ping()
		if err != nil {
			fmt.Fprintf(os.Stderr, "jubal: %v\n", err)
			os.Exit(1)
		}
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		_ = enc.Encode(out)
		fmt.Fprintln(os.Stderr, "jubal: M0 round-trip OK — here can reach REAPER.")
	case "-h", "--help", "help":
		usage()
	default:
		fmt.Fprintf(os.Stderr, "jubal: unknown command %q\n", os.Args[1])
		usage()
		os.Exit(2)
	}
}

func usage() {
	fmt.Fprintln(os.Stderr, `jubal — music intelligence engine (M0)

usage:
  jubal ping     round-trip get_connection_status through the REAPER bridge

Setup: in REAPER, Actions → Show action list → Load ReaScript →
reaper_scripts/jubal_bridge.lua → Run. Then: jubal ping`)
}
