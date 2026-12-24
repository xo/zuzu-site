// Command sync copies the sources of the gallery from a checkout of zuzu
// into the folder examples of this repository, with the license of each
// source. The checkout must be at the tag that go.mod requires, so that the
// gallery shows the sources that the release of zuzu was tested with.
//
//	go run ./cmd/sync -zuzu ~/src/go/src/github.com/xo/zuzu
//
// It replaces the folder examples, and writes examples/SOURCE with the tag
// and the commit of the checkout. docs/CONTENT.md says when to run it.
package main

import (
	"bufio"
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

func main() {
	zuzu := flag.String("zuzu", "", "the folder of a checkout of github.com/xo/zuzu")
	out := flag.String("out", "examples", "the folder to write")
	flag.Parse()
	if err := run(*zuzu, *out); err != nil {
		fmt.Fprintln(os.Stderr, "sync:", err)
		os.Exit(1)
	}
}

// run copies the sources from the checkout in dir to the folder out.
func run(dir, out string) error {
	if dir == "" {
		return errors.New("-zuzu is required")
	}
	if _, err := os.Stat(filepath.Join(dir, "test", "testdata", "corpus", "inventory.tsv")); err != nil {
		return fmt.Errorf("%s is not a checkout of zuzu: %w", dir, err)
	}
	if err := os.RemoveAll(out); err != nil {
		return err
	}
	corpus := filepath.Join(dir, "test", "testdata", "corpus")
	first, err := firstTarget(filepath.Join(corpus, "inventory.tsv"))
	if err != nil {
		return err
	}
	n := 0
	// The specs of Vega, Vega-Lite and Deneb that the inventory puts in the
	// first target: they bind no event, and the corpus holds their data.
	for _, folder := range []string{"vega", "vegalite", "deneb"} {
		entries, err := os.ReadDir(filepath.Join(corpus, folder))
		if err != nil {
			return err
		}
		for _, e := range entries {
			name := e.Name()
			rel := folder + "/" + name
			isSpec := strings.HasSuffix(name, ".vg.json") || strings.HasSuffix(name, ".vl.json")
			if isSpec && !first[rel] {
				continue
			}
			if isSpec {
				n++
			}
			if err := copyFile(filepath.Join(corpus, rel), filepath.Join(out, rel)); err != nil {
				return err
			}
		}
	}
	if err := copyDir(filepath.Join(corpus, "data"), filepath.Join(out, "data")); err != nil {
		return err
	}
	// The fixtures of DOT and of Mermaid are the tests of zuzu, under its
	// license.
	license := filepath.Join(dir, "LICENSE")
	dots, err := filepath.Glob(filepath.Join(dir, "test", "testdata", "diagrams", "dot", "*.dot"))
	if err != nil {
		return err
	}
	for _, p := range dots {
		n++
		if err := copyFile(p, filepath.Join(out, "dot", filepath.Base(p))); err != nil {
			return err
		}
	}
	if err := copyFile(license, filepath.Join(out, "dot", "LICENSE")); err != nil {
		return err
	}
	fixtures, err := filepath.Glob(filepath.Join(dir, "test", "testdata", "diagrams", "mermaid", "*.mmd"))
	if err != nil {
		return err
	}
	for _, p := range fixtures {
		n++
		if err := copyFile(p, filepath.Join(out, "mermaid", "fixtures", filepath.Base(p))); err != nil {
			return err
		}
	}
	kinds, err := filepath.Glob(filepath.Join(dir, "graph", "mermaid", "testdata", "*", "*.mmd"))
	if err != nil {
		return err
	}
	for _, p := range kinds {
		n++
		kind := filepath.Base(filepath.Dir(p))
		if err := copyFile(p, filepath.Join(out, "mermaid", kind, filepath.Base(p))); err != nil {
			return err
		}
	}
	if err := copyFile(license, filepath.Join(out, "mermaid", "LICENSE")); err != nil {
		return err
	}
	src, err := describe(dir)
	if err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(out, "SOURCE"), []byte(src), 0o644); err != nil {
		return err
	}
	fmt.Printf("copied %d sources from zuzu %s", n, src)
	return nil
}

// firstTarget reads the inventory of the corpus, and returns the specs that
// it puts in the first target.
func firstTarget(path string) (map[string]bool, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	first := map[string]bool{}
	sc := bufio.NewScanner(f)
	for n := 0; sc.Scan(); n++ {
		cols := strings.Split(sc.Text(), "\t")
		if n == 0 || len(cols) < 8 {
			continue
		}
		if cols[7] == "yes" {
			first[cols[0]] = true
		}
	}
	if err := sc.Err(); err != nil {
		return nil, fmt.Errorf("reading the inventory: %w", err)
	}
	return first, nil
}

// describe returns the tag and the commit of the checkout in dir, one to a
// line.
func describe(dir string) (string, error) {
	// The modules of zuzu in folders, such as elk, have tags of their own on
	// the same commit, so only a tag that starts with v counts.
	tag, err := exec.Command("git", "-C", dir, "describe", "--tags", "--always", "--match", "v*").Output()
	if err != nil {
		return "", fmt.Errorf("git describe: %w", err)
	}
	commit, err := exec.Command("git", "-C", dir, "rev-parse", "HEAD").Output()
	if err != nil {
		return "", fmt.Errorf("git rev-parse: %w", err)
	}
	return "tag " + strings.TrimSpace(string(tag)) + "\ncommit " + strings.TrimSpace(string(commit)) + "\n", nil
}

// copyDir copies the files of the folder src to the folder dst.
func copyDir(src, dst string) error {
	return filepath.WalkDir(src, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		rel, err := filepath.Rel(src, p)
		if err != nil {
			return err
		}
		return copyFile(p, filepath.Join(dst, rel))
	})
}

// copyFile copies the file src to dst, and makes the folder of dst.
func copyFile(src, dst string) error {
	b, err := os.ReadFile(src)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	return os.WriteFile(dst, b, 0o644)
}
