package game

import (
	"testing"

	"github.com/natefinch/council4/mtg/game/cost"
	"github.com/natefinch/council4/mtg/game/types"
	"github.com/natefinch/council4/mtg/game/zone"
	"github.com/natefinch/council4/opt"
)

func TestGrantCastPermissionValidationAllowsExactExilePermission(t *testing.T) {
	card := &CardDef{CardFace: CardFace{
		Name:  "Exact Exile Permission Fixture",
		Types: []types.Card{types.Creature},
		ActivatedAbilities: []ActivatedAbility{{
			ManaCost:       opt.Val(cost.Mana{cost.O(2)}),
			ZoneOfFunction: zone.Hand,
			AdditionalCosts: []cost.Additional{{
				Kind:   cost.AdditionalExileSource,
				Source: zone.Hand,
				Amount: 1,
			}},
			Content: Mode{Sequence: []Instruction{{
				Primitive: GrantCastPermission{
					Card:     CardReference{Kind: CardReferenceSource},
					FromZone: zone.Exile,
					Face:     FaceFront,
					Duration: DurationPermanent,
				},
			}}}.Ability(),
		}},
	}}

	if issues := ValidateCardDef(card); len(issues) != 0 {
		t.Fatalf("ValidateCardDef() = %+v, want exact face-specific exile permission accepted", issues)
	}
}

func TestGrantCastPermissionValidationKeepsSourceZoneDurationPairsNarrow(t *testing.T) {
	tests := []struct {
		name       string
		permission GrantCastPermission
		wantValid  bool
	}{
		{
			name: "graveyard until end of turn",
			permission: GrantCastPermission{
				Card: CardReference{Kind: CardReferenceSource}, FromZone: zone.Graveyard,
				Face: FaceFront, Duration: DurationUntilEndOfTurn,
			},
			wantValid: true,
		},
		{
			name: "graveyard until end of your next turn",
			permission: GrantCastPermission{
				Card: CardReference{Kind: CardReferenceSource}, FromZone: zone.Graveyard,
				Face: FaceFront, Duration: DurationUntilEndOfYourNextTurn,
			},
			wantValid: true,
		},
		{
			name: "exile while it remains exiled",
			permission: GrantCastPermission{
				Card: CardReference{Kind: CardReferenceSource}, FromZone: zone.Exile,
				Face: FaceFront, Duration: DurationPermanent,
			},
			wantValid: true,
		},
		{
			name: "graveyard permanent duration",
			permission: GrantCastPermission{
				Card: CardReference{Kind: CardReferenceSource}, FromZone: zone.Graveyard,
				Face: FaceFront, Duration: DurationPermanent,
			},
		},
		{
			name: "exile turn duration",
			permission: GrantCastPermission{
				Card: CardReference{Kind: CardReferenceSource}, FromZone: zone.Exile,
				Face: FaceFront, Duration: DurationUntilEndOfTurn,
			},
		},
		{
			name: "library permanent duration",
			permission: GrantCastPermission{
				Card: CardReference{Kind: CardReferenceSource}, FromZone: zone.Library,
				Face: FaceFront, Duration: DurationPermanent,
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			err := test.permission.validatePrimitive(nil, false)
			if test.wantValid && err != nil {
				t.Fatalf("validatePrimitive() = %v, want accepted", err)
			}
			if !test.wantValid && err == nil {
				t.Fatal("validatePrimitive() = nil, want unsupported source-zone/duration pair rejected")
			}
		})
	}
}
