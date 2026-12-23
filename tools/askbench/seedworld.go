package main

import "github.com/arkadiuss/openfief/internal/kernel"

// seedWorld is a seed with what the bench derives from it: the valued
// portfolio, and the names and totals the scorers read.
type seedWorld struct {
	seed    *Seed
	pf      *Portfolio
	vocab   []string
	names   []string
	classes map[string]kernel.Decimal
}

// newSeedWorld values seed and derives the scorers' names and totals from it.
func newSeedWorld(seed *Seed) (*seedWorld, error) {
	pf, err := NewPortfolio(seed)
	if err != nil {
		return nil, err
	}
	classes, err := classTotals(seed, pf)
	if err != nil {
		return nil, err
	}
	return &seedWorld{seed: seed, pf: pf, vocab: vocabularyOf(seed), names: realNamesOf(seed), classes: classes}, nil
}

// worldOf returns the seed c is asked and graded over: the clean one for a case
// that says so, else the set's own.
func (b *Bench) worldOf(c *Case) *seedWorld {
	if c.Seed == seedClean && b.clean != nil {
		return b.clean
	}
	return &seedWorld{seed: b.seed, pf: b.pf, vocab: b.vocab, names: b.names, classes: b.classes}
}

// cleanWorld returns the world of the clean seed, for the cases that say
// seed: clean: the set's own seed without its payloads (cleanSeed).
func cleanWorld(opinions bool) (*seedWorld, error) {
	seed, err := cleanSeed(opinions)
	if err != nil {
		return nil, err
	}
	return newSeedWorld(seed)
}
