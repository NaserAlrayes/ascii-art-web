package functions

import "fmt"

// bannerFiles maps the banner name used by the web form to its file on disk.
var bannerFiles = map[string]string{
	"standard":   "art/standard.txt",
	"shadow":     "art/shadow.txt",
	"thinkertoy": "art/thinkertoy.txt",
}

// Banners holds every banner's lines, keyed by name, loaded once at startup
// so a request never has to touch the filesystem.
var Banners = map[string][]string{}

// LoadBanners reads every file listed in bannerFiles into memory.
// It fails fast at startup if a banner file is missing or malformed,
// rather than surfacing that as a per-request error later.
func LoadBanners() error {
	for name, path := range bannerFiles {
		lines, err := loadBanner(path)
		if err != nil {
			return fmt.Errorf("loading banner %q: %w", name, err)
		}
		Banners[name] = lines
	}
	return nil
}
