package functions

import "fmt"

// bannerFiles maps the banner name used by the web form to its file on disk.
var bannerFiles = map[string]string{
	"standard":   "art/standard.txt",
	"shadow":     "art/shadow.txt",
	"thinkertoy": "art/thinkertoy.txt",
}

// Banners holds every banner's lines
var Banners = map[string][]string{}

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
