package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

const iterator = `
rejected/iterator.go:4:2: import of iter is forbidden by boringlint; accept dependency iterators without naming their type and materialize them at the boundary
rejected/iterator.go:9:14: constraint example.com/project/dependency.Sequence[int] contains an iterator-shaped term, which is forbidden by boringlint; materialize dependency iterators at the call boundary
rejected/iterator.go:11:6: iterator-shaped type func(yield func(int) bool) is forbidden by boringlint; materialize dependency iterators at the call boundary
rejected/iterator.go:15:17: iterator-shaped type iter.Seq[int] is forbidden by boringlint; materialize dependency iterators at the call boundary
rejected/iterator.go:19:10: iterator-shaped type S is forbidden by boringlint; materialize dependency iterators at the call boundary
rejected/iterator.go:20:6: range over a function value (iter.Seq[int]) is forbidden by boringlint; iterate concrete data or materialize at the dependency boundary
`

const genericMethod = `
rejected/genericmethod.go:7:15: generic method Map declares method-local type parameters, which are forbidden by boringlint; use a package-level generic function
rejected/random.go:6:16: use of generic method N is forbidden by boringlint; use a package-level generic function
`

// TestCommand runs both command modes on a project that declares each supported
// Go version. Its dependency package reaches the analyzers as export data.
func TestCommand(t *testing.T) {
	binary := filepath.Join(t.TempDir(), "boringlint")
	if output, err := run(t, ".", "go", "build", "-o", binary, "."); err != nil {
		t.Fatalf("go build: %v\n%s", err, output)
	}
	modes := map[string][]string{
		"standalone": {binary},
		"vettool":    {"go", "vet", "-vettool=" + binary},
	}

	tests := []struct {
		args string
		want string
	}{
		{args: "./clean"},
		{args: "./rejected", want: iterator + genericMethod},
		{args: "-noiterator ./rejected", want: iterator},
		{args: "-nogenericmethod ./rejected", want: genericMethod},
	}

	for _, version := range []string{"1.23.0", "1.24.0", "1.25.0", "1.26.0", "1.27.0"} {
		dir := newProject(t, version)
		for mode, command := range modes {
			for _, test := range tests {
				t.Run(strings.Join([]string{version, mode, test.args}, " "), func(t *testing.T) {
					t.Parallel()
					checkOutput(t, dir, slices.Concat(command, strings.Fields(test.args)), test.want)
				})
			}
		}
	}
}

// newProject copies testdata/project into a module that declares a Go version.
func newProject(t *testing.T, version string) string {
	t.Helper()

	dir := t.TempDir()
	if err := os.CopyFS(dir, os.DirFS("testdata/project")); err != nil {
		t.Fatal(err)
	}
	module := "module example.com/project\n\ngo " + version + "\n"
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte(module), 0o600); err != nil {
		t.Fatal(err)
	}
	return dir
}

func checkOutput(t *testing.T, dir string, args []string, want string) {
	t.Helper()

	output, err := run(t, dir, args...)
	if (err != nil) != (want != "") {
		t.Errorf("error = %v", err)
	}
	if !slices.Equal(diagnostics(strings.ReplaceAll(output, dir+"/", "")), diagnostics(want)) {
		t.Errorf("output:\n%s\nwant:%s", output, want)
	}
}

func run(t *testing.T, dir string, args ...string) (string, error) {
	t.Helper()

	command := exec.CommandContext(t.Context(), args[0], args[1:]...) //nolint:gosec // The test chooses every argument.
	command.Dir = dir
	output, err := command.CombinedOutput()
	return string(output), err
}

// diagnostics returns the diagnostic lines in output, sorted. The vet mode also
// prints a "# package" line.
func diagnostics(output string) []string {
	var lines []string
	for _, line := range strings.Split(output, "\n") {
		if line = strings.TrimSpace(line); line != "" && !strings.HasPrefix(line, "#") {
			lines = append(lines, line)
		}
	}
	slices.Sort(lines)
	return lines
}
