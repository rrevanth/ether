package stremio

import (
	"testing"

	"github.com/braedonsaunders/ether/internal/core"
)

// A file numbered by the catalogue is that special only beside its title.
func TestJinxCatalogueNumberedSpecialNeedsTitle(t *testing.T) {
	req := core.SearchRequest{Type: core.TypeEpisode, Title: "Demon Slayer: Kimetsu no Yaiba", Season: 0, Episode: 5,
		EpisodeTitle: "Junior High and High School!! Kimetsu Academy Story: Valentine Edition #2"}
	titled := "Demon Slayer - Kimetsu no Yaiba - S00E05 - Demon Slayer Academy - Valentine Chapter 2"
	if _, keep := specialRelease(core.Release{Name: titled}, req, "", titled, 4, false); !keep {
		t.Errorf("%q dropped", titled)
	}
	bare := "Demon.Slayer.Kimetsu.no.Yaiba.S00E05.1080p.mkv"
	if _, keep := specialRelease(core.Release{Name: bare}, req, "", bare, 4, false); keep {
		t.Errorf("%q kept without the special's title", bare)
	}
}
