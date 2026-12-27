// Command genicon writes the AppLoad launcher icon: the app's logo,
// assets/app-icon.png, scaled to AppLoad's size; build.ps1 runs it.
package main

import (
	"os"

	"remarkablepro-common/infrastructure/genicon"
	"remarkablepro-common/ui/screens"

	"chronarium"
)

func main() {
	os.Exit(genicon.Run(os.Args[1:], genicon.FromLogo(chronarium.Logo, screens.IconSize), os.Stderr))
}
