package game

// Kind implements Primitive for Damage.
func (Damage) Kind() PrimitiveKind { return PrimitiveDamage }

// Kind implements Primitive for Draw.
func (Draw) Kind() PrimitiveKind { return PrimitiveDraw }

// Kind implements Primitive for ReorderLibraryTop.
func (ReorderLibraryTop) Kind() PrimitiveKind { return PrimitiveReorderLibraryTop }

// Kind implements Primitive for LookAtLibraryTop.
func (LookAtLibraryTop) Kind() PrimitiveKind { return PrimitiveLookAtLibraryTop }

// Kind implements Primitive for ShuffleLibrary.
func (ShuffleLibrary) Kind() PrimitiveKind { return PrimitiveShuffleLibrary }

// Kind implements Primitive for ShuffleGraveyardIntoLibrary.
func (ShuffleGraveyardIntoLibrary) Kind() PrimitiveKind {
	return PrimitiveShuffleGraveyardIntoLibrary
}

// Kind implements Primitive for LookAtHand.
func (LookAtHand) Kind() PrimitiveKind { return PrimitiveLookAtHand }

// Kind implements Primitive for ChooseDiscardFromHand.
func (ChooseDiscardFromHand) Kind() PrimitiveKind { return PrimitiveChooseDiscardFromHand }

// Kind implements Primitive for ExileEntireHand.
func (ExileEntireHand) Kind() PrimitiveKind { return PrimitiveExileEntireHand }

// Kind implements Primitive for ReturnExiledCardsToHand.
func (ReturnExiledCardsToHand) Kind() PrimitiveKind { return PrimitiveReturnExiledCardsToHand }

// Kind implements Primitive for ReturnExiledCardsWithCounter.
func (ReturnExiledCardsWithCounter) Kind() PrimitiveKind {
	return PrimitiveReturnExiledCardsWithCounter
}

// Kind implements Primitive for ChampionExile.
func (ChampionExile) Kind() PrimitiveKind { return PrimitiveChampionExile }

// Kind implements Primitive for ReturnLinkedExiledCardsToBattlefield.
func (ReturnLinkedExiledCardsToBattlefield) Kind() PrimitiveKind {
	return PrimitiveReturnLinkedExiledCardsToBattlefield
}

// Kind implements Primitive for EachPlayerChooseDestroy.
func (EachPlayerChooseDestroy) Kind() PrimitiveKind { return PrimitiveEachPlayerChooseDestroy }

// Kind implements Primitive for OptionalCounterForEachPlayer.
func (OptionalCounterForEachPlayer) Kind() PrimitiveKind {
	return PrimitiveOptionalCounterForEachPlayer
}

// Kind implements Primitive for CreateTokenForEachDestroyed.
func (CreateTokenForEachDestroyed) Kind() PrimitiveKind {
	return PrimitiveCreateTokenForEachDestroyed
}

// Kind implements Primitive for DrawForEachExiled.
func (DrawForEachExiled) Kind() PrimitiveKind { return PrimitiveDrawForEachExiled }

// Kind implements Primitive for ManifestForEachLinked.
func (ManifestForEachLinked) Kind() PrimitiveKind { return PrimitiveManifestForEachLinked }

// Kind implements Primitive for RemoveTargetsForToken.
func (RemoveTargetsForToken) Kind() PrimitiveKind { return PrimitiveRemoveTargetsForToken }

// Kind implements Primitive for CastForFree.
func (CastForFree) Kind() PrimitiveKind { return PrimitiveCastForFree }

// Kind implements Primitive for ChooseFromZone.
func (ChooseFromZone) Kind() PrimitiveKind { return PrimitiveChooseFromZone }

// Kind implements Primitive for Discard.
func (Discard) Kind() PrimitiveKind { return PrimitiveDiscard }

// Kind implements Primitive for Destroy.
func (Destroy) Kind() PrimitiveKind { return PrimitiveDestroy }

// Kind implements Primitive for AddMana.
func (AddMana) Kind() PrimitiveKind { return PrimitiveAddMana }

// Kind implements Primitive for AddCounter.
func (AddCounter) Kind() PrimitiveKind { return PrimitiveAddCounter }

// Kind implements Primitive for AddPlayerCounter.
func (AddPlayerCounter) Kind() PrimitiveKind { return PrimitiveAddPlayerCounter }

// Kind implements Primitive for MoveCounters.
func (MoveCounters) Kind() PrimitiveKind { return PrimitiveMoveCounters }

// Kind implements Primitive for ApplyContinuous.
func (ApplyContinuous) Kind() PrimitiveKind { return PrimitiveApplyContinuous }

// Kind implements Primitive for ApplyRule.
func (ApplyRule) Kind() PrimitiveKind { return PrimitiveApplyRule }

// Kind implements Primitive for PlayerMayPayGenericOrRule.
func (PlayerMayPayGenericOrRule) Kind() PrimitiveKind { return PrimitivePlayerMayPayGenericOrRule }

// Kind implements Primitive for ModifyPT.
func (ModifyPT) Kind() PrimitiveKind { return PrimitiveModifyPT }

// Kind implements Primitive for Fight.
func (Fight) Kind() PrimitiveKind { return PrimitiveFight }

// Kind implements Primitive for CorrelatedFight.
func (CorrelatedFight) Kind() PrimitiveKind { return PrimitiveCorrelatedFight }

// Kind implements Primitive for ExileTargetSpells.
func (ExileTargetSpells) Kind() PrimitiveKind { return PrimitiveExileTargetSpells }

// Kind implements Primitive for VentureIntoDungeon.
func (VentureIntoDungeon) Kind() PrimitiveKind { return PrimitiveVentureIntoDungeon }

// Kind implements Primitive for VentureIntoUndercity.
func (VentureIntoUndercity) Kind() PrimitiveKind { return PrimitiveVentureIntoUndercity }

// Kind implements Primitive for TakeInitiative.
func (TakeInitiative) Kind() PrimitiveKind { return PrimitiveTakeInitiative }

// Kind implements Primitive for RevealPutOntoBattlefield.
func (RevealPutOntoBattlefield) Kind() PrimitiveKind { return PrimitiveRevealPutOntoBattlefield }

// Kind implements Primitive for CastLinkedCardForFree.
func (CastLinkedCardForFree) Kind() PrimitiveKind { return PrimitiveCastLinkedCardForFree }

// Kind implements Primitive for RollDiceCreateTokens.
func (RollDiceCreateTokens) Kind() PrimitiveKind { return PrimitiveRollDiceCreateTokens }

// Kind implements Primitive for RevealToHandDrainManaValue.
func (RevealToHandDrainManaValue) Kind() PrimitiveKind { return PrimitiveRevealToHandDrainManaValue }

// Kind implements Primitive for GoadForEachOpponent.
func (GoadForEachOpponent) Kind() PrimitiveKind { return PrimitiveGoadForEachOpponent }

