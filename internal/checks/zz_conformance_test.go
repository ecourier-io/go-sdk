package ecourier_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io/fs"
	"math/big"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"go.yaml.in/yaml/v4"
)

// A fixture is JSON-shaped but has operation-specific argument and result types.
type object = map[string]any
type mismatch string

func require(ok bool, path string) {
	if !ok {
		panic(mismatch(path))
	}
}

func checked[T any](value T, err error) T {
	if err != nil {
		panic(err)
	}
	return value
}

func obj(value any) object {
	result, _ := value.(object)
	return result
}
func arr(value any) []any {
	result, _ := value.([]any)
	return result
}
func str(value any) string {
	result, _ := value.(string)
	return result
}
func num(value any) int {
	return checked(strconv.Atoi(value.(json.Number).String()))
}
func indexed(path string, i int) string { return fmt.Sprintf("%s[%d]", path, i) }
func keys(value object, path, names string) {
	allowed := strings.Fields(names)
	for name := range value {
		if !slices.Contains(allowed, name) {
			require(false, strings.TrimPrefix(path+"."+name, "."))
		}
	}
}

func jsonValue(raw []byte) any {
	var value any
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.UseNumber()
	if !json.Valid(raw) {
		panic("invalid JSON")
	}
	if err := decoder.Decode(&value); err != nil {
		panic(err)
	}
	return value
}

func fixture(path string) object {
	var root yaml.Node
	if err := yaml.Unmarshal(checked(os.ReadFile(path)), &root); err != nil {
		panic(err)
	}
	return fixtureNode(root.Content[0]).(object)
}

func fixtureNode(node *yaml.Node) any {
	switch node.Kind {
	case yaml.MappingNode:
		var members map[string]yaml.Node
		if err := node.Decode(&members); err != nil {
			panic(err)
		}
		value := make(object, len(members))
		for name, child := range members {
			value[name] = fixtureNode(&child)
		}
		return value
	case yaml.SequenceNode:
		items := make([]any, len(node.Content))
		for i, child := range node.Content {
			items[i] = fixtureNode(child)
		}
		return items
	case yaml.AliasNode:
		// Let the YAML decoder enforce its alias limits before visiting the original numeric tokens.
		var expanded any
		if err := node.Decode(&expanded); err != nil {
			panic(err)
		}
		return fixtureNode(node.Alias)
	default:
		return fixtureScalar(node)
	}
}

func fixtureScalar(node *yaml.Node) any {
	// YAML's native resolver can classify an unquoted JSON number outside float64 range as a string.
	if node.Style == 0 && isJSONNumber(node.Value) {
		return json.Number(node.Value)
	}
	switch node.ShortTag() {
	case "!!str", "!!timestamp":
		return node.Value
	case "!!int":
		integer, ok := new(big.Int).SetString(node.Value, 0)
		if !ok {
			panic("invalid integer in fixture")
		}
		return json.Number(integer.String())
	case "!!float":
		return decimalNumber(node.Value)
	}
	var value any
	if err := node.Decode(&value); err != nil {
		panic(err)
	}
	return value
}

func isJSONNumber(literal string) bool {
	if literal == "" {
		return false
	}
	first := literal[0]
	return (first == '-' || first >= '0' && first <= '9') && json.Valid([]byte(literal))
}

// YAML also permits decimal spellings such as +.5, 1. and numbers with separators.
var yamlDecimal = regexp.MustCompile(`^([+-]?)([0-9]*)(?:\.([0-9]*))?([eE][+-]?[0-9]+)?$`)

func decimalNumber(literal string) json.Number {
	parts := yamlDecimal.FindStringSubmatch(strings.ReplaceAll(literal, "_", ""))
	if parts == nil || parts[2] == "" && parts[3] == "" {
		panic("fixture number cannot be represented in JSON")
	}
	integer := strings.TrimLeft(parts[2], "0")
	if integer == "" {
		integer = "0"
	}
	if parts[3] != "" {
		integer += "." + parts[3]
	}
	return json.Number(strings.TrimPrefix(parts[1], "+") + integer + parts[4])
}

