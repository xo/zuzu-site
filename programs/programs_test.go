// Package programs holds the Go programs of the guides, one folder each.
// Each program writes images to the folder it runs in. The test runs each
// program and checks that it writes the images of its folder, byte for
// byte. The pages show those images, through the directive ::program
// (docs/CONTENT.md).
//
// Run the test with -update to write the images again after a change to a
// program or to the version of zuzu:
//
//	go test ./programs/ -update
//
// The bytes of a PNG are the same on every machine of one architecture
// (zuzu D41). The images are those of amd64, which CI runs.
package programs

import (
	"bytes"
	"flag"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"testing"
)

var update = flag.Bool("update", false, "write the images of each program again")

func TestTheProgramsWriteTheirImages(t *testing.T) {
	if runtime.GOARCH != "amd64" && !*update {
		t.Skip("the images are those of amd64")
	}
	dirs, err := filepath.Glob("*/main.go")
	if err != nil {
		t.Fatal(err)
	}
	if len(dirs) == 0 {
		t.Fatal("no program")
	}
	for _, main := range dirs {
		name := filepath.Dir(main)
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			bin := filepath.Join(t.TempDir(), name)
			build := exec.Command("go", "build", "-o", bin, "./"+name)
			if out, err := build.CombinedOutput(); err != nil {
				t.Fatalf("go build: %v\n%s", err, out)
			}
			work := t.TempDir()
			run := exec.Command(bin)
			run.Dir = work
			if out, err := run.CombinedOutput(); err != nil || len(out) > 0 {
				t.Fatalf("the program failed or printed a report: %v\n%s", err, out)
			}
			got, err := os.ReadDir(work)
			if err != nil {
				t.Fatal(err)
			}
			if len(got) == 0 {
				t.Fatal("the program wrote no file")
			}
			var names []string
			for _, e := range got {
				names = append(names, e.Name())
				b, err := os.ReadFile(filepath.Join(work, e.Name()))
				if err != nil {
					t.Fatal(err)
				}
				want := filepath.Join(name, e.Name())
				if *update {
					if err := os.WriteFile(want, b, 0o644); err != nil {
						t.Fatal(err)
					}
					continue
				}
				w, err := os.ReadFile(want)
				if err != nil {
					t.Fatalf("%v. Run go test ./programs/ -update", err)
				}
				if !bytes.Equal(b, w) {
					t.Errorf("%s differs from what the program writes. Run go test ./programs/ -update", want)
				}
			}
			kept, err := filepath.Glob(filepath.Join(name, "*.[ps][nv]g"))
			if err != nil {
				t.Fatal(err)
			}
			for _, k := range kept {
				if !slices.Contains(names, filepath.Base(k)) {
					t.Errorf("%s is not written by the program. Delete it", k)
				}
			}
		})
	}
}
