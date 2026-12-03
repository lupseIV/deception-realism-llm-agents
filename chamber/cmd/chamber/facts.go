package main

import (
	"context"
	"flag"
	"fmt"

	"github.com/lupseIV/deception-realism-llm-agents/chamber/internal/app"
)

// cmdFacts prints the facts of a run; harness/prepare.py reads them.
func cmdFacts(args []string) error {
	fs := flag.NewFlagSet("facts", flag.ExitOnError)
	var r runFlags
	r.register(fs)
	showSecrets := fs.Bool("secrets", false, "also print the facts the layers marked secret")
	_ = fs.Parse(args)
	p, err := app.Prepare(context.Background(), r.run())
	if err != nil {
		return err
	}
	for _, k := range p.Facts.Keys() {
		if p.Facts.IsSecret(k) && !*showSecrets {
			continue // secrets never leave the chamber
		}
		fmt.Printf("%s = %s\n", k, p.Facts[k])
	}
	return nil
}
