package ecourier_test

import (
	"archive/zip"
	"bytes"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"golang.org/x/mod/module"
	modzip "golang.org/x/mod/zip"
)

const modulePath = "github.com/ecourier-io/go-sdk"

type moduleFile struct{ root, name string }

func (f moduleFile) Path() string                 { return f.name }
func (f moduleFile) Lstat() (os.FileInfo, error)  { return os.Lstat(filepath.Join(f.root, f.name)) }
func (f moduleFile) Open() (io.ReadCloser, error) { return os.Open(filepath.Join(f.root, f.name)) }
func put(path string, data []byte) {
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		panic(err)
	}
	if err := os.WriteFile(path, data, 0644); err != nil {
		panic(err)
	}
}

func moduleFiles(t *testing.T, root string) []modzip.File {
	t.Helper()
	args := []string{"-C", root}
	if _, err := os.Stat(filepath.Join(root, ".git")); os.IsNotExist(err) {
		// Respect the archive's ignore rules without using a parent repository's index.
		index := t.TempDir()
		if err := exec.Command("git", "init", "--quiet", "--bare", index).Run(); err != nil {
			t.Fatal(err)
		}
		args = append(args, "--git-dir="+index, "--work-tree="+root)
	}
	args = append(args, "ls-files", "-z", "--cached", "--others", "--exclude-standard")
	cmd := exec.Command("git", args...)
	paths := strings.Split(strings.TrimSuffix(string(checked(cmd.Output())), "\x00"), "\x00")
	files := make([]modzip.File, 0, len(paths))
	for _, path := range paths {
		f := moduleFile{root: root, name: path}
		if _, err := f.Lstat(); os.IsNotExist(err) {
			continue
		}
		files = append(files, f)
	}
	return files
}

func TestArchiveRespectsIgnoreRules(t *testing.T) {
	root := t.TempDir()
	put(filepath.Join(root, ".gitignore"), []byte("local-only/\n"))
	put(filepath.Join(root, "local-only", "notes.txt"), []byte("local"))
	put(filepath.Join(root, "go.mod"), []byte("module example.test/archive\n"))
	found := false
	for _, file := range moduleFiles(t, root) {
		if strings.HasPrefix(file.Path(), "local-only/") {
			t.Errorf("included ignored file %s", file.Path())
		}
		if file.Path() == "go.mod" {
			found = true
		}
	}
	if !found {
		t.Fatal("missing go.mod")
	}
}

func moduleProxy(t *testing.T, root, version string) string {
	t.Helper()
	proxy := t.TempDir()
	dir := filepath.Join(proxy, modulePath, "@v")
	var archive bytes.Buffer
	mod := module.Version{Path: modulePath, Version: version}
	if err := modzip.Create(&archive, mod, moduleFiles(t, root)); err != nil {
		t.Fatal(err)
	}
	checkModuleContents(t, archive.Bytes(), version)
	put(filepath.Join(dir, version+".zip"), archive.Bytes())
	put(filepath.Join(dir, version+".mod"), checked(os.ReadFile(filepath.Join(root, "go.mod"))))
	info := fmt.Sprintf(`{"Version":%q,"Time":"2026-01-01T00:00:00Z"}`, version)
	put(filepath.Join(dir, version+".info"), []byte(info))
	put(filepath.Join(dir, "list"), []byte(version+"\n"))
	u := url.URL{Scheme: "file", Path: filepath.ToSlash(proxy)}
	return u.String()
}

func checkModuleContents(t *testing.T, data []byte, version string) {
	t.Helper()
	reader := checked(zip.NewReader(bytes.NewReader(data), int64(len(data))))
	prefix := modulePath + "@" + version + "/"
	for _, entry := range reader.File {
		name := strings.TrimPrefix(entry.Name, prefix)
		if strings.HasSuffix(name, "_test.go") || strings.HasPrefix(name, "internal/checks/") ||
			strings.HasPrefix(name, "internal/devtools/") {
			t.Fatalf("development file in package: %s", name)
		}
	}
	for _, name := range []string{"go.mod", "README.md", "LICENSE"} {
		if _, err := fs.Stat(reader, prefix+name); err != nil {
			t.Fatal(err)
		}
	}
}

