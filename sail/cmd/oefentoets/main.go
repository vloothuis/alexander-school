// Command oefentoets is rela-server met de oefentoets-UI. De vlaggen zijn
// die van rela-server, zoals -project, -port, -bind, -read-only en
// -allowed-origin. Zie sail/ONTWERP.md, hoofdstuk 6, voor hoe hij draait.
//
// De server start alleen met -read-only: leerlingen mogen niets aan het
// rela-project veranderen.
package main

import (
	"context"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/Sourcehaven-BV/rela/pkg/relaserver"

	"github.com/vloothuis/alexander-school/sail/ui"
)

func main() {
	if !alleenLezen(os.Args[1:]) {
		fmt.Fprintln(os.Stderr, "oefentoets: start met -read-only")
		os.Exit(2)
	}
	os.Exit(relaserver.Main(context.Background(), os.Args, relaserver.WithUI(ui.Builder())))
}

// alleenLezen meldt of args -read-only aanzetten. Zoals bij het pakket flag
// telt de laatste keer dat de vlag voorkomt; na "--" komen geen vlaggen meer.
func alleenLezen(args []string) bool {
	aan := false
	for _, a := range args {
		if a == "--" {
			break
		}
		naam, waarde, metWaarde := strings.Cut(strings.TrimPrefix(strings.TrimPrefix(a, "-"), "-"), "=")
		if !strings.HasPrefix(a, "-") || naam != "read-only" {
			continue
		}
		if !metWaarde {
			aan = true
			continue
		}
		b, err := strconv.ParseBool(waarde)
		aan = err == nil && b
	}
	return aan
}
