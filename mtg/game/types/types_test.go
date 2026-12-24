package types

import (
	"slices"
	"strings"
	"testing"
)

func TestKnownSubtypeForTypeIncludesComprehensiveRulesFamilies(t *testing.T) {
	tests := []struct {
		name     string
		cardType Card
		subtype  Sub
	}{
		{name: "artifact", cardType: Artifact, subtype: Blood},
		{name: "enchantment", cardType: Enchantment, subtype: Room},
		{name: "land", cardType: Land, subtype: PowerPlant},
		{name: "planeswalker", cardType: Planeswalker, subtype: Chandra},
		{name: "instant spell", cardType: Instant, subtype: Omen},
		{name: "sorcery spell", cardType: Sorcery, subtype: Lesson},
		{name: "creature", cardType: Creature, subtype: TimeLord},
		{name: "kindred creature", cardType: Kindred, subtype: TimeLord},
		{name: "plane", cardType: Plane, subtype: BolassMeditationRealm},
		{name: "dungeon", cardType: Dungeon, subtype: Undercity},
		{name: "battle", cardType: Battle, subtype: Siege},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if !KnownSubtypeForType(tt.cardType, tt.subtype) {
				t.Fatalf("KnownSubtypeForType(%v, %v) = false, want true", tt.cardType, tt.subtype)
			}
		})
	}
}

func TestNonCreatureSubtypeFamilyCountsMatchComprehensiveRules20260417(t *testing.T) {
	tests := []struct {
		cardType Card
		want     int
	}{
		{cardType: Artifact, want: 21},
		{cardType: Enchantment, want: 12},
		{cardType: Land, want: 17},
		{cardType: Planeswalker, want: 80},
		{cardType: Instant, want: 5},
		{cardType: Sorcery, want: 5},
		{cardType: Plane, want: 82},
		{cardType: Dungeon, want: 1},
		{cardType: Battle, want: 1},
	}

	for _, tt := range tests {
		t.Run(string(tt.cardType), func(t *testing.T) {
			if got := len(subtypesByType[tt.cardType]); got != tt.want {
				t.Fatalf("%v subtype count = %d, want %d", tt.cardType, got, tt.want)
			}
		})
	}
}

