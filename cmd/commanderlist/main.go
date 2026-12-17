// Command commanderlist refreshes format membership, independent of the
// playable registry. Run explicitly after a set or legality update.
package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"

	"github.com/natefinch/council4/internal/carddata"
)

func main() {
	if err := refresh("testdata/commander.json"); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func refresh(destination string) error {
	path, err := pinnedOracleCards()
	if err != nil {
		return err
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	var corpus []carddata.ScryfallCard
	if err := json.Unmarshal(data, &corpus); err != nil {
		return err
	}
	roster, err := carddata.BuildCommander(corpus)
	if err != nil {
		return err
	}
	if len(roster.Cards) == 0 || len(roster.Pieces) == 0 {
		return fmt.Errorf("refusing an empty Commander card or game-piece list")
	}
	// Keep one identity per line so a new release produces a small diff.
	var out bytes.Buffer
	out.WriteString("{\n \"cards\": [\n")
	write := func(entries []carddata.Identity) error {
		for i, entry := range entries {
			row, err := json.Marshal(entry)
			if err != nil {
				return err
			}
			if i != 0 {
				out.WriteString(",\n")
			}
			out.WriteString("  ")
			out.Write(row)
		}
		return nil
	}
	if err := write(roster.Cards); err != nil {
		return err
	}
	out.WriteString("\n ],\n \"pieces\": [\n")
	if err := write(roster.Pieces); err != nil {
		return err
	}
	out.WriteString("\n ]\n}\n")
	return os.WriteFile(destination, out.Bytes(), 0o644)
}
