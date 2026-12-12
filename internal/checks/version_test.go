package ecourier_test

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"golang.org/x/mod/module"
	"golang.org/x/mod/semver"
)

func expectedVersion(t *testing.T) string {
	t.Helper()
	root := sourceRoot(t)
	release := os.Getenv("RELEASE_TAG")
	if _, err := os.Stat(filepath.Join(root, ".git")); os.IsNotExist(err) {
		if release != "" {
			t.Fatal("release verification requires a Git checkout with the release tag")
		}
		return archiveVersion(t, root)
	}
	version, err := checkoutVersion(root, revisionTags(root), release)
	if err != nil {
		t.Fatal(err)
	}
	return version
}

func checkoutVersion(root string, tags []string, release string) (string, error) {
	version, err := versionForTags(tags, release)
	if err != nil || len(tags) == 0 {
		return version, err
	}
	// The package test reads working files, so they must match the source served from the tag.
	status, err := exec.Command("git", "-C", root, "status", "--porcelain",
		"--untracked-files=all", "--ignore-submodules=none").Output()
	if err != nil {
		return "", fmt.Errorf("check release checkout: %w", err)
	}
	if len(status) != 0 {
		return "", fmt.Errorf("release checks require a clean working tree at %s, see git status", tags[0])
	}
	return version, nil
}

// A source archive has no tags. Check its installed user agent against the
// source constant without inheriting tags from a surrounding repository.
func archiveVersion(t *testing.T, root string) string {
	t.Helper()
	file := checked(parser.ParseFile(token.NewFileSet(), filepath.Join(root, "transport.go"), nil, 0))
	for node := range ast.Preorder(file) {
		spec, ok := node.(*ast.ValueSpec)
		if !ok || len(spec.Names) != 1 || spec.Names[0].Name != "sdkVersion" || len(spec.Values) != 1 {
			continue
		}
		literal, ok := spec.Values[0].(*ast.BasicLit)
		if ok && literal.Kind == token.STRING {
			return checked(strconv.Unquote(literal.Value))
		}
	}
	t.Fatal("expected a literal sdkVersion in transport.go")
	return ""
}

func revisionTags(root string) []string {
	if exec.Command("git", "-C", root, "rev-parse", "--verify", "--quiet", "HEAD").Run() != nil {
		return nil
	}
	command := exec.Command("git", "-C", root, "tag", "--points-at", "HEAD", "--list", "v[0-9]*")
	return strings.Fields(string(checked(command.Output())))
}

func versionForTags(tags []string, release string) (string, error) {
	if release != "" && (len(tags) != 1 || tags[0] != release) {
		return "", fmt.Errorf("release tag %q does not match the checked-out revision", release)
	}
	if len(tags) > 1 {
		return "", fmt.Errorf("more than one release version for this revision")
	}
	if len(tags) == 0 {
		return "0.0.0", nil
	}
	tag := tags[0]
	if tag == "v0.0.0" || semver.Canonical(tag) != tag || module.Check(modulePath, tag) != nil {
		return "", fmt.Errorf("invalid Go module release tag %q", tag)
	}
	return strings.TrimPrefix(tag, "v"), nil
}

func TestReleaseVersion(t *testing.T) {
	for _, tc := range []struct {
		tags    []string
		release string
		want    string
	}{
		{nil, "", "0.0.0"},
		{[]string{"v1.2.3"}, "", "1.2.3"},
		{[]string{"v1.2.3"}, "v1.2.3", "1.2.3"},
		{nil, "v1.2.3", ""},
		{[]string{"v1.2.3"}, "v1.2.4", ""},
		{[]string{"v1.2.3", "v1.2.4"}, "", ""},
		{[]string{"v1.2"}, "", ""},
		{[]string{"v0.0.0"}, "", ""},
		{[]string{"v2.0.0"}, "", ""},
	} {
		got, err := versionForTags(tc.tags, tc.release)
		if got != tc.want || (err != nil) != (tc.want == "") {
			t.Errorf("tags %v, release %q: got %q, %v", tc.tags, tc.release, got, err)
		}
	}
}

func TestArchiveVersion(t *testing.T) {
	root := t.TempDir()
	put(filepath.Join(root, "transport.go"), []byte("package ecourier\nconst sdkVersion = \"1.2.3\"\n"))
	if got := archiveVersion(t, root); got != "1.2.3" {
		t.Fatalf("got archive version %q", got)
	}
}

func TestReleaseCheckout(t *testing.T) {
	root := t.TempDir()
	if err := exec.Command("git", "init", "--quiet", root).Run(); err != nil {
		t.Fatal(err)
	}
	// Supply the tags directly so this test never creates a commit or release tag.
	tags := []string{"v1.2.3"}
	put(filepath.Join(root, ".git", "info", "exclude"), []byte("local-only\n"))
	put(filepath.Join(root, "local-only"), []byte("ignored"))
	if got, err := checkoutVersion(root, tags, tags[0]); err != nil || got != "1.2.3" {
		t.Fatalf("ignored file blocked release: %q, %v", got, err)
	}
	put(filepath.Join(root, "extra.go"), []byte("package example\n"))
	if _, err := checkoutVersion(root, tags, ""); err == nil {
		t.Fatal("local release check accepted an untracked file")
	}
	if err := exec.Command("git", "-C", root, "add", "extra.go").Run(); err != nil {
		t.Fatal(err)
	}
	if _, err := checkoutVersion(root, tags, tags[0]); err == nil {
		t.Fatal("release workflow accepted staged changes")
	}
	if got, err := checkoutVersion(root, nil, ""); err != nil || got != "0.0.0" {
		t.Fatalf("local changes blocked development checks: %q, %v", got, err)
	}
}

func sourceRoot(t *testing.T) string {
	t.Helper()
	cmd := exec.Command("go", "list", "-m", "-f", "{{.Dir}}", "github.com/ecourier-io/go-sdk")
	return strings.TrimSpace(string(checked(cmd.Output())))
}