func TestCreatureSubtypeFamiliesMatchComprehensiveRules20261106(t *testing.T) {
	// CR 205.3m, https://media.wizards.com/2026/downloads/MagicCompRules%2020261106.txt.
	const list = `Time Lord, Advisor, Aenar, Aetherborn, Alien, Ally, Andorian, Android, Angel, Antelope, Ape, Archer,
Archon, Armadillo, Army, Artificer, Assassin, Assembly-Worker, Astartes, Atog, Aurochs, Avatar,
Azra, Badger, Bajoran, Balloon, Barbarian, Bard, Basilisk, Bat, Bear, Beast, Beaver, Beeble,
Beholder, Berserker, Betazoid, Bird, Bison, Blinkmoth, Boar, Bolian, Borg, Brikar, Bringer,
Brushwagg, Caitian, Camarid, Camel, Capybara, Cardassian, Caribou, Carrier, Cat, Centaur, Child,
Chimera, Citizen, Cleric, Clown, Cockatrice, Construct, Coward, Coyote, Crab, Crocodile, C’tan,
Custodes, Cyberman, Cyclops, Dalek, Dauthi, Demigod, Demon, Denobulan, Deserter, Detective, Devil,
Dinosaur, Djinn, Doctor, Dog, Dragon, Drake, Dreadnought, Drix, Drone, Druid, Dryad, Dwarf, Echidna,
Edosian, Efreet, Egg, El-Aurian, Elder, Eldrazi, Elemental, Elephant, Elf, Elk, Employee, Eternal,
Excalbian, Eye, Faerie, Ferengi, Ferret, Fish, Flagbearer, Fox, Fractal, Frog, Fungus, Gamer, Gamma,
Gargoyle, Germ, Giant, Giraffe, Gith, Glimmer, Gnoll, Gnome, Goat, Goblin, God, Golem, Gorgon, Gorn,
Graveborn, Gremlin, Griffin, Guest, Hag, Halfling, Hamster, Harpy, Hedgehog, Hellion, Hero, Hippo,
Hippogriff, Hirogen, Homarid, Homunculus, Horror, Horse, Human, Hydra, Hyena, Illusion, Illyrian,
Imp, Incarnation, Inhuman, Inkling, Inquisitor, Insect, Jackal, Jellyfish, Jem’Hadar, Juggernaut,
Kangaroo, Kavu, Kelpien, Kirin, Kithkin, Klingon, Knight, Kobold, Kor, Kraken, Kree, Kwejian, Llama,
Lamia, Lammasu, Lanthanite, Leech, Lemur, Leviathan, Lhurgoyf, Licid, Lizard, Lobster, Manticore,
Masticore, Medusan, Melkotian, Mercenary, Merfolk, Metathran, Minion, Minotaur, Mite, Mole, Monger,
Mongoose, Monk, Monkey, Moogle, Moonfolk, Mount, Mouse, Mutant, Myr, Mystic, Na’kuhl, Nautilus,
Necron, Nephilim, Nightmare, Nightstalker, Ninja, Noble, Noggle, Nomad, Nymph, Ocampa, Octopus,
Officer, Ogre, Ooze, Orb, Orc, Orgg, Orion, Otter, Ouphe, Ox, Oyster, Pangolin, Peasant, Pegasus,
Pentavite, Performer, Pest, Phelddagrif, Phoenix, Phyrexian, Pilot, Pincher, Pirate, Plant,
Platypus, Porcupine, Possum, Praetor, Primarch, Prism, Processor, Q, Qu, Rabbit, Raccoon, Ranger,
Rat, Rebel, Reflection, Rhino, Rigger, Robot, Rogue, Romulan, Sable, Salamander, Samurai, Sand,
Saproling, Satyr, Scarecrow, Scientist, Scion, Scorpion, Scout, Sculpture, Seal, Serf, Serpent,
Servo, Shade, Shaman, Shapeshifter, Shark, Sheep, Shi’ar, Siren, Skeleton, Skrull, Skunk, Slith,
Sliver, Sloth, Slug, Snail, Snake, Soldier, Soltari, Sorcerer, Spawn, Specter, Spellshaper, Sphinx,
Spider, Spike, Spirit, Splinter, Sponge, Spy, Squid, Squirrel, Starfish, Surrakar, Survivor,
Symbiote, Synth, Talaxian, Talosian, Tamarian, Tellarite, Tentacle, Tetravite, Thalakos, Tholian,
Thopter, Thrull, Tiefling, Tosk, Toy, Treefolk, Tribble, Trill, Trilobite, Triskelavite, Troll,
Turtle, Tyranid, Unicorn, Utrom, Vampire, Varmint, Vau-N’Akat, Vedalken, Villain, Volver, Vorta,
Vulcan, Wall, Walrus, Warlock, Warrior, Weasel, Weird, Werewolf, Whale, Wizard, Wolf, Wolverine,
Wombat, Worm, Wraith, Wurm, Xindi, Yeti, Zombie, Zubera`
	for _, family := range []Card{Creature, Kindred} {
		t.Run(string(family), func(t *testing.T) {
			got := SubtypesForType(family)
			if len(got) != 367 {
				t.Errorf("SubtypesForType(%v) has %d entries, want 367", family, len(got))
			}
			for name := range strings.SplitSeq(list, ",") {
				subtype := Sub(strings.TrimSpace(name))
				if _, ok := slices.BinarySearch(got, subtype); !ok {
					t.Errorf("SubtypesForType(%v) does not enumerate %q in lexical order", family, subtype)
				}
				if !KnownSubtypeForType(family, subtype) {
					t.Errorf("KnownSubtypeForType(%v, %q) = false, want true", family, subtype)
				}
			}
		})
	}
}

func TestKnownSubtypeForTypeSeparatesSpacecraftFamilies(t *testing.T) {
	if ArtifactSpacecraft != PlanarSpacecraft {
		t.Fatal("Spacecraft subtype identifiers should preserve the same printed subtype value")
	}
	if !KnownSubtypeForType(Artifact, ArtifactSpacecraft) {
		t.Fatal("artifact Spacecraft subtype was not known for artifacts")
	}
	if !KnownSubtypeForType(Plane, PlanarSpacecraft) {
		t.Fatal("planar Spacecraft subtype was not known for planes")
	}
}