func consumerGo(t *testing.T, dir, proxy, cache string, extra []string, args ...string) {
	t.Helper()
	cmd := exec.Command("go", args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GOPROXY="+proxy, "GOSUMDB=off",
		"GOMODCACHE="+cache, "GOWORK=off", "GOFLAGS=-modcacherw", "GOTOOLCHAIN=local")
	cmd.Env = append(cmd.Env, extra...)
	if data, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("go %v: %v\n%s", args, err, data)
	}
}

func TestInstalledModule(t *testing.T) {
	root := sourceRoot(t)
	version := packageVersion(t)
	proxy := moduleProxy(t, root, version)
	dir := t.TempDir()
	cache := t.TempDir()
	consumerGo(t, dir, proxy, cache, nil, "mod", "init", "example.test/caller")
	consumerGo(t, dir, proxy, cache, nil, "get", modulePath+"@"+version)
	put(filepath.Join(dir, "main.go"), []byte(localExample))
	checkConsumerAgent(t, dir, proxy, cache, version[1:])

	// A local replacement still lists the requested version in the build information.
	consumerGo(t, dir, proxy, cache, nil, "mod", "edit", "-replace="+modulePath+"="+root)
	checkConsumerAgent(t, dir, proxy, cache, "0.0.0")

	// A replacement pinned to another version of this SDK supplies its own version.
	consumerGo(t, dir, proxy, cache, nil, "mod", "edit", "-require="+modulePath+"@v0.0.0",
		"-replace="+modulePath+"="+modulePath+"@"+version)
	checkConsumerAgent(t, dir, proxy, cache, version[1:])
}

func checkConsumerAgent(t *testing.T, dir, proxy, cache, want string) {
	t.Helper()
	agent := make(chan string, 1)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		agent <- r.UserAgent()
		w.WriteHeader(204)
	}))
	defer server.Close()
	consumerGo(t, dir, proxy, cache, []string{"LOCAL_ENDPOINT=" + server.URL}, "run", ".")
	select {
	case actual := <-agent:
		if !strings.HasPrefix(actual, "ecourier-go-sdk/"+want+" ") {
			t.Fatalf("got %q, want SDK version %q", actual, want)
		}
	default:
		t.Fatal("package made no request")
	}
}

const localExample = `package main
import("context";"os";"github.com/ecourier-io/go-sdk")
func main(){
client,err:=ecourier.NewClient("local",&ecourier.ClientOptions{BaseURL:os.Getenv("LOCAL_ENDPOINT")})
if err!=nil{panic(err)}
resp,err:=client.Request(context.Background(),"GET","/health",nil)
if err!=nil{panic(err)}
if err=resp.Body.Close();err!=nil{panic(err)}
}
`

func TestReadmeExamples(t *testing.T) {
	root := sourceRoot(t)
	dir := t.TempDir()
	cache := t.TempDir()
	version := packageVersion(t)
	proxy := moduleProxy(t, root, version)
	consumerGo(t, dir, proxy, cache, nil, "mod", "init", "example.test/integration")
	consumerGo(t, dir, proxy, cache, nil, "get", modulePath+"@"+version)
	readme := string(checked(os.ReadFile(filepath.Join(root, "README.md"))))
	var blocks []string
	for _, part := range strings.Split(readme, "\n\x60\x60\x60go\n")[1:] {
		code, _, ok := strings.Cut(part, "\n\x60\x60\x60")
		if !ok {
			t.Fatal("unclosed Go example")
		}
		blocks = append(blocks, code)
	}
	if len(blocks) == 0 {
		t.Fatal("missing examples")
	}
	put(filepath.Join(dir, "examples.go"), []byte(strings.Join(blocks, "\n")))
	consumerGo(t, dir, proxy, cache, nil, "test", "./...")
}
