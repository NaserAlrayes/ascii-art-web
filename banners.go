package main

import "fmt"

// bannerFiles maps the banner name used by the web form to its file on disk.
var bannerFiles = map[string]string{
	"standard":   "standard.txt",
	"shadow":     "shadow.txt",
	"thinkertoy": "thinkertoy.txt",
}

// banners holds every banner's lines, keyed by name, loaded once at startup
// so a request never has to touch the filesystem.
var banners = map[string][]string{}

// loadBanners reads every file listed in bannerFiles into memory.
// It fails fast at startup if a banner file is missing or malformed,
// rather than surfacing that as a per-request error later.
func loadBanners() error {
	for name, path := range bannerFiles {
		lines, err := loadBanner(path)
		if err != nil {
			return fmt.Errorf("loading banner %q: %w", name, err)
		}
		banners[name] = lines
	}
	return nil
}
