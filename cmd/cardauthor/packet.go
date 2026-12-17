package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// An evidence packet gives a card author the exact inputs to start from
// locally: faces, printing, where the rulings are, and the nearest existing
// authored declarations sharing a rules paragraph. It records no source as
// read; the author still reads the actual Oracle text, rulings and
// Comprehensive Rules before design. Examples are search hints, not behavior.

type packetFace struct {
	Name       string `json:"name"`
	ManaCost   string `json:"mana_cost,omitempty"`
	TypeLine   string `json:"type_line"`
	OracleText string `json:"oracle_text"`
	Power      string `json:"power,omitempty"`
	Toughness  string `json:"toughness,omitempty"`
}

type packetExample struct {
	File  string   `json:"file"`
	Tests []string `json:"tests,omitempty"`
}

type packetParagraph struct {
	Text     string          `json:"text"`
	Examples []packetExample `json:"examples,omitempty"`
}

type packet struct {
	OracleID     string            `json:"oracle_id"`
	Printing     string            `json:"printing"`
	Name         string            `json:"name"`
	Layout       string            `json:"layout"`
	Commander    bool              `json:"commander_legal"`
	RulingsURI   string            `json:"rulings_uri,omitempty"`
	Faces        []packetFace      `json:"faces"`
	Differences  []string          `json:"face_differences,omitempty"`
	Paragraphs   []packetParagraph `json:"paragraphs"`
	NotPerformed string            `json:"not_performed"`
}

type packetCard struct {
	ID         string            `json:"id"`
	OracleID   string            `json:"oracle_id"`
	Name       string            `json:"name"`
	Layout     string            `json:"layout"`
	ManaCost   string            `json:"mana_cost"`
	TypeLine   string            `json:"type_line"`
	OracleText string            `json:"oracle_text"`
	Power      string            `json:"power"`
	Toughness  string            `json:"toughness"`
	RulingsURI string            `json:"rulings_uri"`
	Legalities map[string]string `json:"legalities"`
	CardFaces  []packetFace      `json:"card_faces"`
}

const maxParagraphExamples = 3

var (
	packetReminder = regexp.MustCompile(`\([^)]*\)`)
	packetMana     = regexp.MustCompile(`(?:\{[^}]+\})+`)
	packetNumber   = regexp.MustCompile(`[+-]?\d+(?:/[+-]?\d+)?`)
	oracleLiteral  = regexp.MustCompile(`OracleText:\s*("(?:[^"\\]|\\.)*")`)
	nameLiteral    = regexp.MustCompile(`\bName:\s*("(?:[^"\\]|\\.)*")`)
	testReference  = regexp.MustCompile(`(mtg/[a-z0-9_/]+_test\.go)`)
)

func packetParagraphKey(name, text string) string {
	text = packetReminder.ReplaceAllString(text, "")
	short, _, _ := strings.Cut(name, ",")
	for _, n := range []string{name, short} {
		if n != "" {
			text = strings.ReplaceAll(text, n, "~")
		}
	}
	text = packetMana.ReplaceAllString(text, "{M}")
	text = packetNumber.ReplaceAllString(text, "N")
	return strings.ToLower(strings.Join(strings.Fields(text), " "))
}

// authoredExamples indexes authored Go declarations by normalized paragraph.
func authoredExamples(dir string) (map[string][]packetExample, error) {
	files, err := filepath.Glob(filepath.Join(dir, "*.go"))
	if err != nil {
		return nil, err
	}
	slices.Sort(files)
	index := make(map[string][]packetExample)
	for _, file := range files {
		if strings.HasSuffix(file, "_test.go") {
			continue
		}
		data, err := os.ReadFile(file)
		if err != nil {
			return nil, err
		}
		source := string(data)
		tests := testReference.FindAllString(source, -1)
		slices.Sort(tests)
		example := packetExample{File: filepath.ToSlash(file), Tests: slices.Compact(tests)}
		var names []string
		for _, match := range nameLiteral.FindAllStringSubmatch(source, -1) {
			if name, err := strconv.Unquote(match[1]); err == nil && name != "" {
				names = append(names, name)
			}
		}
		// Longest names first so a full name wins over a shorter one it contains.
		slices.SortFunc(names, func(a, b string) int { return len(b) - len(a) })
		seen := make(map[string]bool)
		for _, match := range oracleLiteral.FindAllStringSubmatch(source, -1) {
			text, err := strconv.Unquote(match[1])
			if err != nil {
				continue
			}
			for line := range strings.SplitSeq(text, "\n") {
				for _, name := range names {
					line = strings.ReplaceAll(line, name, "~")
				}
				key := packetParagraphKey("", line)
				if key == "" || seen[key] || len(index[key]) == maxParagraphExamples {
					continue
				}
				seen[key] = true
				index[key] = append(index[key], example)
			}
		}
	}
	return index, nil
}

func buildPackets(corpus io.Reader, ids []string, authoredDir string) ([]packet, error) {
	var cards []packetCard
	if err := json.NewDecoder(corpus).Decode(&cards); err != nil {
		return nil, err
	}
	examples, err := authoredExamples(authoredDir)
	if err != nil {
		return nil, err
	}
	var packets []packet
	for _, id := range ids {
		i := slices.IndexFunc(cards, func(c packetCard) bool { return c.OracleID == id })
		if i < 0 {
			return nil, fmt.Errorf("oracle identity %s is not in the corpus", id)
		}
		card := cards[i]
		faces := card.CardFaces
		if len(faces) == 0 {
			faces = []packetFace{{Name: card.Name, ManaCost: card.ManaCost, TypeLine: card.TypeLine,
				OracleText: card.OracleText, Power: card.Power, Toughness: card.Toughness}}
		}
		p := packet{OracleID: card.OracleID, Printing: card.ID, Name: card.Name, Layout: card.Layout,
			Commander: card.Legalities["commander"] == "legal", RulingsURI: card.RulingsURI, Faces: faces,
			Paragraphs:   []packetParagraph{},
			NotPerformed: "No Oracle, rulings or Comprehensive Rules source was read to build this packet; read them before design."}
		for _, face := range faces[1:] {
			if face.ManaCost != faces[0].ManaCost {
				p.Differences = append(p.Differences, fmt.Sprintf("%s costs %q; %s costs %q", face.Name, face.ManaCost, faces[0].Name, faces[0].ManaCost))
			}
			if strings.Contains(face.OracleText, "target") != strings.Contains(faces[0].OracleText, "target") {
				p.Differences = append(p.Differences, fmt.Sprintf("only one of %s and %s targets", faces[0].Name, face.Name))
			}
		}
		for _, face := range faces {
			for line := range strings.SplitSeq(face.OracleText, "\n") {
				if strings.TrimSpace(line) == "" {
					continue
				}
				p.Paragraphs = append(p.Paragraphs, packetParagraph{Text: line, Examples: examples[packetParagraphKey(face.Name, line)]})
			}
		}
		packets = append(packets, p)
	}
	return packets, nil
}
