package main

import (
	"fmt"

	"github.com/natefinch/council4/internal/carddata"
	"github.com/natefinch/council4/mtg/cards"
)

// Check the actual definition against the pinned input at admission instead
// of recording a second copy of its metadata and checking it in a later test.
func verifyBatch(queue *manifest, batchID, owner string, index registrations, registry *cards.Registry, corpus []carddata.ScryfallCard, blocked map[string]reviewedRecord) error {
	updated := *queue
	if err := settle(&updated, "verify", batchID, owner, 0, "", index, blocked); err != nil {
		return err
	}
	members := make(map[string]record)
	for _, r := range updated.Records {
		if r.Batch == batchID {
			members[r.OracleID] = r
		}
	}
	if err := verifyDefinitions(members, registry, corpus); err != nil {
		return err
	}
	*queue = updated
	return nil
}

func verifyDefinitions(members map[string]record, registry *cards.Registry, corpus []carddata.ScryfallCard) error {
	for _, card := range corpus {
		r, ok := members[card.OracleID]
		if !ok {
			continue
		}
		if r.Revision != card.ID || r.Name != card.Name {
			return fmt.Errorf("stale batch member %s", r.Name)
		}
		delete(members, card.OracleID)
		def, err := registry.LookupOracleID(card.OracleID)
		if err != nil {
			return err
		}
		faces := card.CardFaces
		if len(faces) == 0 {
			faces = []carddata.ScryfallCardFace{{Name: card.Name, OracleText: card.OracleText}}
		}
		indices := def.FaceIndexes()
		if len(indices) != len(faces) {
			return fmt.Errorf("%s: wrong number of registered faces", card.Name)
		}
		for i, face := range faces {
			got, exists := def.Face(indices[i])
			if !exists || got.Name != face.Name || got.OracleText != face.OracleText {
				return fmt.Errorf("%s: registered face %q differs from pinned Oracle text or name", card.Name, face.Name)
			}
		}
	}
	if len(members) > 0 {
		return fmt.Errorf("%d batch members missing from pinned corpus", len(members))
	}
	return nil
}