// Kind implements Primitive for CreateCommanderCopyToken.
func (CreateCommanderCopyToken) Kind() PrimitiveKind { return PrimitiveCreateCommanderCopyToken }

// Kind implements Primitive for Tap.
func (Tap) Kind() PrimitiveKind { return PrimitiveTap }

// Kind implements Primitive for TapOrUntap.
func (TapOrUntap) Kind() PrimitiveKind { return PrimitiveTapOrUntap }

// Kind implements Primitive for Search.
func (Search) Kind() PrimitiveKind { return PrimitiveSearch }

// Kind implements Primitive for Reveal.
func (Reveal) Kind() PrimitiveKind { return PrimitiveReveal }

// Kind implements Primitive for PutOnBattlefield.
func (PutOnBattlefield) Kind() PrimitiveKind { return PrimitivePutOnBattlefield }

// Kind implements Primitive for CreateToken.
func (CreateToken) Kind() PrimitiveKind { return PrimitiveCreateToken }

// Kind implements Primitive for ShufflePermanentIntoLibrary.
func (ShufflePermanentIntoLibrary) Kind() PrimitiveKind { return PrimitiveShufflePermanentIntoLibrary }

// Kind implements Primitive for StartEngines.
func (StartEngines) Kind() PrimitiveKind { return PrimitiveStartEngines }

// Kind implements Primitive for BecomeMonarch.
func (BecomeMonarch) Kind() PrimitiveKind { return PrimitiveBecomeMonarch }

// Kind implements Primitive for PartitionExiledCostCards.
func (PartitionExiledCostCards) Kind() PrimitiveKind { return PrimitivePartitionExiledCostCards }

// Kind implements Primitive for CantBecomeMonarch.
func (CantBecomeMonarch) Kind() PrimitiveKind { return PrimitiveCantBecomeMonarch }

// Kind implements Primitive for GainCityBlessing.
func (GainCityBlessing) Kind() PrimitiveKind { return PrimitiveGainCityBlessing }

// Kind implements Primitive for CopyCard.
func (CopyCard) Kind() PrimitiveKind { return PrimitiveCopyCard }

// Kind implements Primitive for PlayLinkedExiledCard.
func (PlayLinkedExiledCard) Kind() PrimitiveKind { return PrimitivePlayLinkedExiledCard }

// Kind implements Primitive for ReplaceLinkedExiledCard.
func (ReplaceLinkedExiledCard) Kind() PrimitiveKind {
	return PrimitiveReplaceLinkedExiledCard
}

// Kind implements Primitive for SetClassLevel.
func (SetClassLevel) Kind() PrimitiveKind { return PrimitiveSetClassLevel }

// Kind implements Primitive for Monstrosity.
func (Monstrosity) Kind() PrimitiveKind { return PrimitiveMonstrosity }

// Kind implements Primitive for DiscoverCards.
func (DiscoverCards) Kind() PrimitiveKind { return PrimitiveDiscoverCards }

// Kind implements Primitive for Pay.
func (Pay) Kind() PrimitiveKind { return PrimitivePay }

// Kind implements Primitive for PayRepeatedly.
func (PayRepeatedly) Kind() PrimitiveKind { return PrimitivePayRepeatedly }

// Kind implements Primitive for Choose.
func (Choose) Kind() PrimitiveKind { return PrimitiveChoose }

// Kind implements Primitive for GainLife.
func (GainLife) Kind() PrimitiveKind { return PrimitiveGainLife }

// Kind implements Primitive for LoseLife.
func (LoseLife) Kind() PrimitiveKind { return PrimitiveLoseLife }

// Kind implements Primitive for ExchangeLifeTotalWithSourceCharacteristic.
func (ExchangeLifeTotalWithSourceCharacteristic) Kind() PrimitiveKind {
	return PrimitiveExchangeLifeTotalWithSourceCharacteristic
}

// Kind implements Primitive for PlayerLosesGame.
func (PlayerLosesGame) Kind() PrimitiveKind { return PrimitivePlayerLosesGame }

// Kind implements Primitive for PlayerWinsGame.
func (PlayerWinsGame) Kind() PrimitiveKind { return PrimitivePlayerWinsGame }

// Kind implements Primitive for PunisherEachLoseLife.
func (PunisherEachLoseLife) Kind() PrimitiveKind { return PrimitivePunisherEachLoseLife }

// Kind implements Primitive for RepeatProcess.
func (RepeatProcess) Kind() PrimitiveKind { return PrimitiveRepeatProcess }

// Kind implements Primitive for CopyStackObject.
func (CopyStackObject) Kind() PrimitiveKind { return PrimitiveCopyStackObject }

// Kind implements Primitive for MovePermanent.
func (MovePermanent) Kind() PrimitiveKind { return PrimitiveMovePermanent }

// Kind implements Primitive for MoveResolvingSpell.
func (MoveResolvingSpell) Kind() PrimitiveKind { return PrimitiveMoveResolvingSpell }

// Kind implements Primitive for Sacrifice.
func (Sacrifice) Kind() PrimitiveKind { return PrimitiveSacrifice }

// Kind implements Primitive for SacrificePermanents.
func (SacrificePermanents) Kind() PrimitiveKind { return PrimitiveSacrificePermanents }

// Kind implements Primitive for KeepOnePerType.
func (KeepOnePerType) Kind() PrimitiveKind { return PrimitiveKeepOnePerType }

// Kind implements Primitive for KeepPermanents.
func (KeepPermanents) Kind() PrimitiveKind { return PrimitiveKeepPermanents }

// Kind implements Primitive for Untap.
func (Untap) Kind() PrimitiveKind { return PrimitiveUntap }

// Kind implements Primitive for SkipNextUntap.
func (SkipNextUntap) Kind() PrimitiveKind { return PrimitiveSkipNextUntap }

// Kind implements Primitive for RemoveFromCombat.
func (RemoveFromCombat) Kind() PrimitiveKind { return PrimitiveRemoveFromCombat }

// Kind implements Primitive for CounterObject.
func (CounterObject) Kind() PrimitiveKind { return PrimitiveCounterObject }

// Kind implements Primitive for MoveTopOfLibrary.
func (MoveTopOfLibrary) Kind() PrimitiveKind { return PrimitiveMoveTopOfLibrary }

// Kind implements Primitive for PutHandOnLibraryThenDraw.
func (PutHandOnLibraryThenDraw) Kind() PrimitiveKind { return PrimitivePutHandOnLibraryThenDraw }

// Kind implements Primitive for DiscardThenDraw.
func (DiscardThenDraw) Kind() PrimitiveKind { return PrimitiveDiscardThenDraw }

// Kind implements Primitive for DiscardUnlessType.
func (DiscardUnlessType) Kind() PrimitiveKind { return PrimitiveDiscardUnlessType }

// Kind implements Primitive for RevealUntil.
func (RevealUntil) Kind() PrimitiveKind { return PrimitiveRevealUntil }

