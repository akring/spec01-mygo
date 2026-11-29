package theme

import (
	"embed"
	"log"
	"sync"

	"github.com/egoist/mygo/ui"
)

// IBM Plex Mono, under the SIL Open Font License 1.1 (fonts/OFL.txt), in
// the four weights the kit uses: 200, 300, 400 and 500.
//
//go:embed fonts/*.ttf
var fonts embed.FS

var registerOnce sync.Once

// RegisterFonts adds IBM Plex Mono to the app under Family. NewConfig calls
// it; calling it again does nothing.
func RegisterFonts() {
	registerOnce.Do(func() {
		files, err := fonts.ReadDir("fonts")
		if err != nil {
			log.Printf("spec01: read fonts: %v", err)
			return
		}
		for _, f := range files {
			data, err := fonts.ReadFile("fonts/" + f.Name())
			if err == nil {
				err = ui.RegisterFont(data, Family)
			}
			if err != nil {
				log.Printf("spec01: register %s: %v", f.Name(), err)
			}
		}
	})
}
