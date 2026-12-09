package localplaygrounds

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLinkUsesConfiguredDirectoryForLinkAndCurrentState(t *testing.T) {
	root := t.TempDir()
	t.Setenv("HOST_ROOT", root)
	linkDir := filepath.Join(t.TempDir(), "agent-data", "playground")
	t.Setenv("PLAYGROUNDS_DIR", linkDir)
	pgDir := filepath.Join(root, "app--77")
	source := filepath.Join(pgDir, "repositories", "team--app--1", "main")
	if err := os.MkdirAll(source, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(source, "source.txt"), []byte("preserved source"), 0o644); err != nil {
		t.Fatal(err)
	}
	compose := fmt.Sprintf("services:\n  web:\n    labels:\n      fibe.gg/spec: app\n    volumes:\n      - %q\n", source+":/app")
	if err := os.WriteFile(filepath.Join(pgDir, "compose.yml"), []byte(compose), 0o644); err != nil {
		t.Fatal(err)
	}
	for range 2 {
		result, err := Link("77", "", "")
		if err != nil {
			t.Fatalf("link without an explicit directory: %v", err)
		}
		if result.LinkDir != linkDir {
			t.Fatalf("link directory=%q want %q", result.LinkDir, linkDir)
		}
		state, err := LoadCurrentState("")
		if err != nil {
			t.Fatal(err)
		}
		if state.ID != "77" || len(state.Repos) != 1 {
			t.Fatalf("current state=%#v", state)
		}
		data, err := os.ReadFile(filepath.Join(state.Repos[0].LinkPath, "source.txt"))
		if err != nil || string(data) != "preserved source" {
			t.Fatalf("linked source=%q err=%v", data, err)
		}
	}
	explicit := filepath.Join(t.TempDir(), "explicit")
	result, err := Link("77", explicit, "")
	if err != nil || result.LinkDir != explicit {
		t.Fatalf("explicit directory must win: result=%#v err=%v", result, err)
	}
}

func TestCurrentStatePathPrecedence(t *testing.T) {
	t.Setenv("PLAYGROUNDS_DIR", "/persistent/agent/playground")
	if got := CurrentStatePath(""); got != "/persistent/agent/playground/.current_playground.json" {
		t.Fatalf("configured current state path=%q", got)
	}
	if got := CurrentStatePath("/explicit"); got != "/explicit/.current_playground.json" {
		t.Fatalf("explicit current state path=%q", got)
	}
	t.Setenv("PLAYGROUNDS_DIR", "  ")
	if got := CurrentStatePath(""); got != "/app/playground/.current_playground.json" {
		t.Fatalf("legacy fallback path=%q", got)
	}
}

func TestLinkCreatesSymlinksAndStateFile(t *testing.T) {
	root := t.TempDir()
	t.Setenv("HOST_ROOT", root)
	pgDir := filepath.Join(root, "pg-123")
	if err := os.MkdirAll(pgDir, 0o755); err != nil {
		t.Fatal(err)
	}
	compose := `services:
  web:
    image: nginx
    labels:
      fibe.gg/spec: tower-defence
    volumes:
      - "/opt/fibe/playgrounds/pg-123/repositories/fibegg--tower-defence--77/main:/app"
`
	if err := os.WriteFile(filepath.Join(pgDir, "compose.yml"), []byte(compose), 0o644); err != nil {
		t.Fatal(err)
	}

	linkDir := filepath.Join(t.TempDir(), "playground")
	result, err := Link("tower-defence", linkDir, "")
	if err != nil {
		t.Fatalf("Link: %v", err)
	}

	if result.LinkDir != linkDir || result.Playground != "pg-123" {
		t.Fatalf("unexpected result: %#v", result)
	}
	if len(result.Links) != 1 {
		t.Fatalf("links=%d want 1", len(result.Links))
	}
	target, err := os.Readlink(result.Links[0].Path)
	if err != nil {
		t.Fatalf("readlink: %v", err)
	}
	if target != result.Links[0].Target {
		t.Fatalf("target=%s want %s", target, result.Links[0].Target)
	}
	state, err := os.ReadFile(result.StateFile)
	if err != nil {
		t.Fatalf("state: %v", err)
	}
	var current CurrentState
	if err := json.Unmarshal(state, &current); err != nil {
		t.Fatalf("state json: %v", err)
	}
	if current.Name != "pg-123" || current.Spec != "tower-defence" || len(current.Repos) != 1 {
		t.Fatalf("state=%q want pg-123 json with one repo", state)
	}
	if current.Repos[0].Service != "web" || current.Repos[0].RepoRoot != result.Links[0].Target {
		t.Fatalf("unexpected repo state: %#v", current.Repos[0])
	}
}