// Kind implements Primitive for Scry.
func (Scry) Kind() PrimitiveKind { return PrimitiveScry }

// Kind implements Primitive for Surveil.
func (Surveil) Kind() PrimitiveKind { return PrimitiveSurveil }

// Kind implements Primitive for Dig.
func (Dig) Kind() PrimitiveKind { return PrimitiveDig }

// Kind implements Primitive for PileSplit.
func (PileSplit) Kind() PrimitiveKind { return PrimitivePileSplit }

// Kind implements Primitive for RevealTopPartition.
func (RevealTopPartition) Kind() PrimitiveKind { return PrimitiveRevealTopPartition }

// Kind implements Primitive for ImpulseExile.
func (ImpulseExile) Kind() PrimitiveKind { return PrimitiveImpulseExile }

// Kind implements Primitive for ExileLibraryUntilNonlandCast.
func (ExileLibraryUntilNonlandCast) Kind() PrimitiveKind {
	return PrimitiveExileLibraryUntilNonlandCast
}

// Kind implements Primitive for IterativeLibraryProcess.
func (IterativeLibraryProcess) Kind() PrimitiveKind {
	return PrimitiveIterativeLibraryProcess
}

// Kind implements Primitive for ExileTopEachLibraryCastFree.
func (ExileTopEachLibraryCastFree) Kind() PrimitiveKind {
	return PrimitiveExileTopEachLibraryCastFree
}

// Kind implements Primitive for Investigate.
func (Investigate) Kind() PrimitiveKind { return PrimitiveInvestigate }

// Kind implements Primitive for Proliferate.
func (Proliferate) Kind() PrimitiveKind { return PrimitiveProliferate }

// Kind implements Primitive for Explore.
func (Explore) Kind() PrimitiveKind { return PrimitiveExplore }

// Kind implements Primitive for Manifest.
func (Manifest) Kind() PrimitiveKind { return PrimitiveManifest }

// Kind implements Primitive for Goad.
func (Goad) Kind() PrimitiveKind { return PrimitiveGoad }

// Kind implements Primitive for RemoveCounter.
func (RemoveCounter) Kind() PrimitiveKind { return PrimitiveRemoveCounter }

// Kind implements Primitive for Transform.
func (Transform) Kind() PrimitiveKind { return PrimitiveTransform }

// Kind implements Primitive for TurnFaceDown.
func (TurnFaceDown) Kind() PrimitiveKind { return PrimitiveTurnFaceDown }

// Kind implements Primitive for PhaseOut.
func (PhaseOut) Kind() PrimitiveKind { return PrimitivePhaseOut }

// Kind implements Primitive for Regenerate.
func (Regenerate) Kind() PrimitiveKind { return PrimitiveRegenerate }

// Kind implements Primitive for BecomeCopy.
func (BecomeCopy) Kind() PrimitiveKind { return PrimitiveBecomeCopy }

// Kind implements Primitive for Amass.
func (Amass) Kind() PrimitiveKind { return PrimitiveAmass }

// Kind implements Primitive for Incubate.
func (Incubate) Kind() PrimitiveKind { return PrimitiveIncubate }

// Kind implements Primitive for TakeExtraTurn.
func (TakeExtraTurn) Kind() PrimitiveKind { return PrimitiveTakeExtraTurn }

// Kind implements Primitive for EmpowerJace.
func (EmpowerJace) Kind() PrimitiveKind { return PrimitiveEmpowerJace }

// Kind implements Primitive for Renown.
func (Renown) Kind() PrimitiveKind { return PrimitiveRenown }

// Kind implements Primitive for Adapt.
func (Adapt) Kind() PrimitiveKind { return PrimitiveAdapt }

// Kind implements Primitive for Bolster.
func (Bolster) Kind() PrimitiveKind { return PrimitiveBolster }

// Kind implements Primitive for Connive.
func (Connive) Kind() PrimitiveKind { return PrimitiveConnive }

// Kind implements Primitive for BecomeSaddled.
func (BecomeSaddled) Kind() PrimitiveKind { return PrimitiveBecomeSaddled }

// Kind implements Primitive for SkipStep.
func (SkipStep) Kind() PrimitiveKind { return PrimitiveSkipStep }

// Kind implements Primitive for CreateEmblem.
func (CreateEmblem) Kind() PrimitiveKind { return PrimitiveCreateEmblem }

// Kind implements Primitive for CreateDelayedTrigger.
func (CreateDelayedTrigger) Kind() PrimitiveKind { return PrimitiveCreateDelayedTrigger }

// Kind implements Primitive for CreateReflexiveTrigger.
func (CreateReflexiveTrigger) Kind() PrimitiveKind { return PrimitiveCreateReflexiveTrigger }

// Kind implements Primitive for CreateReplacement.
func (CreateReplacement) Kind() PrimitiveKind { return PrimitiveCreateReplacement }

// Kind implements Primitive for PreventDamage.
func (PreventDamage) Kind() PrimitiveKind { return PrimitivePreventDamage }

// Kind implements Primitive for MoveCard.
func (MoveCard) Kind() PrimitiveKind { return PrimitiveMoveCard }

// Kind implements Primitive for MoveCommander.
func (MoveCommander) Kind() PrimitiveKind { return PrimitiveMoveCommander }

// Kind implements Primitive for ChooseNewTargets.
func (ChooseNewTargets) Kind() PrimitiveKind { return PrimitiveChooseNewTargets }

// Kind implements Primitive for ChangeStackObjectController.
func (ChangeStackObjectController) Kind() PrimitiveKind {
	return PrimitiveChangeStackObjectController
}

// Kind implements Primitive for GroupSourceDamage.
func (GroupSourceDamage) Kind() PrimitiveKind { return PrimitiveGroupSourceDamage }

// Kind implements Primitive for GroupSelfPowerDamage.
func (GroupSelfPowerDamage) Kind() PrimitiveKind { return PrimitiveGroupSelfPowerDamage }

// Kind implements Primitive for PutLinkedExiledCardsInLibrary.
func (PutLinkedExiledCardsInLibrary) Kind() PrimitiveKind {
	return PrimitivePutLinkedExiledCardsInLibrary
}

// Kind implements Primitive for GrantCastPermission.
func (GrantCastPermission) Kind() PrimitiveKind { return PrimitiveGrantCastPermission }

func (GrantFlashbackUntilEndOfTurn) Kind() PrimitiveKind {
	return PrimitiveGrantFlashbackUntilEndOfTurn
}

// Kind implements Primitive for ExileForPlay.
func (ExileForPlay) Kind() PrimitiveKind { return PrimitiveExileForPlay }

// Kind implements Primitive for ExilePermanentForPlay.
func (ExilePermanentForPlay) Kind() PrimitiveKind { return PrimitiveExilePermanentForPlay }

