# Commander roster inputs

[`corpus.json`](corpus.json) pins the local Scryfall Oracle input for authoring.
[`../commander.json`](../commander.json) is the stable format roster. It has no
implementation status, rules text, printing IDs, timestamps or per-run counts.
The default Go registry is the only source of [support](../../README.md#card-support).

Refresh only for a set release or a format legality change:

1. Review the new Oracle data and update the pin. Set `COUNCIL4_ORACLE_CARDS`
   to the verified local JSON array, or put it under the user cache directory
   at `council4/pinned/<json_sha256>.json`. No download or compilation is needed.
2. From the repository root run `go run ./cmd/commanderlist`. Review the
   membership diff. Preserve claims and reconcile changed printing references
   and blockers against the new input before updating the queue's corpus binding.
3. Run `go run ./cmd/cardqueue -operation check -corpus PATH` on the new pin.
   No ordinary card implementation should change the roster.

`cards` uses `legalities.commander == "legal"` on Oracle identities, not the
platforms of one representative printing. A paper-legal card can have an
MTGO-only representative. `pieces` contains linked paper tokens, emblems,
meld results, dungeons and markers. Meld results are not independent deck
cards. The generator follows Scryfall `all_parts` links in both directions,
including pieces made by another piece. It uses exact printings or unique
name/type matches, never a guessed same-name token. This describes printed
objects represented in the pin, not every possible token copy or game state.
