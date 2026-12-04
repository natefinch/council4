package rules

import "github.com/natefinch/council4/mtg/game"

func handlePrepare(r *effectResolver, prim game.Prepare) effectResolved {
	res := effectResolved{accepted: true}
	permanent, ok := r.resolveObject(prim.Object)
	if !ok || !activeBattlefieldPermanent(permanent) || permanent.Prepared || permanent.FaceDown {
		return res
	}
	if _, _, ok := preparedSpellSource(r.game, permanent); !ok || permanentHasCopyLayer(r.game, permanent) {
		return res
	}
	// The existing cast route represents the exiled copy by the designation
	// and the source's native prepare face; it does not mint a physical card.
	permanent.Prepared = true
	res.succeeded = true
	return res
}
