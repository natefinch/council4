package game

import (
	"testing"

	"github.com/natefinch/council4/mtg/game/color"
	"github.com/natefinch/council4/mtg/game/types"
)

// TestPreventDamageOneShotSourceFilterValidation proves the one-shot
// chosen-source fields are declared only on an all-damage one-shot shield.
func TestPreventDamageOneShotSourceFilterValidation(t *testing.T) {
	t.Parallel()
	valid := PreventDamage{
		Player: ControllerReference(), All: true, OneShot: true,
		SourceTypes: []types.Card{types.Artifact}, SourceColorFromEntryChoice: true,
	}
	if err := valid.validatePrimitive(nil, false); err != nil {
		t.Fatalf("validatePrimitive() = %v, want a filtered one-shot shield accepted", err)
	}
	group := PreventDamage{Player: ControllerReference(), All: true, OneShot: true, AndControlledCreatures: true}
	if err := group.validatePrimitive(nil, false); err != nil {
		t.Fatalf("validatePrimitive() = %v, want a you-and-your-creatures shield accepted", err)
	}
	for name, invalid := range map[string]PreventDamage{
		"one-shot without All":         {Player: ControllerReference(), Amount: Fixed(2), OneShot: true},
		"types without one-shot":       {Player: ControllerReference(), All: true, SourceTypes: []types.Card{types.Land}},
		"entry color without one-shot": {Player: ControllerReference(), All: true, SourceColorFromEntryChoice: true},
		"creatures without player":     {Object: SourcePermanentReference(), All: true, OneShot: true, AndControlledCreatures: true},
		"creatures with by-source":     {Player: ControllerReference(), All: true, BySource: true, AndControlledCreatures: true},
	} {
		if err := invalid.validatePrimitive(nil, false); err == nil {
			t.Errorf("%s: validatePrimitive() = nil, want rejection", name)
		}
	}
}

// TestPreventDamageRedirectValidation distinguishes chosen-source redirects
// from finite redirects between two permanents.
func TestPreventDamageRedirectValidation(t *testing.T) {
	t.Parallel()
	valid := PreventDamage{
		Player: ControllerReference(), All: true, OneShot: true,
		Redirect: DamageRedirectToObject, RedirectObject: SourcePermanentReference(),
	}
	if err := valid.validatePrimitive(nil, false); err != nil {
		t.Fatalf("validatePrimitive() = %v, want a redirect-to-this-creature shield accepted", err)
	}
	finite := PreventDamage{
		Amount: Fixed(1), Object: SourcePermanentReference(),
		Redirect: DamageRedirectToObject, RedirectObject: TargetPermanentReference(0),
	}
	if err := finite.validatePrimitive(nil, false); err != nil {
		t.Fatalf("validatePrimitive() = %v, want a fixed-amount redirect between permanents accepted", err)
	}
	all := finite
	all.All = true
	noAmount := finite
	noAmount.Amount = Fixed(0)
	sourceFilter := finite
	sourceFilter.SourceColors = []color.Color{color.Red}
	for name, invalid := range map[string]PreventDamage{
		"all without choosing a source": all,
		"finite without an amount":      noAmount,
		"finite with source filter":     sourceFilter,
		"finite with player": {Player: ControllerReference(), Amount: Fixed(1),
			Redirect: DamageRedirectToObject, RedirectObject: SourcePermanentReference()},
		"redirect without one-shot": {Player: ControllerReference(), All: true, Redirect: DamageRedirectToController},
		"object without destination": {Player: ControllerReference(), All: true, OneShot: true,
			Redirect: DamageRedirectToObject},
		"object on player redirect": {Player: ControllerReference(), All: true, OneShot: true,
			Redirect: DamageRedirectToController, RedirectObject: SourcePermanentReference()},
		"object without redirect": {Player: ControllerReference(), All: true, OneShot: true,
			RedirectObject: SourcePermanentReference()},
		"redirect with by-source": {Player: ControllerReference(), All: true, OneShot: true, BySource: true,
			Redirect: DamageRedirectToDamageSourceController},
		"unknown redirect": {Player: ControllerReference(), All: true, OneShot: true, Redirect: DamageRedirect(99)},
	} {
		if err := invalid.validatePrimitive(nil, false); err == nil {
			t.Errorf("%s: validatePrimitive() = nil, want rejection", name)
		}
	}
}

