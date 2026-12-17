package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/natefinch/council4/internal/carddata"
	"github.com/natefinch/council4/internal/preservation"
	"github.com/natefinch/council4/mtg/cards"
)

// A legacy name is a playable registration, not an exact Oracle binding.
// Compare all printed faces so a standalone spell cannot cover a split card.
type registrations struct {
	exact  map[string]cards.Support
	legacy map[string]bool
}

func indexRegistry(entries []cards.Support) (registrations, error) {
	index := registrations{exact: make(map[string]cards.Support), legacy: make(map[string]bool)}
	for _, entry := range entries {
		if !entry.Loadable {
			return index, fmt.Errorf("cannot load registered card %q: %s", entry.Name, entry.Failure)
		}
		if entry.OracleID != "" {
			if _, exists := index.exact[entry.OracleID]; exists || !entry.BehaviorVerified || entry.Verification == "" {
				return index, fmt.Errorf("duplicate or unverified registration %s", entry.OracleID)
			}
			index.exact[entry.OracleID] = entry
			continue
		}
		name := entry.Name
		if len(entry.Faces) > 1 && entry.Faces[0] == entry.Name && !strings.Contains(name, " // ") {
			name = strings.Join(entry.Faces, " // ")
		}
		index.legacy[name] = true
	}
	return index, nil
}

func (idx registrations) match(id, name string) (status, evidence string, err error) {
	if s, ok := idx.exact[id]; ok {
		if s.Name != name && !(len(s.Faces) > 1 && s.Faces[0] == s.Name && strings.Join(s.Faces, " // ") == name) {
			return "", "", fmt.Errorf("registry name %q disagrees with %s (%s)", s.Name, name, id)
		}
		return "implemented-verified", s.Verification, nil
	}
	if idx.legacy[name] {
		return "registered", "", nil
	}
	return "unclaimed", "", nil
}

// coverage needs no local Oracle download, saved queue or historical report.
func coverage(index registrations, list string) error {
	roster, err := preservation.Read[carddata.CommanderRoster]("testdata/commander.json")
	if err != nil {
		return err
	}
	if list != "" && list != "supported" && list != "outstanding" {
		return fmt.Errorf("unknown coverage list %q", list)
	}
	names := []carddata.Identity{}
	seen := make(map[string]bool)
	exact, legacy := 0, 0
	for _, c := range roster.Cards {
		if c.OracleID == "" || c.Name == "" || c.Kind != "" || seen[c.OracleID] {
			return fmt.Errorf("invalid Commander identity %q", c.Name)
		}
		seen[c.OracleID] = true
		status, _, err := index.match(c.OracleID, c.Name)
		if err != nil {
			return err
		}
		switch status {
		case "implemented-verified":
			exact++
		case "registered":
			legacy++
		}
		if list == "supported" && status != "unclaimed" || list == "outstanding" && status == "unclaimed" {
			names = append(names, c)
		}
	}
	if list != "" {
		return json.NewEncoder(os.Stdout).Encode(names)
	}
	return json.NewEncoder(os.Stdout).Encode(map[string]int{
		"commander": len(roster.Cards), "supported": exact + legacy, "authored": exact, "legacy_name_only": legacy,
		"outstanding": len(roster.Cards) - exact - legacy, "related_pieces": len(roster.Pieces),
	})
}