func TestBaseDirResolvesHostRootPlaygroundsSubdirectory(t *testing.T) {
	root := t.TempDir()
	playgroundsRoot := filepath.Join(root, "playgrounds")
	pgDir := filepath.Join(playgroundsRoot, "pg-123")
	if err := os.MkdirAll(pgDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(pgDir, "compose.yml"), []byte("services: {}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("HOST_ROOT", root)

	if got := BaseDir(); got != playgroundsRoot {
		t.Fatalf("BaseDir()=%q want %q", got, playgroundsRoot)
	}
}

func TestScanMissingBaseDirReturnsStructuredError(t *testing.T) {
	_, err := Scan(filepath.Join(t.TempDir(), "missing"))
	var missing *BaseDirMissingError
	if !errors.As(err, &missing) {
		t.Fatalf("expected BaseDirMissingError, got %T: %v", err, err)
	}
	if missing.ErrorCode() != "LOCAL_PLAYGROUNDS_DIR_MISSING" || missing.ErrorStatus() != 404 {
		t.Fatalf("code=%q status=%d", missing.ErrorCode(), missing.ErrorStatus())
	}
}

func TestScanViewsAndIDResolution(t *testing.T) {
	root := t.TempDir()
	pgDir := filepath.Join(root, "mcp-test-dev--42")
	if err := os.MkdirAll(pgDir, 0o755); err != nil {
		t.Fatal(err)
	}
	compose := `services:
  api:
    image: ruby:latest
    labels:
      fibe.gg/spec: mcp-test-dev
      fibe.gg/playground: mcp-test-dev--42
      fibe.gg/subdomain: api
      fibe.gg/port: 3000
      fibe.gg/visibility: external
      fibe.gg/start_command: "bin/dev"
      traefik.enable: "true"
    volumes:
      - type: bind
        source: /opt/fibe/playgrounds/mcp-test-dev--42/repositories/viktorvsk--mcp-test-dev--5/main
        target: /app
  worker:
    image: alpine
    labels:
      - "fibe.gg/spec=mcp-test-dev"
      - "traefik.enable=false"
`
	if err := os.WriteFile(filepath.Join(pgDir, "compose.yml"), []byte(compose), 0o644); err != nil {
		t.Fatal(err)
	}

	playgrounds, err := Scan(root)
	if err != nil {
		t.Fatalf("Scan: %v", err)
	}
	if len(playgrounds) != 1 {
		t.Fatalf("playgrounds=%d want 1", len(playgrounds))
	}
	pg, err := Find(playgrounds, "42")
	if err != nil {
		t.Fatalf("Find by ID: %v", err)
	}
	if pg.ID != "42" || pg.DirName != "mcp-test-dev--42" || pg.Spec != "mcp-test-dev" {
		t.Fatalf("unexpected playground: %#v", pg)
	}

	names := Names(playgrounds)
	if len(names) != 1 || names[0].ID != "42" || names[0].Name != "mcp-test-dev--42" || names[0].Path != pgDir {
		t.Fatalf("unexpected names: %#v", names)
	}
	urls, err := URLs(pg, "example.test")
	if err != nil {
		t.Fatal(err)
	}
	if len(urls) != 1 || urls[0].Service != "api" || urls[0].URL != "https://api.example.test" {
		t.Fatalf("unexpected urls: %#v", urls)
	}
	mounts := Mounts(pg)
	if len(mounts) != 1 || mounts[0].Service != "api" || mounts[0].Branch != "main" || mounts[0].Repository != "mcp-test-dev" {
		t.Fatalf("unexpected mounts: %#v", mounts)
	}
}

func TestWatchedServiceDoesNotHideOrBlockPlayground(t *testing.T) {
	for _, metadata := range []struct {
		name string
		yaml string
	}{
		{name: "no job metadata"},
		{name: "metadata false", yaml: "x-fibe.gg:\n  metadata:\n    job_mode: false\n"},
		{name: "namespace false", yaml: "x-fibe.gg:\n  job_mode: false\n"},
	} {
		for _, labels := range []struct {
			name string
			yaml string
		}{
			{name: "map labels", yaml: "      fibe.gg/job_watch: \"true\""},
			{name: "list labels", yaml: "      - fibe.gg/job_watch=true"},
		} {
			t.Run(metadata.name+"/"+labels.name, func(t *testing.T) {
				root := t.TempDir()
				t.Setenv("HOST_ROOT", root)
				pgDir := filepath.Join(root, "alice-vibrez--549")
				apiDir := filepath.Join(pgDir, "repositories", "example--demo-api--31", "joan")
				mobileDir := filepath.Join(pgDir, "repositories", "example--demo-mobile--30", "joan")
				for _, dir := range []string{apiDir, mobileDir} {
					if err := os.MkdirAll(dir, 0o755); err != nil {
						t.Fatal(err)
					}
					if err := os.WriteFile(filepath.Join(dir, "source.txt"), []byte("source"), 0o600); err != nil {
						t.Fatal(err)
					}
				}
				compose := metadata.yaml + fmt.Sprintf(`services:
  api:
    image: example/api
    labels:
      fibe.gg/spec: joan
    volumes:
      - "%s:/app"
  metro:
    image: example/mobile
    volumes:
      - "%s:/app"
  seed-cars:
    image: example/api
    labels:
%s
    volumes:
      - "%s:/app"
`, apiDir, mobileDir, labels.yaml, apiDir)
				if err := os.WriteFile(filepath.Join(pgDir, "compose.yml"), []byte(compose), 0o600); err != nil {
					t.Fatal(err)
				}
				playgrounds, err := Scan(root)
				if err != nil {
					t.Fatal(err)
				}
				names := Names(playgrounds)
				if len(names) != 1 || names[0].ID != "549" || names[0].Spec != "joan" {
					t.Errorf("selector must include Joan with its watched setup service: %#v", names)
				}
				linkDir := filepath.Join(t.TempDir(), "playground")
				if _, err := Link("549", linkDir, ""); err != nil {
					t.Fatalf("link mixed-service playground: %v", err)
				}
				state, err := LoadCurrentState(linkDir)
				if err != nil {
					t.Fatal(err)
				}
				if state.JobMode || !state.Services["seed-cars"].JobWatch || len(state.Repos) != 2 {
					t.Fatalf("linked state must retain service watch and both repositories: %#v", state)
				}
				for _, repo := range []string{"demo-api", "demo-mobile"} {
					data, err := os.ReadFile(filepath.Join(linkDir, repo, "source.txt"))
					if err != nil || string(data) != "source" {
						t.Fatalf("linked %s source unreadable: data=%q err=%v", repo, data, err)
					}
				}
			})
		}
	}
}

func TestNamesExcludeJobModeAndStaticOnlyPlaygrounds(t *testing.T) {
	root := t.TempDir()
	normalDir := filepath.Join(root, "normal-app--1")
	staticDir := filepath.Join(root, "static-app--4")
	jobMapDir := filepath.Join(root, "ci-map--2")
	jobArrayDir := filepath.Join(root, "ci-array--3")
	jobMetadataDir := filepath.Join(root, "ci-metadata--5")
	for _, dir := range []string{normalDir, staticDir, jobMapDir, jobArrayDir, jobMetadataDir} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	normalCompose := `services:
  web:
    image: nginx
    labels:
      fibe.gg/spec: normal-app
    volumes:
      - "/opt/fibe/playgrounds/normal-app--1/repositories/fibegg--normal-app--77/main:/app"
`
	staticCompose := `services:
  web:
    image: nginx
    labels:
      fibe.gg/spec: static-app
`
	jobMapCompose := `x-fibe.gg:
  metadata:
    job_mode: true
services:
  test:
    image: alpine
    labels:
      fibe.gg/spec: ci-map
      fibe.gg/job_watch: "true"
    volumes:
      - "/opt/fibe/playgrounds/ci-map--2/repositories/fibegg--ci-map--78/main:/app"
`
	jobArrayCompose := `x-fibe.gg:
  job_mode: true
services:
  test:
    image: alpine
    labels:
      - "fibe.gg/spec=ci-array"
      - "fibe.gg/job_watch=true"
    volumes:
      - "/opt/fibe/playgrounds/ci-array--3/repositories/fibegg--ci-array--79/main:/app"
`
	jobMetadataCompose := `x-fibe.gg:
  metadata:
    job_mode: true
services:
  test:
    image: alpine
    labels:
      fibe.gg/spec: ci-metadata
      fibe.gg/job_watch: "false"
    volumes:
      - "/opt/fibe/playgrounds/ci-metadata--5/repositories/fibegg--ci-metadata--80/main:/app"
`
	if err := os.WriteFile(filepath.Join(normalDir, "compose.yml"), []byte(normalCompose), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(staticDir, "compose.yml"), []byte(staticCompose), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(jobMapDir, "compose.yml"), []byte(jobMapCompose), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(jobArrayDir, "compose.yml"), []byte(jobArrayCompose), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(jobMetadataDir, "compose.yml"), []byte(jobMetadataCompose), 0o644); err != nil {
		t.Fatal(err)
	}

	playgrounds, err := Scan(root)
	if err != nil {
		t.Fatalf("Scan: %v", err)
	}
	names := Names(playgrounds)
	if len(names) != 1 || names[0].Name != "normal-app--1" {
		t.Fatalf("names=%#v want only normal-app--1", names)
	}

	mapJob, err := Find(playgrounds, "ci-map")
	if err != nil {
		t.Fatalf("Find ci-map: %v", err)
	}
	if !mapJob.JobMode || !mapJob.Services["test"].JobWatch {
		t.Fatalf("map job metadata not set: %#v", mapJob)
	}
	arrayJob, err := Find(playgrounds, "ci-array")
	if err != nil {
		t.Fatalf("Find ci-array: %v", err)
	}
	if !arrayJob.JobMode || !arrayJob.Services["test"].JobWatch {
		t.Fatalf("array job metadata not set: %#v", arrayJob)
	}
	metadataJob, err := Find(playgrounds, "ci-metadata")
	if err != nil {
		t.Fatalf("Find ci-metadata: %v", err)
	}
	if !metadataJob.JobMode || metadataJob.Services["test"].JobWatch {
		t.Fatalf("compose metadata job mode not set independently from service job_watch: %#v", metadataJob)
	}
	for _, job := range []*Playground{mapJob, arrayJob, metadataJob} {
		linkDir := filepath.Join(t.TempDir(), "playground")
		if _, err := LinkPlayground(job, linkDir, ""); err == nil || !strings.Contains(err.Error(), "cannot link job-mode playground") {
			t.Fatalf("link task %s: got %v, want job-mode rejection", job.DirName, err)
		}
		if _, err := os.Lstat(linkDir); !os.IsNotExist(err) {
			t.Fatalf("rejected task created link directory: %v", err)
		}
	}
}

func TestFindUsesPlaygroundLabelIDFallback(t *testing.T) {
	root := t.TempDir()
	pgDir := filepath.Join(root, "compose-without-id")
	if err := os.MkdirAll(pgDir, 0o755); err != nil {
		t.Fatal(err)
	}
	compose := `services:
  web:
    image: nginx
    labels:
      fibe.gg/spec: fallback-app
      fibe.gg/playground: fallback-app--77
`
	if err := os.WriteFile(filepath.Join(pgDir, "compose.yml"), []byte(compose), 0o644); err != nil {
		t.Fatal(err)
	}

	playgrounds, err := Scan(root)
	if err != nil {
		t.Fatalf("Scan: %v", err)
	}
	pg, err := Find(playgrounds, "77")
	if err != nil {
		t.Fatalf("Find by fallback ID: %v", err)
	}
	if pg.DirName != "compose-without-id" {
		t.Fatalf("DirName=%s want compose-without-id", pg.DirName)
	}
}

func TestFindBarePlaygroundName(t *testing.T) {
	mapPlayground := Playground{ID: "16", DirName: "map--16", Spec: "vibrez-map"}
	for _, tc := range []struct {
		name        string
		playgrounds []Playground
		target      string
		wantDir     string
		wantErr     string
	}{
		{
			name: "bare name resolves different Spec", playgrounds: []Playground{mapPlayground},
			target: "map", wantDir: "map--16",
		},
		{
			name: "bare name is ambiguous",
			playgrounds: []Playground{
				{ID: "17", DirName: "map--17", Spec: "vibrez-map"}, mapPlayground,
			},
			target:  "map",
			wantErr: "multiple playgrounds found matching 'map': map--16 (spec: vibrez-map, id: 16), map--17 (spec: vibrez-map, id: 17)",
		},
		{
			name:        "exact Spec wins",
			playgrounds: []Playground{mapPlayground, {ID: "18", DirName: "other--18", Spec: "map"}},
			target:      "map", wantDir: "other--18",
		},
		{
			name:        "exact folder wins",
			playgrounds: []Playground{mapPlayground, {DirName: "map", Spec: "other"}},
			target:      "map", wantDir: "map",
		},
		{
			name:        "bare name wins over Spec prefix",
			playgrounds: []Playground{mapPlayground, {ID: "18", DirName: "other--18", Spec: "map-extra"}},
			target:      "map", wantDir: "map--16",
		},
		{
			name: "partial folder name does not match", playgrounds: []Playground{mapPlayground},
			target:  "ma",
			wantErr: "no playground found matching 'ma' (list them with: fibe local playgrounds info --view names)",
		},
		{
			name: "numeric ID still resolves", playgrounds: []Playground{mapPlayground},
			target: "16", wantDir: "map--16",
		},
		{
			name:        "numeric ID wins over exact folder",
			playgrounds: []Playground{{ID: "18", DirName: "16", Spec: "other"}, mapPlayground},
			target:      "16", wantDir: "map--16",
		},
		{
			name:        "numeric exact folder fallback",
			playgrounds: []Playground{{DirName: "16", Spec: "other"}},
			target:      "16", wantDir: "16",
		},
		{
			name:        "numeric target does not use bare name or Spec",
			playgrounds: []Playground{{ID: "18", DirName: "16--18", Spec: "16"}},
			target:      "16",
			wantErr:     "no playground found matching '16' (list them with: fibe local playgrounds info --view names)",
		},
		{
			name:        "job suffix does not match",
			playgrounds: []Playground{{DirName: "ci-x--abcd", Spec: "build", JobMode: true}},
			target:      "ci-x",
			wantErr:     "no playground found matching 'ci-x' (list them with: fibe local playgrounds info --view names)",
		},
		{
			name:        "empty suffix does not match",
			playgrounds: []Playground{{DirName: "map--", Spec: "other"}},
			target:      "map",
			wantErr:     "no playground found matching 'map' (list them with: fibe local playgrounds info --view names)",
		},
		{
			name: "Spec prefix fallback still resolves", playgrounds: []Playground{mapPlayground},
			target: "vibrez", wantDir: "map--16",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			pg, err := Find(tc.playgrounds, tc.target)
			if tc.wantErr != "" {
				if err == nil || err.Error() != tc.wantErr || pg != nil {
					t.Fatalf("Find(%q) = %#v, %v; want nil, %q", tc.target, pg, err, tc.wantErr)
				}
				return
			}
			if err != nil || pg == nil || pg.DirName != tc.wantDir {
				t.Fatalf("Find(%q) = %#v, %v; want folder %q", tc.target, pg, err, tc.wantDir)
			}
		})
	}
}

func TestFindRejectsAmbiguousSpecPrefix(t *testing.T) {
	playgrounds := []Playground{
		{ID: "1", DirName: "alpha--1", Spec: "suite-app"},
		{ID: "2", DirName: "beta--2", Spec: "suite-api"},
	}
	_, err := Find(playgrounds, "suite")
	if err == nil {
		t.Fatal("Find succeeded, want ambiguous error")
	}
	if !strings.Contains(err.Error(), "multiple playgrounds found matching") {
		t.Fatalf("error=%q want ambiguous match", err.Error())
	}
}

func TestLinkAdoptsLegacyDirectoryAndReplacesContents(t *testing.T) {
	parent := t.TempDir()
	linkDir := filepath.Join(parent, "playground")
	if err := os.MkdirAll(linkDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(linkDir, currentStateFilename), []byte("{}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("/tmp/old-target", filepath.Join(linkDir, "old-link")); err != nil {
		t.Fatal(err)
	}

	hostMount := filepath.Join(t.TempDir(), "main")
	pg := &Playground{
		DirName: "pg-dynamic",
		Spec:    "dynamic-app",
		Services: map[string]*Service{
			"app": {
				Name:       "app",
				HostMount:  hostMount,
				Repository: "dynamic-app",
				Branch:     "main",
			},
		},
	}

	result, err := LinkPlayground(pg, linkDir, "")
	if err != nil {
		t.Fatalf("LinkPlayground: %v", err)
	}
	if len(result.Links) != 1 {
		t.Fatalf("links=%d want 1", len(result.Links))
	}
	if _, err := os.Stat(linkDir); err != nil {
		t.Fatalf("link dir was not preserved: %v", err)
	}
	if _, err := os.Lstat(filepath.Join(linkDir, "old-link")); !os.IsNotExist(err) {
		t.Fatalf("old link still exists, err=%v", err)
	}
	target, err := os.Readlink(filepath.Join(linkDir, "dynamic-app"))
	if err != nil {
		t.Fatalf("readlink: %v", err)
	}
	if target != hostMount {
		t.Fatalf("target=%s want %s", target, hostMount)
	}
	state, err := LoadCurrentState(linkDir)
	if err != nil {
		t.Fatalf("LoadCurrentState: %v", err)
	}
	if state.Name != "pg-dynamic" || len(state.Repos) != 1 {
		t.Fatalf("unexpected state: %#v", state)
	}
	if state.Repos[0].LinkPath != filepath.Join(linkDir, "dynamic-app") || state.Repos[0].RepoRoot != hostMount {
		t.Fatalf("unexpected repo state: %#v", state.Repos[0])
	}
}

func TestLinkStaticPlaygroundReplacesLegacyContentsAndWritesState(t *testing.T) {
	linkDir := filepath.Join(t.TempDir(), "playground")
	if err := os.MkdirAll(linkDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(linkDir, currentStateFilename), []byte("{}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("/tmp/old-target", filepath.Join(linkDir, "old-link")); err != nil {
		t.Fatal(err)
	}

	pg := &Playground{
		DirName: "bagg-app--24",
		Spec:    "bagg-app",
		Services: map[string]*Service{
			"app": {
				Name:      "app",
				Image:     "bagg-app:phase0",
				Traefik:   true,
				Subdomain: "app",
			},
		},
	}

	result, err := LinkPlayground(pg, linkDir, "https://apps.example.com")
	if err != nil {
		t.Fatalf("LinkPlayground: %v", err)
	}
	if len(result.Links) != 0 {
		t.Fatalf("links=%d want 0", len(result.Links))
	}
	state, err := os.ReadFile(result.StateFile)
	if err != nil {
		t.Fatalf("state: %v", err)
	}
	var current CurrentState
	if err := json.Unmarshal(state, &current); err != nil {
		t.Fatalf("state json: %v", err)
	}
	if current.Name != "bagg-app--24" || current.Spec != "bagg-app" {
		t.Fatalf("state=%q want bagg-app--24 json", state)
	}

	entries, err := os.ReadDir(linkDir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 2 || entries[0].Name() != currentStateFilename || entries[1].Name() != linkOwnerFilename {
		t.Fatalf("entries=%v want state and ownership marker", entries)
	}
}

func TestLinkRejectsUnownedDirectoryWithoutChangingIt(t *testing.T) {
	linkDir := filepath.Join(t.TempDir(), "playground")
	if err := os.MkdirAll(linkDir, 0o755); err != nil {
		t.Fatal(err)
	}
	keep := filepath.Join(linkDir, "keep.txt")
	if err := os.WriteFile(keep, []byte("important"), 0o644); err != nil {
		t.Fatal(err)
	}

	pg := &Playground{DirName: "pg", Spec: "pg", Services: map[string]*Service{}}
	_, err := LinkPlayground(pg, linkDir, "")
	if err == nil || !strings.Contains(err.Error(), "non-empty unowned directory") {
		t.Fatalf("error=%v want unowned directory rejection", err)
	}
	if data, readErr := os.ReadFile(keep); readErr != nil || string(data) != "important" {
		t.Fatalf("existing data changed: data=%q err=%v", data, readErr)
	}
}

func TestLinkRejectsUnsafeComponents(t *testing.T) {
	for _, field := range []struct {
		name       string
		repository string
		branch     string
	}{
		{name: "repository traversal", repository: "../escape"},
		{name: "branch separator", repository: "app", branch: "feature/x"},
		{name: "dot", repository: "."},
	} {
		t.Run(field.name, func(t *testing.T) {
			linkDir := filepath.Join(t.TempDir(), "playground")
			pg := &Playground{DirName: "pg", Services: map[string]*Service{
				"app": {Name: "app", HostMount: t.TempDir(), Repository: field.repository, Branch: field.branch},
			}}
			if _, err := LinkPlayground(pg, linkDir, ""); err == nil {
				t.Fatal("LinkPlayground succeeded, want component error")
			}
			if _, err := os.Lstat(linkDir); !os.IsNotExist(err) {
				t.Fatalf("link directory created on validation failure: %v", err)
			}
		})
	}
}

func TestLinkRejectsDangerousDirectories(t *testing.T) {
	pg := &Playground{DirName: "pg", Services: map[string]*Service{}}
	if _, err := LinkPlayground(pg, string(filepath.Separator), ""); err == nil {
		t.Fatal("filesystem root accepted")
	}
	home := t.TempDir()
	t.Setenv("HOME", home)
	if _, err := LinkPlayground(pg, home, ""); err == nil {
		t.Fatal("home directory accepted")
	}
	// The working directory itself is allowed now; an unowned one is still
	// protected by the ownership check.
	cwd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := LinkPlayground(pg, cwd, ""); err == nil || !strings.Contains(err.Error(), "non-empty unowned directory") {
		t.Fatalf("unowned current directory: err=%v", err)
	}
}

func TestRelinkFromInsideKeepsDirectoryAndUserFiles(t *testing.T) {
	base, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	linkDir := filepath.Join(base, "playground")
	first := &Playground{DirName: "first--1", Spec: "first", Services: map[string]*Service{
		"api": {Name: "api", HostMount: t.TempDir(), Repository: "first-api", Branch: "main"},
	}}
	if _, err := LinkPlayground(first, linkDir, ""); err != nil {
		t.Fatalf("first link: %v", err)
	}
	before, err := os.Stat(linkDir)
	if err != nil {
		t.Fatal(err)
	}
	notes := filepath.Join(linkDir, "notes.md")
	if err := os.WriteFile(notes, []byte("keep me"), 0o600); err != nil {
		t.Fatal(err)
	}

	// A fibe-agent terminal and its agent session live in this directory.
	t.Chdir(linkDir)
	secondMount := t.TempDir()
	second := &Playground{DirName: "second--2", Spec: "second", Services: map[string]*Service{
		"api": {Name: "api", HostMount: secondMount, Repository: "second-api", Branch: "main"},
	}}
	if _, err := LinkPlayground(second, linkDir, ""); err != nil {
		t.Fatalf("relink from inside: %v", err)
	}

	after, err := os.Stat(linkDir)
	if err != nil {
		t.Fatal(err)
	}
	if !os.SameFile(before, after) {
		t.Fatal("relink replaced the link directory instead of updating it in place")
	}
	if cwd, err := os.Getwd(); err != nil || cwd != linkDir {
		t.Fatalf("working directory after relink=%q err=%v", cwd, err)
	}
	if target, err := os.Readlink(filepath.Join(linkDir, "second-api")); err != nil || target != secondMount {
		t.Fatalf("new link target=%q err=%v", target, err)
	}
	if _, err := os.Lstat(filepath.Join(linkDir, "first-api")); !os.IsNotExist(err) {
		t.Fatalf("previous playground link still present, err=%v", err)
	}
	if data, err := os.ReadFile(notes); err != nil || string(data) != "keep me" {
		t.Fatalf("user file changed: data=%q err=%v", data, err)
	}
	state, err := LoadCurrentState(linkDir)
	if err != nil || state.Name != "second--2" {
		t.Fatalf("state=%#v err=%v", state, err)
	}
	entries, err := os.ReadDir(linkDir)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, entry := range entries {
		names = append(names, entry.Name())
	}
	if strings.Join(names, ",") != strings.Join([]string{currentStateFilename, linkOwnerFilename, "notes.md", "second-api"}, ",") {
		t.Fatalf("entries=%v (temporary files left behind?)", names)
	}
}

func TestRelinkRefusesToReplaceRealEntryWithLink(t *testing.T) {
	linkDir := filepath.Join(t.TempDir(), "playground")
	pg := &Playground{DirName: "pg--1", Spec: "pg", Services: map[string]*Service{
		"api": {Name: "api", HostMount: t.TempDir(), Repository: "api", Branch: "main"},
	}}
	if _, err := LinkPlayground(&Playground{DirName: "empty--1", Spec: "empty", Services: map[string]*Service{}}, linkDir, ""); err != nil {
		t.Fatal(err)
	}
	work := filepath.Join(linkDir, "api")
	if err := os.MkdirAll(work, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(work, "draft.txt"), []byte("draft"), 0o600); err != nil {
		t.Fatal(err)
	}

	if _, err := LinkPlayground(pg, linkDir, ""); err == nil || !strings.Contains(err.Error(), "not a link") {
		t.Fatalf("err=%v want refusal to replace a real directory", err)
	}
	if data, err := os.ReadFile(filepath.Join(work, "draft.txt")); err != nil || string(data) != "draft" {
		t.Fatalf("real directory changed: data=%q err=%v", data, err)
	}
}

func TestLinkRejectsSymlinkedAncestor(t *testing.T) {
	parent := t.TempDir()
	realDir := filepath.Join(parent, "real")
	if err := os.Mkdir(realDir, 0o755); err != nil {
		t.Fatal(err)
	}
	alias := filepath.Join(parent, "alias")
	if err := os.Symlink(realDir, alias); err != nil {
		t.Fatal(err)
	}
	pg := &Playground{DirName: "pg", Services: map[string]*Service{}}
	if _, err := LinkPlayground(pg, filepath.Join(alias, "playground"), ""); err == nil {
		t.Fatal("symlinked ancestor accepted")
	}
}

func TestLinkRejectsJobModeWithoutClearingTarget(t *testing.T) {
	linkDir := filepath.Join(t.TempDir(), "playground")
	if err := os.MkdirAll(linkDir, 0o755); err != nil {
		t.Fatal(err)
	}
	stalePath := filepath.Join(linkDir, "stale.txt")
	if err := os.WriteFile(stalePath, []byte("old"), 0o644); err != nil {
		t.Fatal(err)
	}

	pg := &Playground{
		DirName: "ci-fibeagent--24",
		Spec:    "ci-fibeagent",
		JobMode: true,
		Services: map[string]*Service{
			"test": {
				Name:     "test",
				JobWatch: true,
			},
		},
	}

	_, err := LinkPlayground(pg, linkDir, "")
	if err == nil {
		t.Fatal("LinkPlayground succeeded, want error")
	}
	if !strings.Contains(err.Error(), "cannot link job-mode playground") {
		t.Fatalf("error=%q want job-mode error", err.Error())
	}
	if data, err := os.ReadFile(stalePath); err != nil || string(data) != "old" {
		t.Fatalf("stale target changed, data=%q err=%v", data, err)
	}
}

func TestLinkFailsWhenTargetIsNotDirectory(t *testing.T) {
	linkDir := filepath.Join(t.TempDir(), "playground")
	if err := os.WriteFile(linkDir, []byte("not a directory"), 0o644); err != nil {
		t.Fatal(err)
	}

	pg := &Playground{DirName: "pg", Spec: "pg", Services: map[string]*Service{}}
	_, err := LinkPlayground(pg, linkDir, "")
	if err == nil {
		t.Fatal("LinkPlayground succeeded, want error")
	}
	if !strings.Contains(err.Error(), "must be a directory") {
		t.Fatalf("error=%q want directory error", err.Error())
	}
}

func TestLocalPlaygroundURLsRequireConfiguredDomain(t *testing.T) {
	t.Setenv("HOST_ROOT_DOMAIN", "")
	t.Setenv("HOST_URL_SCHEME", "https")
	pg := &Playground{
		DirName:  "demo--1",
		Services: map[string]*Service{"web": {Traefik: true, Subdomain: "demo"}},
	}
	linkDir := filepath.Join(t.TempDir(), "playground")
	if _, err := LinkPlayground(pg, linkDir, ""); err == nil || !strings.Contains(err.Error(), "Set HOST_ROOT_DOMAIN, pass --domain, set FIBE_DOMAIN") {
		t.Fatalf("link error = %v, want domain configuration guidance", err)
	}
	if _, err := os.Stat(linkDir); !os.IsNotExist(err) {
		t.Fatalf("failed link changed destination: %v", err)
	}
	if _, err := LinkPlayground(pg, linkDir, "http://app.example.com:3000"); err != nil {
		t.Fatal(err)
	}
	state, err := LoadCurrentState(linkDir)
	if err != nil {
		t.Fatal(err)
	}
	if len(state.URLs) != 1 || state.URLs[0].URL != "https://demo.app.example.com" {
		t.Fatalf("URLs = %#v, want domain from configured API hostname", state.URLs)
	}
	t.Setenv("HOST_ROOT_DOMAIN", "apps.example.com")
	if got := RootDomain("https://fibe.example.com"); got != "apps.example.com" {
		t.Fatalf("domain = %q, want Host root domain", got)
	}
}
