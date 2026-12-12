// Command oefentoets is rela-server met de oefentoets-UI. De vlaggen zijn
// die van rela-server, zoals -project, -port, -bind, -read-only en
// -allowed-origin. Zie sail/ONTWERP.md, hoofdstuk 6, voor hoe hij draait.
package main

import (
	"context"
	"os"

	"github.com/Sourcehaven-BV/rela/pkg/relaserver"

	"github.com/vloothuis/alexander-school/sail/ui"
)

func main() {
	os.Exit(relaserver.Main(context.Background(), os.Args, relaserver.WithUI(ui.Builder())))
}
