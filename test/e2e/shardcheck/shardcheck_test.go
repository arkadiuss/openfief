package shardcheck

import (
	"bytes"
	"encoding/json"
	"go/ast"
	"go/parser"
	"go/token"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"sigs.k8s.io/yaml"
)

// goRun is one `go test` of a shard's task: the tests its -run selects, less those its -skip leaves out.
type goRun struct{ run, skip *regexp.Regexp }

// selects reports whether the run runs the test named name.
func (r goRun) selects(name string) bool {
	return (r.run == nil || r.run.MatchString(name)) && (r.skip == nil || !r.skip.MatchString(name))
}

// runs reports whether one of a shard's runs selects the test named name.
func runs(shard []goRun, name string) bool {
	return slices.ContainsFunc(shard, func(r goRun) bool { return r.selects(name) })
}

// read returns the file at path, failing t.
func read(t *testing.T, path string) []byte {
	t.Helper()
	b, err := os.ReadFile(filepath.Clean(path))
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// decode parses the YAML of b into out, failing t.
func decode(t *testing.T, b []byte, out any) {
	t.Helper()
	if err := yaml.Unmarshal(b, out); err != nil {
		t.Fatal(err)
	}
}

// shards returns the go test runs of every e2e:<shard> task of the Taskfile.
func shards(t *testing.T) map[string][]goRun {
	t.Helper()
	var file struct {
		Tasks map[string]struct {
			Cmds []any `json:"cmds"`
		} `json:"tasks"`
	}
	decode(t, read(t, "../../../Taskfile.yml"), &file)
	command := regexp.MustCompile(`go test -tags e2e [^\n]*`)
	out := map[string][]goRun{}
	for name, task := range file.Tasks {
		shard, ok := strings.CutPrefix(name, "e2e:")
		if !ok {
			continue
		}
		for _, cmd := range task.Cmds {
			script, _ := cmd.(string) //nolint:errcheck // a command that calls a task is no string and runs no go test itself
			for _, line := range command.FindAllString(strings.ReplaceAll(script, "\\\n", " "), -1) {
				out[shard] = append(out[shard], goRun{run: flagPattern(t, line, "-run"), skip: flagPattern(t, line, "-skip")})
			}
		}
	}
	if len(out) == 0 {
		t.Fatal("the Taskfile has no e2e:<shard> task that runs go test -tags e2e")
	}
	return out
}

// flagPattern returns the quoted pattern of flag in a go test command line, or nil without the flag.
func flagPattern(t *testing.T, line, flag string) *regexp.Regexp {
	t.Helper()
	if !strings.Contains(line, " "+flag+" ") {
		return nil
	}
	m := regexp.MustCompile(" " + flag + " '([^']*)'").FindStringSubmatch(line)
	if m == nil {
		t.Fatalf("%q: write the pattern of %s in single quotes, so that this guard can read it", line, flag)
	}
	return regexp.MustCompile(m[1])
}

// suiteTests returns the names of the tests of each file of the suite, by its path from the repository's root.
func suiteTests(t *testing.T) map[string][]string {
	t.Helper()
	files, err := filepath.Glob("../*_test.go")
	if err != nil {
		t.Fatal(err)
	}
	out := map[string][]string{}
	for _, path := range files {
		file, parseErr := parser.ParseFile(token.NewFileSet(), path, nil, parser.SkipObjectResolution)
		if parseErr != nil {
			t.Fatal(parseErr)
		}
		for _, decl := range file.Decls {
			f, ok := decl.(*ast.FuncDecl)
			if ok && f.Recv == nil && strings.HasPrefix(f.Name.Name, "Test") && f.Name.Name != "TestMain" {
				key := "test/e2e/" + filepath.Base(path)
				out[key] = append(out[key], f.Name.Name)
			}
		}
	}
	if len(out) == 0 {
		t.Fatal("no test found in test/e2e")
	}
	return out
}

func TestEveryTestRunsInAShard(t *testing.T) {
	t.Parallel()
	all := shards(t)
	for file, names := range suiteTests(t) {
		for _, name := range names {
			if !slices.ContainsFunc(slices.Collect(maps.Values(all)), func(s []goRun) bool { return runs(s, name) }) {
				t.Errorf("%s: %s runs in no shard: give an e2e:<shard> task of the Taskfile a -run that selects it", file, name)
			}
		}
	}
}

// workflowJob is what the guard reads of a job of the CI workflow.
type workflowJob struct {
	Needs    any `json:"needs"`
	Strategy struct {
		Matrix struct {
			Cluster []string `json:"cluster"`
			Shard   []string `json:"shard"`
		} `json:"matrix"`
	} `json:"strategy"`
	Steps []struct {
		Run string `json:"run"`
	} `json:"steps"`
}

// ran reports whether a step of the job runs command.
func (j *workflowJob) ran(command string) bool {
	return slices.ContainsFunc(j.Steps, func(s struct {
		Run string `json:"run"`
	},
	) bool {
		return s.Run == command
	})
}

// ciJobs returns the jobs of the CI workflow.
func ciJobs(t *testing.T) map[string]workflowJob {
	t.Helper()
	var ci struct {
		Jobs map[string]workflowJob `json:"jobs"`
	}
	decode(t, read(t, "../../../.github/workflows/ci.yml"), &ci)
	return ci.Jobs
}

func TestCIRunsEveryShardOnBothClusters(t *testing.T) {
	t.Parallel()
	jobs := ciJobs(t)
	var inMatrix []string
	for shard := range shards(t) {
		if shard != "ghostfolio" {
			inMatrix = append(inMatrix, shard)
		}
	}
	slices.Sort(inMatrix)
	e2e, ghostfolio := jobs["e2e"], jobs["e2e-ghostfolio"]
	got := slices.Sorted(slices.Values(e2e.Strategy.Matrix.Shard))
	if !slices.Equal(got, inMatrix) {
		t.Errorf("the e2e job's shards are %v, want the Taskfile's %v", got, inMatrix)
	}
	for name, job := range map[string]workflowJob{"e2e": e2e, "e2e-ghostfolio": ghostfolio} {
		if clusters := slices.Sorted(slices.Values(job.Strategy.Matrix.Cluster)); !slices.Equal(clusters, []string{"k3d", "kind"}) {
			t.Errorf("job %s runs on %v, want both k3d and kind (D-12)", name, clusters)
		}
	}
	if !e2e.ran(`task e2e:prove SHARD="$SHARD"`) || !ghostfolio.ran("task e2e:prove:ghostfolio") {
		t.Error("the e2e jobs must run task e2e:prove and task e2e:prove:ghostfolio, which record the receipts")
	}
}

func TestDocsBuildWaitsForEveryShard(t *testing.T) {
	t.Parallel()
	needs, err := json.Marshal(ciJobs(t)["docs-build"].Needs)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(needs, []byte(`"e2e"`)) || !bytes.Contains(needs, []byte(`"e2e-ghostfolio"`)) {
		t.Errorf("docs-build needs %s, want e2e and e2e-ghostfolio, so every shard's receipts reach the report", needs)
	}
}

// shardOf is the shard whose task a proof integration runs: e2e is the demo's, e2e-<shard> the shard's.
func shardOf(integration string) string {
	if integration == "e2e" {
		return "demo"
	}
	return strings.TrimPrefix(integration, "e2e-")
}

func TestEveryShardHasItsProofIntegration(t *testing.T) {
	t.Parallel()
	var file struct {
		Integrations []struct {
			ID      string   `json:"id"`
			Command []string `json:"command"`
		} `json:"integrations"`
	}
	decode(t, read(t, "../../../.kb/proof/integrations.json"), &file)
	commands := map[string]string{}
	for _, i := range file.Integrations {
		if strings.HasPrefix(i.ID, "e2e") {
			commands[shardOf(i.ID)] = strings.Join(i.Command, " ")
		}
	}
	for shard := range shards(t) {
		if want := "task e2e:" + shard; commands[shard] != want {
			t.Errorf("the proof integration of shard %s runs %q, want %q", shard, commands[shard], want)
		}
	}
}

// record is the front matter of a kibi test record.
type record struct {
	ID         string `json:"id"`
	SourceFile string `json:"sourceFile"`
	Contract   struct {
		Integration string `json:"integration"`
	} `json:"proof_contract"` //nolint:tagliatelle // kibi's front matter names the key
}

// records returns the kibi test records that an end-to-end run proves.
func records(t *testing.T) []record {
	t.Helper()
	paths, err := filepath.Glob("../../../.kb/tests/*.md")
	if err != nil {
		t.Fatal(err)
	}
	var out []record
	for _, path := range paths {
		parts := bytes.SplitN(read(t, path), []byte("---\n"), 3)
		if len(parts) != 3 || !bytes.Contains(parts[1], []byte("integration: e2e")) {
			continue
		}
		var r record
		decode(t, parts[1], &r)
		out = append(out, r)
	}
	if len(out) == 0 {
		t.Fatal("no end-to-end test record found in .kb/tests")
	}
	return out
}

func TestEveryReceiptComesFromAShardThatRanTheTest(t *testing.T) {
	t.Parallel()
	all, tests := shards(t), suiteTests(t)
	for _, r := range records(t) {
		shard := shardOf(r.Contract.Integration)
		if len(tests[r.SourceFile]) == 0 {
			t.Errorf("%s: %s has no test of the suite", r.ID, r.SourceFile)
		}
		for _, name := range tests[r.SourceFile] {
			if !runs(all[shard], name) {
				t.Errorf("%s: its integration %s runs task e2e:%s, which doesn't run %s", r.ID, r.Contract.Integration, shard, name)
			}
		}
	}
}