// Kind implements Primitive for PlayChosenExiledCard.
func (PlayChosenExiledCard) Kind() PrimitiveKind { return PrimitivePlayChosenExiledCard }

// Kind implements Primitive for HideawayExile.
func (HideawayExile) Kind() PrimitiveKind { return PrimitiveHideawayExile }

// Kind implements Primitive for PlayHideawayCard.
func (PlayHideawayCard) Kind() PrimitiveKind { return PrimitivePlayHideawayCard }

// Kind implements Primitive for Attach.
func (Attach) Kind() PrimitiveKind { return PrimitiveAttach }

// Kind implements Primitive for MassReturnFromGraveyard.
func (MassReturnFromGraveyard) Kind() PrimitiveKind { return PrimitiveMassReturnFromGraveyard }

// Kind implements Primitive for MassReanimationExchange.
func (MassReanimationExchange) Kind() PrimitiveKind { return PrimitiveMassReanimationExchange }

// Kind implements Primitive for AddExtraPhases.
func (AddExtraPhases) Kind() PrimitiveKind { return PrimitiveAddExtraPhases }

// Kind implements Primitive for AddExtraUpkeepStep.
func (AddExtraUpkeepStep) Kind() PrimitiveKind { return PrimitiveAddExtraUpkeepStep }

// Kind implements Primitive for RollDie.
func (RollDie) Kind() PrimitiveKind { return PrimitiveRollDie }

func (Damage) isPrimitive()                               {}
func (Draw) isPrimitive()                                 {}
func (ReorderLibraryTop) isPrimitive()                    {}
func (LookAtLibraryTop) isPrimitive()                     {}
func (ShuffleLibrary) isPrimitive()                       {}
func (ShuffleGraveyardIntoLibrary) isPrimitive()          {}
func (LookAtHand) isPrimitive()                           {}
func (ChooseDiscardFromHand) isPrimitive()                {}
func (ExileEntireHand) isPrimitive()                      {}
func (ReturnExiledCardsToHand) isPrimitive()              {}
func (ReturnExiledCardsWithCounter) isPrimitive()         {}
func (ChampionExile) isPrimitive()                        {}
func (ReturnLinkedExiledCardsToBattlefield) isPrimitive() {}
func (EachPlayerChooseDestroy) isPrimitive()              {}
func (OptionalCounterForEachPlayer) isPrimitive()         {}
func (CreateTokenForEachDestroyed) isPrimitive()          {}
func (DrawForEachExiled) isPrimitive()                    {}
func (ForEachPlayer) isPrimitive()                        {}
func (ManifestForEachLinked) isPrimitive()                {}
func (RemoveTargetsForToken) isPrimitive()                {}
func (CastForFree) isPrimitive()                          {}
func (ChooseFromZone) isPrimitive()                       {}
func (Discard) isPrimitive()                              {}
func (Destroy) isPrimitive()                              {}
func (AddMana) isPrimitive()                              {}
func (AddCounter) isPrimitive()                           {}
func (AddPlayerCounter) isPrimitive()                     {}
func (MoveCounters) isPrimitive()                         {}
func (ApplyContinuous) isPrimitive()                      {}
func (ApplyRule) isPrimitive()                            {}
func (PlayerMayPayGenericOrRule) isPrimitive()            {}
func (ModifyPT) isPrimitive()                             {}
func (Fight) isPrimitive()                                {}
func (CorrelatedFight) isPrimitive()                      {}
func (ExileTargetSpells) isPrimitive()                    {}
func (VentureIntoDungeon) isPrimitive()                   {}
func (VentureIntoUndercity) isPrimitive()                 {}
func (TakeInitiative) isPrimitive()                       {}
func (RevealPutOntoBattlefield) isPrimitive()             {}
func (CastLinkedCardForFree) isPrimitive()                {}
func (RollDiceCreateTokens) isPrimitive()                 {}
func (RevealToHandDrainManaValue) isPrimitive()           {}
func (GoadForEachOpponent) isPrimitive()                  {}
func (CreateCommanderCopyToken) isPrimitive()             {}
func (Tap) isPrimitive()                                  {}
func (TapOrUntap) isPrimitive()                           {}
func (Search) isPrimitive()                               {}
func (Reveal) isPrimitive()                               {}
func (PutOnBattlefield) isPrimitive()                     {}
func (CreateToken) isPrimitive()                          {}
func (ShufflePermanentIntoLibrary) isPrimitive()          {}
func (StartEngines) isPrimitive()                         {}
func (BecomeMonarch) isPrimitive()                        {}
func (CantBecomeMonarch) isPrimitive()                    {}
func (GainCityBlessing) isPrimitive()                     {}
func (CopyCard) isPrimitive()                             {}
func (PlayLinkedExiledCard) isPrimitive()                 {}
func (PartitionExiledCostCards) isPrimitive()             {}
func (SetClassLevel) isPrimitive()                        {}
func (Monstrosity) isPrimitive()                          {}
func (DiscoverCards) isPrimitive()                        {}
func (Pay) isPrimitive()                                  {}
func (PayRepeatedly) isPrimitive()                        {}
func (Choose) isPrimitive()                               {}
func (GainLife) isPrimitive()                             {}
func (LoseLife) isPrimitive()                             {}
func (PlayerLosesGame) isPrimitive()                      {}
func (PlayerWinsGame) isPrimitive()                       {}
func (PunisherEachLoseLife) isPrimitive()                 {}
func (RepeatProcess) isPrimitive()                        {}
func (CopyStackObject) isPrimitive()                      {}
func (MovePermanent) isPrimitive()                        {}
func (MoveResolvingSpell) isPrimitive()                   {}
func (Sacrifice) isPrimitive()                            {}
func (SacrificePermanents) isPrimitive()                  {}
func (KeepOnePerType) isPrimitive()                       {}
func (KeepPermanents) isPrimitive()                       {}
func (Untap) isPrimitive()                                {}
func (SkipNextUntap) isPrimitive()                        {}
func (RemoveFromCombat) isPrimitive()                     {}
func (CounterObject) isPrimitive()                        {}
func (MoveTopOfLibrary) isPrimitive()                     {}
func (PutHandOnLibraryThenDraw) isPrimitive()             {}
func (DiscardThenDraw) isPrimitive()                      {}
func (DiscardUnlessType) isPrimitive()                    {}
func (RevealUntil) isPrimitive()                          {}
func (Scry) isPrimitive()                                 {}
func (Surveil) isPrimitive()                              {}
func (Dig) isPrimitive()                                  {}
func (PileSplit) isPrimitive()                            {}
func (RevealTopPartition) isPrimitive()                   {}
func (ImpulseExile) isPrimitive()                         {}
func (ExileLibraryUntilNonlandCast) isPrimitive()         {}
func (IterativeLibraryProcess) isPrimitive()              {}
func (ExileTopEachLibraryCastFree) isPrimitive()          {}
func (Investigate) isPrimitive()                          {}
func (Proliferate) isPrimitive()                          {}
func (Explore) isPrimitive()                              {}
func (Manifest) isPrimitive()                             {}
func (Goad) isPrimitive()                                 {}
func (RemoveCounter) isPrimitive()                        {}
func (Transform) isPrimitive()                            {}
func (TurnFaceDown) isPrimitive()                         {}
func (PhaseOut) isPrimitive()                             {}
func (Regenerate) isPrimitive()                           {}
func (BecomeCopy) isPrimitive()                           {}
func (Amass) isPrimitive()                                {}
func (Incubate) isPrimitive()                             {}
func (TakeExtraTurn) isPrimitive()                        {}
func (EmpowerJace) isPrimitive()                          {}
func (Renown) isPrimitive()                               {}
func (Adapt) isPrimitive()                                {}
func (Bolster) isPrimitive()                              {}
func (Connive) isPrimitive()                              {}
func (BecomeSaddled) isPrimitive()                        {}
func (SkipStep) isPrimitive()                             {}
func (CreateEmblem) isPrimitive()                         {}
func (CreateDelayedTrigger) isPrimitive()                 {}
func (CreateReflexiveTrigger) isPrimitive()               {}
func (CreateReplacement) isPrimitive()                    {}
func (PreventDamage) isPrimitive()                        {}
func (MoveCard) isPrimitive()                             {}
func (ReplaceLinkedExiledCard) isPrimitive()              {}
func (MoveCommander) isPrimitive()                        {}
func (GrantCastPermission) isPrimitive()                  {}
func (GrantFlashbackUntilEndOfTurn) isPrimitive()         {}
func (ExileForPlay) isPrimitive()                         {}
func (ExilePermanentForPlay) isPrimitive()                {}
func (PlayChosenExiledCard) isPrimitive()                 {}
func (HideawayExile) isPrimitive()                        {}
func (PlayHideawayCard) isPrimitive()                     {}
func (ChooseNewTargets) isPrimitive()                     {}
func (ChangeStackObjectController) isPrimitive()          {}
func (PutLinkedExiledCardsInLibrary) isPrimitive()        {}
func (Attach) isPrimitive()                               {}
func (MassReturnFromGraveyard) isPrimitive()              {}