func checkPin(t *testing.T, dir string) {
	t.Helper()
	data := obj(jsonValue(checked(os.ReadFile(os.Getenv("CONFORMANCE_LOCK")))))
	commit, ok := data["commit"]
	if !ok {
		t.Fatal("missing commit")
	}
	if commit == nil {
		t.Log("Running unpinned fixtures")
		return
	}
	for _, query := range [][]string{{"rev-parse", "HEAD"}, {"status", "--porcelain"}} {
		out := checked(exec.Command("git", append([]string{"-C", dir}, query...)...).Output())
		expected := ""
		if query[0] == "rev-parse" {
			expected = str(commit)
		}
		if strings.TrimSpace(string(out)) != expected {
			t.Fatal("fixture checkout differs from lock")
		}
	}
}

func TestConformance(t *testing.T) {
	dir := os.Getenv("CONFORMANCE_DIR")
	if dir == "" {
		t.Skip("fixtures were not run (CONFORMANCE_DIR unset)")
	}
	checkPin(t, dir)
	root := filepath.Join(dir, "conformance")
	var manifestData struct {
		Cases map[string]struct{ At string }
	}
	if err := yaml.Unmarshal(checked(os.ReadFile(filepath.Join(root, "must-fail.yaml"))), &manifestData); err != nil {
		t.Fatal(err)
	}
	manifest := object{}
	for name, item := range manifestData.Cases {
		manifest[name] = object{"at": item.At}
	}
	walkCases(t, root, "fixtures", nil)
	walkCases(t, root, "must-fail", manifest)
}

func walkCases(t *testing.T, root, kind string, manifest object) {
	t.Helper()
	folder := filepath.Join(root, kind)
	count := 0
	err := filepath.WalkDir(folder, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || filepath.Ext(path) != ".yaml" {
			return nil
		}
		count++
		name := strings.TrimSuffix(filepath.ToSlash(checked(filepath.Rel(folder, path))), ".yaml")
		t.Run(kind+"/"+name, func(t *testing.T) {
			want := ""
			if manifest != nil {
				want = str(obj(manifest[name])["at"])
				if want == "" {
					t.Fatal("missing failure path")
				}
			}
			got := runCase(t, fixture(path), filepath.Join(root, "files"))
			if got != want {
				t.Errorf("failure at %q, wanted %q", got, want)
			}
		})
		return nil
	})
	checkDiscovery(t, manifest, count, err)
}

func checkDiscovery(t *testing.T, manifest object, count int, err error) {
	t.Helper()
	if manifest != nil && count != len(manifest) {
		t.Fatalf("manifest has %d cases, found %d files", len(manifest), count)
	}
	if err != nil || count == 0 {
		t.Fatalf("fixture discovery: %d files, %v", count, err)
	}
}

func runCase(t *testing.T, f object, files string) (failure string) {
	defer func() {
		if v := recover(); v != nil {
			if path, ok := v.(mismatch); ok {
				failure = string(path)
			} else {
				panic(v)
			}
		}
	}()
	keys(f, "", "operation call request event webhook exchanges expect description outside_spec")
	checkCallOptions(str(f["operation"]), obj(f["call"]))
	expect := obj(f["expect"])
	keys(expect, "expect", "error result page items stream response parse verify")
	keys(obj(expect["error"]), "expect.error",
		"type message status code response dataClass field fields retryAfter remaining limit resetsAt")
	if _, ok := f["webhook"]; ok {
		return webhookCase(f, files)
	}
	checkRESTExpectation(expect)
	return restCase(t, f, files)
}

func checkCallOptions(operation string, call object) {
	switch {
	case strings.HasSuffix(operation, ".index"):
		keys(call, "call", "args page take")
		_, page := call["page"]
		_, take := call["take"]
		require(!page || !take, "call.take")
	case strings.HasSuffix(operation, ".details") || operation == "lookupParticipant":
		keys(call, "call", "args raw")
	default:
		keys(call, "call", "args")
	}
}
func checkRESTExpectation(expect object) {
	keys(expect, "expect", "error items page response result stream")
	require(len(expect) <= 1, "expect")
	keys(obj(expect["response"]), "expect.response", "status json")
	keys(obj(obj(expect["error"])["response"]), "expect.error.response", "status json")
	keys(obj(expect["page"]), "expect.page", "items currentPage lastPage perPage total")
	keys(obj(expect["stream"]), "expect.stream", "file")
}
