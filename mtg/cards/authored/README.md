# Authored card implementations

Register complete Go implementations in [`Cards`](cards.go). The [default
registry](../README.md#using-the-registry) combines these entries with existing
letter packages. A draft file alone is not a registration. Keep scenario
references on the entry and source reviews in the gameplay tests.

Use the [authoring guide](../../../docs/card-authoring.md) and
[shared Engine operations](../../cardprogram/README.md#capability-lookup).
Keep costs, targets and applicability inspectable, and mutable state in the
Game. For current support or outstanding cards, [query the registry](../../../README.md#card-support).