func (ExchangeLifeTotalWithSourceCharacteristic) isPrimitive() {}

func (GroupSourceDamage) isPrimitive() {}

func (GroupSelfPowerDamage) isPrimitive() {}

func (MassReanimationExchange) isPrimitive() {}

func (AddExtraPhases) isPrimitive() {}

func (AddExtraUpkeepStep) isPrimitive() {}

func (RollDie) isPrimitive() {}

func (p Damage) instructionRefs() primitiveRefs { return quantityRefs(p.Amount) }
func (p Draw) instructionRefs() primitiveRefs {
	refs := quantityRefs(p.Amount)
	refs.publishesLinked = p.PublishLinked
	return refs
}
func (p ReorderLibraryTop) instructionRefs() primitiveRefs {
	return quantityRefs(p.Amount)
}
func (p LookAtLibraryTop) instructionRefs() primitiveRefs {
	return primitiveRefs{publishesLinked: p.PublishLinked, publishesResults: p.PublishCharacteristics.keys()}
}
func (ShuffleLibrary) instructionRefs() primitiveRefs { return primitiveRefs{} }
func (ShuffleGraveyardIntoLibrary) instructionRefs() primitiveRefs {
	return primitiveRefs{}
}
func (LookAtHand) instructionRefs() primitiveRefs            { return primitiveRefs{} }
func (ChooseDiscardFromHand) instructionRefs() primitiveRefs { return primitiveRefs{} }
func (p Discard) instructionRefs() primitiveRefs {
	refs := quantityRefs(p.Amount)
	refs.publishesLinked = p.PublishLinked
	return refs
}
func (Destroy) instructionRefs() primitiveRefs { return primitiveRefs{} }
func (p AddCounter) instructionRefs() primitiveRefs {
	refs := quantityRefs(p.Amount)
	refs.publishesLinked = p.PublishLinked
	return refs
}
func (p AddPlayerCounter) instructionRefs() primitiveRefs {
	return quantityRefs(p.Amount)
}
func (p MoveCounters) instructionRefs() primitiveRefs { return quantityRefs(p.Amount) }
func (p ApplyContinuous) instructionRefs() primitiveRefs {
	refs := quantityRefs(p.ChooseUpTo)
	refs.publishesLinked = p.PublishLinked
	if p.PublishLinked != "" && !p.Object.Exists {
		for i := range p.ContinuousEffects {
			group := p.ContinuousEffects[i].Group
			if key, ok := group.LinkedKey(); ok {
				refs.consumesLinked = append(refs.consumesLinked, key)
			}
			if anchor, ok := group.Anchor(); ok {
				refs = mergePrimitiveRefs(refs, objectReferenceRefs(anchor))
			}
			if exclude, ok := group.Exclusion(); ok {
				refs = mergePrimitiveRefs(refs, objectReferenceRefs(exclude))
			}
			if player, ok := group.PlayerAnchor(); ok {
				if object, ok := player.Object(); ok {
					refs = mergePrimitiveRefs(refs, objectReferenceRefs(object))
				}
			}
		}
	}
	return refs
}
func (ApplyRule) instructionRefs() primitiveRefs { return primitiveRefs{} }

func (p PlayerMayPayGenericOrRule) instructionRefs() primitiveRefs {
	return quantityRefs(p.Amount)
}

func (p ModifyPT) instructionRefs() primitiveRefs {
	refs := mergePrimitiveRefs(objectReferenceRefs(p.Object), quantityRefs(p.PowerDelta))
	refs = mergePrimitiveRefs(refs, quantityRefs(p.ToughnessDelta))
	refs.publishesLinked = p.PublishLinked
	return refs
}
func (Fight) instructionRefs() primitiveRefs { return primitiveRefs{} }
func (p CorrelatedFight) instructionRefs() primitiveRefs {
	var refs primitiveRefs
	if p.Subjects != "" {
		refs.consumesLinked = append(refs.consumesLinked, p.Subjects)
	}
	if p.Objects != "" {
		refs.consumesLinked = append(refs.consumesLinked, p.Objects)
	}
	return refs
}
func (p Tap) instructionRefs() primitiveRefs {
	refs := quantityRefs(p.Amount)
	refs.publishesLinked = p.PublishLinked
	return refs
}
func (TapOrUntap) instructionRefs() primitiveRefs { return primitiveRefs{} }
func (p Search) instructionRefs() primitiveRefs {
	refs := quantityRefs(p.Amount)
	refs.publishesLinked = p.PublishLinked
	return refs
}

