package gallery

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/xo/zuzu"
)

// collect returns the examples of the repository.
func collect(t *testing.T) []Example {
	t.Helper()
	root := filepath.Join("..", "..")
	all, err := Collect(filepath.Join(root, "examples"), filepath.Join(root, "showcase"))
	if err != nil {
		t.Fatal(err)
	}
	return all
}

// TestEveryPageOpensWithItsHighlights checks that the examples of each table
// come first on their page, in the order of the table.
func TestEveryPageOpensWithItsHighlights(t *testing.T) {
	pages := map[string][]Example{}
	for _, ex := range collect(t) {
		pages[ex.Front] = append(pages[ex.Front], ex)
	}
	for front, picks := range highlights {
		for i, p := range picks {
			ex := pages[front][i]
			if ex.Slug != p.slug || ex.Group != Highlights {
				t.Errorf("%s: example %d is %s in %q, want the highlight %s", front, i, ex.Slug, ex.Group, p.slug)
			}
		}
	}
}

// TestEveryExampleHasAGroup checks that the tables of Vega and of Graphviz
// name every example, and that they name no example that does not exist.
func TestEveryExampleHasAGroup(t *testing.T) {
	seen := map[string]int{}
	for _, ex := range collect(t) {
		if ex.Front != "vega" && ex.Front != "graphviz" {
			continue
		}
		seen[ex.Front]++
		if ex.Group == more {
			t.Errorf("%s/%s is in no group of groups.go", ex.Front, ex.Slug)
		}
	}
	for front, groups := range map[string][]slugGroup{"vega": vegaGroups, "graphviz": graphvizGroups} {
		named := len(highlights[front])
		for _, g := range groups {
			named += len(g.slugs)
		}
		if named != seen[front] {
			t.Errorf("groups.go names %d examples of %s, and the gallery holds %d", named, front, seen[front])
		}
	}
}

// TestTheShowcaseDrawsWithNoIssue checks that zuzu finds the language of
// each source of the showcase, and reads all of it.
func TestTheShowcaseDrawsWithNoIssue(t *testing.T) {
	n := 0
	for _, ex := range collect(t) {
		if filepath.Dir(filepath.Dir(SourcePath(ex.File))) != "showcase" {
			continue
		}
		n++
		t.Run(ex.Slug, func(t *testing.T) {
			src, err := os.ReadFile(filepath.Join("..", "..", SourcePath(ex.File)))
			if err != nil {
				t.Fatal(err)
			}
			_, report, err := zuzu.Parse(src)
			if err != nil {
				t.Fatal(err)
			}
			for _, issue := range report {
				t.Error(issue)
			}
		})
	}
	if n == 0 {
		t.Fatal("the showcase holds no example")
	}
}

func TestTitleOf(t *testing.T) {
	for in, want := range map[string]string{
		"07-rankdir-lr":                "Rankdir LR",
		"bar_1d_step_config":           "Bar 1D step config",
		"layer_line_co2_concentration": "Layer line CO2 concentration",
		"42":                           "42",
	} {
		if got := titleOf(in); got != want {
			t.Errorf("titleOf(%q) = %q, want %q", in, got, want)
		}
	}
}