// TestPreventDamageRiderValidation proves half prevention and prevented-amount
// riders are declared only on one-shot chosen-source shields whose riders the
// engine applies.
func TestPreventDamageRiderValidation(t *testing.T) {
	t.Parallel()
	shield := func() PreventDamage { return PreventDamage{Player: ControllerReference(), All: true, OneShot: true} }
	riders := func(riders ...PreventedDamageRider) PreventDamage {
		p := shield()
		p.PreventedRiders = riders
		return p
	}
	half := shield()
	half.PreventHalfRoundedDown = true
	colored := riders(PreventedDamageRiderDamageSourceController)
	colored.RiderSourceColors = []color.Color{color.Red}
	reflexive := riders(PreventedDamageRiderDamageSourceController, PreventedDamageRiderControllerDraws)
	reflexive.RidersReflexive = true
	for name, valid := range map[string]PreventDamage{
		"half": half, "gain": riders(PreventedDamageRiderControllerGainsLife),
		"exile": riders(PreventedDamageRiderControllerExilesLibraryTop), "colored": colored, "reflexive": reflexive,
	} {
		if err := valid.validatePrimitive(nil, false); err != nil {
			t.Errorf("%s: validatePrimitive() = %v, want accepted", name, err)
		}
	}

	invalid := map[string]PreventDamage{
		"riders without one-shot": {Player: ControllerReference(), All: true,
			PreventedRiders: []PreventedDamageRider{PreventedDamageRiderControllerGainsLife}},
		"draw without reflexive":   riders(PreventedDamageRiderControllerDraws),
		"unknown rider":            riders(PreventedDamageRider(99)),
		"duplicate rider":          riders(PreventedDamageRiderControllerGainsLife, PreventedDamageRiderControllerGainsLife),
		"colors without riders":    {Player: ControllerReference(), All: true, OneShot: true, RiderSourceColors: []color.Color{color.Red}},
		"reflexive without riders": {Player: ControllerReference(), All: true, OneShot: true, RidersReflexive: true},
		"half without one-shot":    {Player: ControllerReference(), All: true, PreventHalfRoundedDown: true},
		"half with creatures": {Player: ControllerReference(), All: true, OneShot: true,
			AndControlledCreatures: true, PreventHalfRoundedDown: true},
		"half with redirect": {Player: ControllerReference(), All: true, OneShot: true, PreventHalfRoundedDown: true,
			Redirect: DamageRedirectToController},
		"riders with redirect": {Player: ControllerReference(), All: true, OneShot: true, Redirect: DamageRedirectToController,
			PreventedRiders: []PreventedDamageRider{PreventedDamageRiderControllerGainsLife}},
	}
	exileReflexive := riders(PreventedDamageRiderControllerExilesLibraryTop)
	exileReflexive.RidersReflexive = true
	invalid["reflexive exile"] = exileReflexive
	for name, p := range invalid {
		if err := p.validatePrimitive(nil, false); err == nil {
			t.Errorf("%s: validatePrimitive() = nil, want rejection", name)
		}
	}
}

func TestFinitePreventionCounterRiderValidation(t *testing.T) {
	t.Parallel()
	finite := PreventDamage{
		Object:          TargetPermanentReference(0),
		Amount:          Dynamic(DynamicAmount{Kind: DynamicAmountX}),
		PreventedRiders: []PreventedDamageRider{PreventedDamageRiderRecipientGetsPlusOneCounters},
	}
	if err := finite.validatePrimitive(nil, false); err != nil {
		t.Fatalf("finite counter rider rejected: %v", err)
	}
	for name, alter := range map[string]func(*PreventDamage){
		"one shot":  func(p *PreventDamage) { p.All, p.OneShot = true, true },
		"unlimited": func(p *PreventDamage) { p.All = true },
		"by source": func(p *PreventDamage) { p.BySource = true },
		"reflexive": func(p *PreventDamage) { p.RidersReflexive = true },
		"redirect": func(p *PreventDamage) {
			p.Redirect, p.RedirectObject = DamageRedirectToObject, SourcePermanentReference()
		},
		"filtered":   func(p *PreventDamage) { p.RiderSourceColors = []color.Color{color.Red} },
		"player":     func(p *PreventDamage) { p.Object, p.Player = ObjectReference{}, ControllerReference() },
		"any target": func(p *PreventDamage) { p.Object, p.AnyTarget = ObjectReference{}, AnyTargetDamageRecipient(0) },
		"another rider": func(p *PreventDamage) {
			p.PreventedRiders = append(p.PreventedRiders, PreventedDamageRiderControllerGainsLife)
		},
	} {
		t.Run(name, func(t *testing.T) {
			invalid := finite
			alter(&invalid)
			if err := invalid.validatePrimitive(nil, false); err == nil {
				t.Fatal("unsupported shield accepted")
			}
		})
	}
}