func (p CreateToken) instructionRefs() primitiveRefs {
	refs := quantityRefs(p.Amount)
	if spec, ok := p.Source.TokenCopy(); ok &&
		spec.Source == TokenCopySourceLinkedExiledCard &&
		spec.LinkID != "" {
		refs.consumesLinked = append(refs.consumesLinked, spec.LinkID)
	}
	if p.EntryAttachedTo.Exists {
		refs = mergePrimitiveRefs(refs, objectReferenceRefs(p.EntryAttachedTo.Val))
	}
	if p.EntryBlocking.Exists {
		refs = mergePrimitiveRefs(refs, objectReferenceRefs(p.EntryBlocking.Val))
	}
	refs.publishesLinked = p.PublishLinked
	refs.publishesLinkedGroup = p.PublishCountGroup
	return refs
}
func (ShufflePermanentIntoLibrary) instructionRefs() primitiveRefs { return primitiveRefs{} }
func (StartEngines) instructionRefs() primitiveRefs                { return primitiveRefs{} }
func (BecomeMonarch) instructionRefs() primitiveRefs               { return primitiveRefs{} }
func (CantBecomeMonarch) instructionRefs() primitiveRefs           { return primitiveRefs{} }
func (GainCityBlessing) instructionRefs() primitiveRefs            { return primitiveRefs{} }
func (p CopyCard) instructionRefs() primitiveRefs {
	if p.LinkID == "" {
		return primitiveRefs{}
	}
	return primitiveRefs{consumesLinked: []LinkedKey{LinkedKey(p.LinkID)}}
}
func (p PlayLinkedExiledCard) instructionRefs() primitiveRefs {
	if p.LinkID == "" {
		return primitiveRefs{}
	}
	return primitiveRefs{consumesLinked: []LinkedKey{LinkedKey(p.LinkID)}}
}
func (p ReplaceLinkedExiledCard) instructionRefs() primitiveRefs {
	return primitiveRefs{publishesLinked: p.LinkID}
}
func (PartitionExiledCostCards) instructionRefs() primitiveRefs { return primitiveRefs{} }
func (p SetClassLevel) instructionRefs() primitiveRefs          { return quantityRefs(p.Amount) }
func (p Monstrosity) instructionRefs() primitiveRefs            { return quantityRefs(p.Amount) }
func (p DiscoverCards) instructionRefs() primitiveRefs          { return quantityRefs(p.Amount) }
func (Pay) instructionRefs() primitiveRefs                      { return primitiveRefs{} }

func (p PayRepeatedly) instructionRefs() primitiveRefs {
	return primitiveRefs{publishesChoice: ChoiceKey(p.PublishCount)}
}

func (p AddMana) instructionRefs() primitiveRefs {
	refs := quantityRefs(p.Amount)
	if p.ChoiceFrom != "" {
		refs.consumesChoices = append(refs.consumesChoices, p.ChoiceFrom)
	}
	return refs
}

func (p Reveal) instructionRefs() primitiveRefs {
	if p.Card.Kind != CardReferenceNone {
		return cardReferenceRefs(p.Card)
	}
	refs := quantityRefs(p.Amount)
	refs.publishesLinked = p.PublishLinked
	refs.publishesResults = p.PublishCharacteristics.keys()
	return refs
}

func (p PutOnBattlefield) instructionRefs() primitiveRefs {
	refs := primitiveRefs{publishesLinked: p.PublishLinked}
	if key := p.Source.sourceLinkedKey(); key != "" {
		refs.consumesLinked = []LinkedKey{key}
	}
	for _, source := range p.Sources {
		if key := source.sourceLinkedKey(); key != "" {
			refs.consumesLinked = append(refs.consumesLinked, key)
		}
		if ref, ok := source.CardRef(); ok {
			refs = mergePrimitiveRefs(refs, cardReferenceRefs(ref))
		}
	}
	if p.EntryAttachedTo.Exists {
		refs = mergePrimitiveRefs(refs, objectReferenceRefs(p.EntryAttachedTo.Val))
	}
	return refs
}

func (p Choose) instructionRefs() primitiveRefs {
	return primitiveRefs{publishesChoice: p.PublishChoice}
}

func (p GainLife) instructionRefs() primitiveRefs             { return quantityRefs(p.Amount) }
func (p LoseLife) instructionRefs() primitiveRefs             { return quantityRefs(p.Amount) }
func (PlayerLosesGame) instructionRefs() primitiveRefs        { return primitiveRefs{} }
func (PlayerWinsGame) instructionRefs() primitiveRefs         { return primitiveRefs{} }
func (p PunisherEachLoseLife) instructionRefs() primitiveRefs { return quantityRefs(p.Amount) }
func (p RepeatProcess) instructionRefs() primitiveRefs        { return quantityRefs(p.Times) }

func (ExchangeLifeTotalWithSourceCharacteristic) instructionRefs() primitiveRefs {
	return primitiveRefs{}
}

func (p MovePermanent) instructionRefs() primitiveRefs {
	refs := objectReferenceRefs(p.Object)
	refs.publishesLinked = p.PublishLinked
	return refs
}

func (MoveResolvingSpell) instructionRefs() primitiveRefs { return primitiveRefs{} }

