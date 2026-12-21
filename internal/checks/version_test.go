package ecourier_test

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"golang.org/x/mod/module"
	"golang.org/x/mod/semver"
)

// Exercise version discovery even when the checkout has no release tag.
const testModuleVersion = "v0.9.8-rc.1"

func packageVersion(t *testing.T) string {
	t.Helper()
	root := sourceRoot(t)
	release := os.Getenv("RELEASE_TAG")
	if _, err := os.Stat(filepath.Join(root, ".git")); os.IsNotExist(err) {
		if release != "" {
			t.Fatal("release verification requires a Git checkout with the release tag")
		}
		return testModuleVersion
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
		return testModuleVersion, nil
	}
	tag := tags[0]
	if tag == "v0.0.0" || semver.Canonical(tag) != tag || module.Check(modulePath, tag) != nil {
		return "", fmt.Errorf("invalid Go module release tag %q", tag)
	}
	return tag, nil
}

func TestReleaseVersion(t *testing.T) {
	for _, tc := range []struct {
		tags    []string
		release string
		want    string
	}{
		{nil, "", testModuleVersion},
		{[]string{"v1.2.3"}, "", "v1.2.3"},
		{[]string{"v1.2.3"}, "v1.2.3", "v1.2.3"},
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

func TestReleaseCheckout(t *testing.T) {
	root := t.TempDir()
	if err := exec.Command("git", "init", "--quiet", root).Run(); err != nil {
		t.Fatal(err)
	}
	// Supply the tags directly so this test never creates a commit or release tag.
	tags := []string{"v1.2.3"}
	put(filepath.Join(root, ".git", "info", "exclude"), []byte("local-only\n"))
	put(filepath.Join(root, "local-only"), []byte("ignored"))
	if got, err := checkoutVersion(root, tags, tags[0]); err != nil || got != tags[0] {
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
	if got, err := checkoutVersion(root, nil, ""); err != nil || got != testModuleVersion {
		t.Fatalf("local changes blocked development checks: %q, %v", got, err)
	}
}

func sourceRoot(t *testing.T) string {
	t.Helper()
	cmd := exec.Command("go", "list", "-m", "-f", "{{.Dir}}", "github.com/ecourier-io/go-sdk")
	return strings.TrimSpace(string(checked(cmd.Output())))
}