func (p ExileEntireHand) instructionRefs() primitiveRefs {
	return primitiveRefs{publishesLinked: p.LinkedKey}
}
func (p ReturnExiledCardsToHand) instructionRefs() primitiveRefs {
	return primitiveRefs{consumesLinked: []LinkedKey{p.LinkedKey}}
}
func (ReturnExiledCardsWithCounter) instructionRefs() primitiveRefs {
	return primitiveRefs{}
}
func (p ChampionExile) instructionRefs() primitiveRefs {
	return primitiveRefs{publishesLinked: p.LinkedKey}
}
func (EachPlayerChooseDestroy) instructionRefs() primitiveRefs {
	return primitiveRefs{}
}
func (p OptionalCounterForEachPlayer) instructionRefs() primitiveRefs {
	refs := quantityRefs(p.Amount)
	refs.publishesLinked = p.PublishLinked
	return refs
}
func (p CreateTokenForEachDestroyed) instructionRefs() primitiveRefs {
	return primitiveRefs{consumesLinked: []LinkedKey{p.LinkedKey}}
}
func (p ForEachPlayer) instructionRefs() primitiveRefs {
	return primitiveRefs{publishesLinked: p.LinkedKey}
}
func (p DrawForEachExiled) instructionRefs() primitiveRefs {
	return primitiveRefs{consumesLinked: []LinkedKey{p.LinkedKey}}
}
func (p ManifestForEachLinked) instructionRefs() primitiveRefs {
	return primitiveRefs{consumesLinked: []LinkedKey{p.LinkedKey}}
}
func (p RemoveTargetsForToken) instructionRefs() primitiveRefs {
	return primitiveRefs{publishesLinked: p.LinkedKey}
}
func (p ReturnLinkedExiledCardsToBattlefield) instructionRefs() primitiveRefs {
	refs := quantityRefs(p.Amount)
	refs.consumesLinked = append(refs.consumesLinked, p.LinkedKey)
	return refs
}
func (p CastForFree) instructionRefs() primitiveRefs { return cardReferenceRefs(p.Card) }
func (p ChooseFromZone) instructionRefs() primitiveRefs {
	refs := quantityRefs(p.Quantity)
	if p.Riders.FromLinked != "" {
		refs.consumesLinked = append(refs.consumesLinked, p.Riders.FromLinked)
	}
	if p.Riders.EntersBlocking.Exists {
		refs = mergePrimitiveRefs(refs, objectReferenceRefs(p.Riders.EntersBlocking.Val))
	}
	refs.publishesLinked = p.Riders.PublishLinked
	return refs
}
func (Sacrifice) instructionRefs() primitiveRefs { return primitiveRefs{} }
func (p SacrificePermanents) instructionRefs() primitiveRefs {
	refs := quantityRefs(p.Amount)
	if p.PublishLinked != "" {
		refs.publishesLinked = p.PublishLinked
	}
	return refs
}
func (KeepOnePerType) instructionRefs() primitiveRefs   { return primitiveRefs{} }
func (p KeepPermanents) instructionRefs() primitiveRefs { return quantityRefs(p.Keep) }
func (p Untap) instructionRefs() primitiveRefs {
	return mergePrimitiveRefs(objectReferenceRefs(p.Object), quantityRefs(p.Amount))
}
func (SkipNextUntap) instructionRefs() primitiveRefs        { return primitiveRefs{} }
func (RemoveFromCombat) instructionRefs() primitiveRefs     { return primitiveRefs{} }
func (CounterObject) instructionRefs() primitiveRefs        { return primitiveRefs{} }
func (ExileTargetSpells) instructionRefs() primitiveRefs    { return primitiveRefs{} }
func (VentureIntoDungeon) instructionRefs() primitiveRefs   { return primitiveRefs{} }
func (VentureIntoUndercity) instructionRefs() primitiveRefs { return primitiveRefs{} }
func (TakeInitiative) instructionRefs() primitiveRefs       { return primitiveRefs{} }
func (p RevealPutOntoBattlefield) instructionRefs() primitiveRefs {
	return mergePrimitiveRefs(quantityRefs(p.Look), quantityRefs(p.Counters))
}
func (p CastLinkedCardForFree) instructionRefs() primitiveRefs {
	return primitiveRefs{consumesLinked: []LinkedKey{p.LinkID}}
}
func (RollDiceCreateTokens) instructionRefs() primitiveRefs { return primitiveRefs{} }
func (p RevealToHandDrainManaValue) instructionRefs() primitiveRefs {
	return quantityRefs(p.Amount)
}
func (GoadForEachOpponent) instructionRefs() primitiveRefs      { return primitiveRefs{} }
func (CreateCommanderCopyToken) instructionRefs() primitiveRefs { return primitiveRefs{} }
func (p MoveTopOfLibrary) instructionRefs() primitiveRefs {
	refs := quantityRefs(p.Amount)
	refs.publishesLinked = p.PublishLinked
	return refs
}
func (PutHandOnLibraryThenDraw) instructionRefs() primitiveRefs { return primitiveRefs{} }
func (DiscardThenDraw) instructionRefs() primitiveRefs          { return primitiveRefs{} }
func (DiscardUnlessType) instructionRefs() primitiveRefs        { return primitiveRefs{} }
func (RevealUntil) instructionRefs() primitiveRefs              { return primitiveRefs{} }
func (p Scry) instructionRefs() primitiveRefs                   { return quantityRefs(p.Amount) }
func (p Surveil) instructionRefs() primitiveRefs                { return quantityRefs(p.Amount) }
func (p Dig) instructionRefs() primitiveRefs {
	refs := quantityRefs(p.Look)
	for _, slot := range p.Slots {
		refs = mergePrimitiveRefs(refs, quantityRefs(slot.Count))
	}
	return refs
}
func (p PileSplit) instructionRefs() primitiveRefs          { return quantityRefs(p.Amount) }
func (p RevealTopPartition) instructionRefs() primitiveRefs { return quantityRefs(p.Amount) }
func (p ImpulseExile) instructionRefs() primitiveRefs {
	refs := quantityRefs(p.Amount)
	refs.publishesLinked = p.PublishLinked
	return refs
}

func (ExileLibraryUntilNonlandCast) instructionRefs() primitiveRefs { return primitiveRefs{} }
func (p IterativeLibraryProcess) instructionRefs() primitiveRefs {
	refs := mergePrimitiveRefs(quantityRefs(p.PreExile), objectReferenceRefs(p.DifferentNameFrom))
	refs.publishesLinked = p.PublishLinked
	return refs
}
func (p ExileTopEachLibraryCastFree) instructionRefs() primitiveRefs { return quantityRefs(p.Amount) }
func (p Investigate) instructionRefs() primitiveRefs                 { return quantityRefs(p.Amount) }
func (p Proliferate) instructionRefs() primitiveRefs                 { return quantityRefs(p.Amount) }
func (Explore) instructionRefs() primitiveRefs                       { return primitiveRefs{} }
func (p Manifest) instructionRefs() primitiveRefs {
	return primitiveRefs{publishesLinked: p.PublishLinked}
}
func (p Goad) instructionRefs() primitiveRefs {
	if key, ok := p.Group.LinkedKey(); ok && p.ConsumeLinked {
		return primitiveRefs{consumesLinked: []LinkedKey{key}}
	}
	return primitiveRefs{}
}

func (p RemoveCounter) instructionRefs() primitiveRefs { return quantityRefs(p.Amount) }
func (Transform) instructionRefs() primitiveRefs       { return primitiveRefs{} }
func (TurnFaceDown) instructionRefs() primitiveRefs    { return primitiveRefs{} }
func (PhaseOut) instructionRefs() primitiveRefs        { return primitiveRefs{} }
func (Regenerate) instructionRefs() primitiveRefs      { return primitiveRefs{} }
func (BecomeCopy) instructionRefs() primitiveRefs      { return primitiveRefs{} }
func (p Amass) instructionRefs() primitiveRefs         { return quantityRefs(p.Amount) }
func (p Incubate) instructionRefs() primitiveRefs      { return quantityRefs(p.Amount) }
func (p EmpowerJace) instructionRefs() primitiveRefs   { return quantityRefs(p.Amount) }
func (p Renown) instructionRefs() primitiveRefs        { return quantityRefs(p.Amount) }
func (p Adapt) instructionRefs() primitiveRefs         { return quantityRefs(p.Amount) }
func (p Connive) instructionRefs() primitiveRefs       { return quantityRefs(p.Amount) }
func (BecomeSaddled) instructionRefs() primitiveRefs   { return primitiveRefs{} }
func (SkipStep) instructionRefs() primitiveRefs        { return primitiveRefs{} }
func (TakeExtraTurn) instructionRefs() primitiveRefs   { return primitiveRefs{} }
func (CreateEmblem) instructionRefs() primitiveRefs    { return primitiveRefs{} }
func (p Bolster) instructionRefs() primitiveRefs {
	refs := quantityRefs(p.Amount)
	refs.publishesLinked = p.PublishLinked
	return refs
}
func (p CreateDelayedTrigger) instructionRefs() primitiveRefs {
	if p.Trigger.DamageSourceObject.Exists {
		return objectReferenceRefs(p.Trigger.DamageSourceObject.Val)
	}
	if p.Trigger.CapturedAttackerObject.Exists {
		return objectReferenceRefs(p.Trigger.CapturedAttackerObject.Val)
	}
	if p.Trigger.CapturedDyingObject.Exists {
		return objectReferenceRefs(p.Trigger.CapturedDyingObject.Val)
	}
	if p.Trigger.CapturedObject.Exists {
		return objectReferenceRefs(p.Trigger.CapturedObject.Val)
	}
	return primitiveRefs{}
}
func (p CreateReflexiveTrigger) instructionRefs() primitiveRefs {
	if p.Trigger.X.Exists {
		return quantityRefs(p.Trigger.X.Val)
	}
	return primitiveRefs{}
}
func (p CreateReplacement) instructionRefs() primitiveRefs { return objectReferenceRefs(p.Object) }
func (p PreventDamage) instructionRefs() primitiveRefs     { return quantityRefs(p.Amount) }
func (p MoveCard) instructionRefs() primitiveRefs {
	refs := primitiveRefs{publishesLinked: p.PublishLinked, publishesResults: p.PublishDepartureCharacteristics.keys()}
	if p.Player.Kind() != PlayerReferenceNone {
		return mergePrimitiveRefs(refs, quantityRefs(p.Amount))
	}
	return mergePrimitiveRefs(refs, cardReferenceRefs(p.Card))
}
func (MoveCommander) instructionRefs() primitiveRefs    { return primitiveRefs{} }
func (ChooseNewTargets) instructionRefs() primitiveRefs { return primitiveRefs{} }
func (ChangeStackObjectController) instructionRefs() primitiveRefs {
	return primitiveRefs{}
}
func (p CopyStackObject) instructionRefs() primitiveRefs    { return quantityRefs(p.DynamicCount) }
func (p GroupSourceDamage) instructionRefs() primitiveRefs  { return quantityRefs(p.Amount) }
func (GroupSelfPowerDamage) instructionRefs() primitiveRefs { return primitiveRefs{} }
func (MassReturnFromGraveyard) instructionRefs() primitiveRefs {
	return primitiveRefs{}
}
func (MassReanimationExchange) instructionRefs() primitiveRefs {
	return primitiveRefs{}
}
func (AddExtraPhases) instructionRefs() primitiveRefs {
	return primitiveRefs{}
}
func (AddExtraUpkeepStep) instructionRefs() primitiveRefs {
	return primitiveRefs{}
}
func (RollDie) instructionRefs() primitiveRefs {
	return primitiveRefs{}
}
func (p GrantCastPermission) instructionRefs() primitiveRefs {
	return cardReferenceRefs(p.Card)
}
func (p GrantFlashbackUntilEndOfTurn) instructionRefs() primitiveRefs {
	return cardReferenceRefs(p.Card)
}
func (p ExileForPlay) instructionRefs() primitiveRefs {
	return cardReferenceRefs(p.Card)
}
func (p ExilePermanentForPlay) instructionRefs() primitiveRefs {
	return primitiveRefs{publishesLinked: p.LinkedKey}
}
func (PlayChosenExiledCard) instructionRefs() primitiveRefs { return primitiveRefs{} }
func (p HideawayExile) instructionRefs() primitiveRefs {
	return quantityRefs(p.Amount)
}
func (PlayHideawayCard) instructionRefs() primitiveRefs { return primitiveRefs{} }
func (p PutLinkedExiledCardsInLibrary) instructionRefs() primitiveRefs {
	if p.LinkedKey == "" {
		return primitiveRefs{}
	}
	return primitiveRefs{consumesLinked: []LinkedKey{p.LinkedKey}}
}

func (p Attach) instructionRefs() primitiveRefs {
	refs := mergePrimitiveRefs(objectReferenceRefs(p.Attachment), objectReferenceRefs(p.Target))
	refs.publishesLinked = p.PublishLinked
	return refs
}

func cardReferenceRefs(reference CardReference) primitiveRefs {
	if reference.Kind != CardReferenceLinked || reference.LinkID == "" {
		return primitiveRefs{}
	}
	return primitiveRefs{consumesLinked: []LinkedKey{LinkedKey(reference.LinkID)}}
}

func objectReferenceRefs(reference ObjectReference) primitiveRefs {
	if reference.Kind() != ObjectReferenceLinkedObject || reference.LinkID() == "" {
		return primitiveRefs{}
	}
	return primitiveRefs{consumesLinked: []LinkedKey{LinkedKey(reference.LinkID())}}
}

func quantityRefs(quantity Quantity) primitiveRefs {
	if !quantity.IsDynamic() {
		return primitiveRefs{}
	}
	dynamic := quantity.DynamicAmount().Val
	refs := objectReferenceRefs(dynamic.Object)
	switch dynamic.Kind {
	case DynamicAmountPreviousEffectResult, DynamicAmountPreviousEffectExcessDamage:
		if dynamic.ResultKey != "" {
			refs.consumesResults = append(refs.consumesResults, dynamic.ResultKey)
			if dynamic.Kind == DynamicAmountPreviousEffectResult && dynamic.Selection != nil {
				refs.consumesCardResults = append(refs.consumesCardResults, dynamic.ResultKey)
			}
		}
	case DynamicAmountChosenNumber:
		if dynamic.ResultKey != "" {
			refs.consumesChoices = append(refs.consumesChoices, ChoiceKey(dynamic.ResultKey))
		}
	case DynamicAmountReferencedCardsTotalManaValue:
		if dynamic.LinkedKey != "" {
			refs.consumesLinked = append(refs.consumesLinked, dynamic.LinkedKey)
		}
	case DynamicAmountMaxOf, DynamicAmountSumOf, DynamicAmountDifferenceOf:
		for i := range dynamic.Operands {
			refs = mergePrimitiveRefs(refs, quantityRefs(Dynamic(dynamic.Operands[i])))
		}
	default:
	}
	return refs
}

func mergePrimitiveRefs(left, right primitiveRefs) primitiveRefs {
	left.consumesResults = append(left.consumesResults, right.consumesResults...)
	left.consumesCardResults = append(left.consumesCardResults, right.consumesCardResults...)
	left.consumesChoices = append(left.consumesChoices, right.consumesChoices...)
	left.consumesLinked = append(left.consumesLinked, right.consumesLinked...)
	return left
}
