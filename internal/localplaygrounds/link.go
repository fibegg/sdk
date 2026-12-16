package localplaygrounds

import (
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"github.com/fibegg/sdk/fibe"
	"gopkg.in/yaml.v3"
)

const defaultBaseDir = "/opt/fibe/playgrounds"
const defaultLinkDir = "/app/playground"
const currentStateFilename = ".current_playground.json"
const linkOwnerFilename = ".fibe-playground-links"

// ResolveLinkDir keeps CLI, MCP and agent tools on the same selected directory.
// An explicit command argument overrides the agent's configured directory.
func ResolveLinkDir(linkDir string) string {
	if linkDir != "" {
		return linkDir
	}
	if configured := strings.TrimSpace(os.Getenv("PLAYGROUNDS_DIR")); configured != "" {
		return configured
	}
	return defaultLinkDir
}

var Views = []string{"names", "current", "repos", "urls", "mounts", "details", "summary"}

type Service struct {
	Name       string `json:"name" yaml:"name"`
	Image      string `json:"image,omitempty" yaml:"image,omitempty"`
	Traefik    bool   `json:"traefik,omitempty" yaml:"traefik,omitempty"`
	Expose     bool   `json:"expose,omitempty" yaml:"expose,omitempty"`
	Subdomain  string `json:"subdomain,omitempty" yaml:"subdomain,omitempty"`
	StartCmd   string `json:"start_cmd,omitempty" yaml:"start_cmd,omitempty"`
	HostMount  string `json:"host_mount,omitempty" yaml:"host_mount,omitempty"`
	Repository string `json:"repository,omitempty" yaml:"repository,omitempty"`
	Branch     string `json:"branch,omitempty" yaml:"branch,omitempty"`
	JobWatch   bool   `json:"job_watch,omitempty" yaml:"job_watch,omitempty"`
}

type Playground struct {
	ID       string              `json:"id,omitempty" yaml:"id,omitempty"`
	DirName  string              `json:"name" yaml:"name"`
	Path     string              `json:"path" yaml:"path"`
	Spec     string              `json:"spec" yaml:"spec"`
	JobMode  bool                `json:"job_mode,omitempty" yaml:"job_mode,omitempty"`
	Services map[string]*Service `json:"services" yaml:"services"`
}

type NameEntry struct {
	ID   string `json:"id,omitempty" yaml:"id,omitempty"`
	Name string `json:"name" yaml:"name"`
	Spec string `json:"spec" yaml:"spec"`
	Path string `json:"path" yaml:"path"`
}

type URLEntry struct {
	Service string `json:"service" yaml:"service"`
	URL     string `json:"url" yaml:"url"`
}

type MountEntry struct {
	Service    string `json:"service" yaml:"service"`
	Mount      string `json:"mount" yaml:"mount"`
	Repository string `json:"repository,omitempty" yaml:"repository,omitempty"`
	Branch     string `json:"branch,omitempty" yaml:"branch,omitempty"`
}

type RepoEntry struct {
	ID         string `json:"id,omitempty" yaml:"id,omitempty"`
	Service    string `json:"service" yaml:"service"`
	Repository string `json:"repository,omitempty" yaml:"repository,omitempty"`
	Branch     string `json:"branch,omitempty" yaml:"branch,omitempty"`
	LinkPath   string `json:"link_path" yaml:"link_path"`
	Target     string `json:"target" yaml:"target"`
	RepoRoot   string `json:"repo_root" yaml:"repo_root"`
}

type CurrentState struct {
	ID         string              `json:"id,omitempty" yaml:"id,omitempty"`
	Name       string              `json:"name" yaml:"name"`
	DirName    string              `json:"dir_name" yaml:"dir_name"`
	Path       string              `json:"path" yaml:"path"`
	Spec       string              `json:"spec" yaml:"spec"`
	LinkDir    string              `json:"link_dir" yaml:"link_dir"`
	StateFile  string              `json:"state_file" yaml:"state_file"`
	JobMode    bool                `json:"job_mode,omitempty" yaml:"job_mode,omitempty"`
	Services   map[string]*Service `json:"services" yaml:"services"`
	URLs       []URLEntry          `json:"urls" yaml:"urls"`
	Mounts     []MountEntry        `json:"mounts" yaml:"mounts"`
	Repos      []RepoEntry         `json:"repos" yaml:"repos"`
	RootDomain string              `json:"root_domain" yaml:"root_domain"`
}

type BaseDirMissingError struct {
	Path string
	Err  error
}

func (e *BaseDirMissingError) Error() string {
	return fmt.Sprintf("directory %q does not exist; set HOST_ROOT to the Host root or playgrounds directory", e.Path)
}

func (e *BaseDirMissingError) Unwrap() error {
	return e.Err
}

func (e *BaseDirMissingError) ErrorCode() string {
	return "LOCAL_PLAYGROUNDS_DIR_MISSING"
}

func (e *BaseDirMissingError) ErrorStatus() int {
	return 404
}

func (e *BaseDirMissingError) ErrorDetails() map[string]any {
	return map[string]any{"path": e.Path}
}

func BaseDir() string {
	if v := strings.TrimSpace(os.Getenv("HOST_ROOT")); v != "" {
		return resolveHostRoot(v)
	}
	return defaultBaseDir
}

func RootDomain(apiBaseURL string) string {
	if domain := strings.TrimSpace(os.Getenv("HOST_ROOT_DOMAIN")); domain != "" {
		return domain
	}
	u, err := url.Parse(apiBaseURL)
	if err != nil {
		return ""
	}
	return u.Hostname()
}

func Scan(baseDir string) ([]Playground, error) {
	entries, err := os.ReadDir(baseDir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, &BaseDirMissingError{Path: baseDir, Err: err}
		}
		return nil, err
	}

	var playgrounds []Playground
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		ymlPath := filepath.Join(baseDir, entry.Name(), "compose.yml")
		// #nosec G304 -- ymlPath is derived from a validated regular entry beneath the configured base directory.
		data, err := os.ReadFile(ymlPath)
		if err != nil {
			continue
		}
		pg := parseCompose(entry.Name(), filepath.Join(baseDir, entry.Name()), data)
		playgrounds = append(playgrounds, pg)
	}
	sort.Slice(playgrounds, func(i, j int) bool {
		return playgrounds[i].DirName < playgrounds[j].DirName
	})
	return playgrounds, nil
}

func resolveHostRoot(root string) string {
	root = filepath.Clean(root)
	if filepath.Base(root) == "playgrounds" || hasComposeProjectDirs(root) {
		return root
	}
	dir, err := os.OpenRoot(root)
	if err != nil {
		return root
	}
	defer func() { _ = dir.Close() }()
	if info, err := dir.Stat("playgrounds"); err == nil && info.IsDir() {
		return filepath.Join(root, "playgrounds")
	}
	return root
}

func hasComposeProjectDirs(root string) bool {
	entries, err := os.ReadDir(root)
	if err != nil {
		return false
	}
	dir, err := os.OpenRoot(root)
	if err != nil {
		return false
	}
	defer func() { _ = dir.Close() }()
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		if _, err := dir.Stat(filepath.Join(entry.Name(), "compose.yml")); err == nil {
			return true
		}
	}
	return false
}

func Find(playgrounds []Playground, target string) (*Playground, error) {
	target = strings.TrimSpace(target)
	if target == "" {
		return nil, fmt.Errorf("required playground selector not set")
	}

	if isNumeric(target) {
		if pg := findByID(playgrounds, target); pg != nil {
			return pg, nil
		}
		if matches := exactNameMatches(playgrounds, target); len(matches) == 1 {
			return matches[0], nil
		} else if len(matches) > 1 {
			return nil, ambiguousError(target, matches)
		}
		return nil, fmt.Errorf("no playground found matching '%s' (list them with: fibe local playgrounds info --view names)", target)
	}

	if matches := exactNameMatches(playgrounds, target); len(matches) == 1 {
		return matches[0], nil
	} else if len(matches) > 1 {
		return nil, ambiguousError(target, matches)
	}

	if matches := exactSpecMatches(playgrounds, target); len(matches) == 1 {
		return matches[0], nil
	} else if len(matches) > 1 {
		return nil, ambiguousError(target, matches)
	}

	if matches := bareNameMatches(playgrounds, target); len(matches) == 1 {
		return matches[0], nil
	} else if len(matches) > 1 {
		return nil, ambiguousError(target, matches)
	}

	if matches := specPrefixMatches(playgrounds, target); len(matches) == 1 {
		return matches[0], nil
	} else if len(matches) > 1 {
		return nil, ambiguousError(target, matches)
	}

	return nil, fmt.Errorf("no playground found matching '%s' (list them with: fibe local playgrounds info --view names)", target)
}

func Names(playgrounds []Playground) []NameEntry {
	items := make([]NameEntry, 0, len(playgrounds))
	for _, pg := range playgrounds {
		if pg.JobMode || !hasMountableService(pg) {
			continue
		}
		items = append(items, NameEntry{
			ID:   pg.ID,
			Name: pg.DirName,
			Spec: pg.Spec,
			Path: pg.Path,
		})
	}
	return items
}

func hasMountableService(pg Playground) bool {
	for _, svc := range pg.Services {
		if svc.HostMount != "" {
			return true
		}
	}
	return false
}

func URLs(pg *Playground, rootDomain string) ([]URLEntry, error) {
	scheme := URLScheme()
	seen := make(map[string]bool)
	var entries []URLEntry
	for _, name := range serviceNames(pg.Services) {
		svc := pg.Services[name]
		if svc.Traefik && svc.Subdomain != "" {
			if rootDomain == "" {
				return nil, fmt.Errorf("no Playground domain configured. Set HOST_ROOT_DOMAIN, pass --domain, set FIBE_DOMAIN, or select a profile with a saved domain")
			}
			fullURL := scheme + "://" + svc.Subdomain + "." + rootDomain
			if !seen[fullURL] {
				seen[fullURL] = true
				entries = append(entries, URLEntry{Service: name, URL: fullURL})
			}
		}
	}
	return entries, nil
}

func Mounts(pg *Playground) []MountEntry {
	var entries []MountEntry
	for _, name := range serviceNames(pg.Services) {
		svc := pg.Services[name]
		if svc.HostMount == "" {
			continue
		}
		entries = append(entries, MountEntry{
			Service:    name,
			Mount:      svc.HostMount,
			Repository: svc.Repository,
			Branch:     svc.Branch,
		})
	}
	return entries
}

func URLScheme() string {
	if v := strings.TrimSpace(os.Getenv("HOST_URL_SCHEME")); v != "" {
		return strings.TrimSuffix(strings.ToLower(v), "://")
	}
	return "https"
}

func CurrentStatePath(linkDir string) string {
	linkDir = ResolveLinkDir(linkDir)
	return filepath.Join(linkDir, currentStateFilename)
}

func LoadCurrentState(linkDir string) (*CurrentState, error) {
	path := CurrentStatePath(linkDir)
	// #nosec G304 -- path is the fixed state filename beneath the validated link directory.
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var state CurrentState
	if err := json.Unmarshal(data, &state); err != nil {
		return nil, err
	}
	return &state, nil
}

func View(playgrounds []Playground, view, selector, rootDomain, linkDir string) (any, error) {
	switch view {
	case "names":
		if strings.TrimSpace(selector) != "" {
			return nil, fmt.Errorf("view 'names' does not accept a playground selector")
		}
		return Names(playgrounds), nil
	case "current":
		if strings.TrimSpace(selector) != "" {
			return nil, fmt.Errorf("view 'current' does not accept a playground selector")
		}
		return LoadCurrentState(linkDir)
	case "repos":
		if strings.TrimSpace(selector) != "" {
			return nil, fmt.Errorf("view 'repos' does not accept a playground selector")
		}
		state, err := LoadCurrentState(linkDir)
		if err != nil {
			return nil, err
		}
		return state.Repos, nil
	case "urls":
		pg, err := Find(playgrounds, selector)
		if err != nil {
			return nil, err
		}
		return URLs(pg, rootDomain)
	case "mounts":
		pg, err := Find(playgrounds, selector)
		if err != nil {
			return nil, err
		}
		return Mounts(pg), nil
	case "details":
		pg, err := Find(playgrounds, selector)
		if err != nil {
			return nil, err
		}
		return pg, nil
	case "summary":
		if strings.TrimSpace(selector) != "" {
			pg, err := Find(playgrounds, selector)
			if err != nil {
				return nil, err
			}
			urls, _ := URLs(pg, rootDomain)
			mounts := Mounts(pg)
			out := map[string]any{
				"playground": pg,
				"urls":       urls,
				"mounts":     mounts,
			}
			if state, err := LoadCurrentState(linkDir); err == nil && state != nil {
				out["current"] = state
				if state.DirName == pg.DirName || (state.ID != "" && state.ID == pg.ID) {
					out["repos"] = state.Repos
				}
			}
			return out, nil
		}
		out := map[string]any{
			"names": Names(playgrounds),
		}
		if state, err := LoadCurrentState(linkDir); err == nil && state != nil {
			out["current"] = state
			out["repos"] = state.Repos
			out["urls"] = state.URLs
			out["mounts"] = state.Mounts
		}
		return out, nil
	default:
		return nil, fmt.Errorf("unknown local playground view %q (valid: %s)", view, strings.Join(Views, ", "))
	}
}

func Link(target, linkDir, apiBaseURL string) (*fibe.GreenfieldLinkResult, error) {
	linkDir = ResolveLinkDir(linkDir)
	playgrounds, err := Scan(BaseDir())
	if err != nil {
		return nil, err
	}
	pg, err := Find(playgrounds, target)
	if err != nil {
		return nil, err
	}
	return LinkPlayground(pg, linkDir, apiBaseURL)
}

func LinkPlayground(pg *Playground, linkDir, apiBaseURL string) (*fibe.GreenfieldLinkResult, error) {
	linkDir = ResolveLinkDir(linkDir)
	if pg.JobMode {
		return nil, fmt.Errorf("cannot link job-mode playground %s", pg.DirName)
	}
	rootDomain := RootDomain(apiBaseURL)
	urls, err := URLs(pg, rootDomain)
	if err != nil {
		return nil, err
	}
	existed, err := prepareLinkDir(linkDir)
	if err != nil {
		return nil, err
	}

	var mountable []*Service
	for _, name := range serviceNames(pg.Services) {
		svc := pg.Services[name]
		if svc.HostMount != "" {
			if err := validateLinkComponent("repository", svc.Repository); err != nil {
				return nil, err
			}
			if err := validateLinkComponent("branch", svc.Branch); err != nil {
				return nil, err
			}
			mountable = append(mountable, svc)
		}
	}

	branches := make(map[string]bool)
	for _, svc := range mountable {
		branches[svc.Branch] = true
	}
	appendBranch := len(branches) > 1

	result := &fibe.GreenfieldLinkResult{
		LinkDir:    linkDir,
		Playground: pg.DirName,
		StateFile:  CurrentStatePath(linkDir),
	}
	created := make(map[string]string)
	linkNames := make([]string, 0, len(mountable))
	for _, svc := range mountable {
		symlinkName := svc.Repository
		if symlinkName == "" {
			symlinkName = "default"
		}
		if appendBranch && svc.Branch != "" {
			symlinkName = symlinkName + "-" + svc.Branch
		}
		if target, ok := created[symlinkName]; ok {
			if target == svc.HostMount {
				continue
			}
			return nil, fmt.Errorf("link name %q resolves to multiple mount targets", symlinkName)
		}
		created[symlinkName] = svc.HostMount
		linkNames = append(linkNames, symlinkName)
		symlinkPath := filepath.Join(linkDir, symlinkName)
		result.Links = append(result.Links, fibe.GreenfieldLinkedPath{
			Name:       symlinkName,
			Path:       symlinkPath,
			Target:     svc.HostMount,
			Service:    svc.Name,
			Repository: svc.Repository,
			Branch:     svc.Branch,
		})
	}

	state := currentStateFromLinks(pg, linkDir, result.StateFile, result.Links)
	state.URLs = urls
	state.RootDomain = rootDomain
	data, err := json.MarshalIndent(state, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("failed to serialize state file: %w", err)
	}

	if existed {
		// Agent terminals, agent sessions and file watchers hold the existing
		// directory open, so it is updated in place rather than replaced.
		if err := relinkInPlace(linkDir, linkNames, result.Links, append(data, '\n')); err != nil {
			return nil, err
		}
		return result, nil
	}

	parent := filepath.Dir(linkDir)
	staged, err := os.MkdirTemp(parent, "."+filepath.Base(linkDir)+".staged-")
	if err != nil {
		return nil, fmt.Errorf("failed to stage target directory: %w", err)
	}
	keepStaged := false
	defer func() {
		if !keepStaged {
			_ = os.RemoveAll(staged)
		}
	}()
	// #nosec G302 -- staged is a directory and 0700 is deliberately restrictive.
	if err := os.Chmod(staged, 0o700); err != nil {
		return nil, fmt.Errorf("failed to set staged directory permissions: %w", err)
	}
	if err := os.WriteFile(filepath.Join(staged, linkOwnerFilename), []byte("managed by fibe local playground linking\n"), 0o600); err != nil {
		return nil, fmt.Errorf("failed to write ownership marker: %w", err)
	}
	for i, link := range result.Links {
		if err := os.Symlink(link.Target, filepath.Join(staged, linkNames[i])); err != nil {
			return nil, fmt.Errorf("failed to create symlink %s -> %s: %w", link.Path, link.Target, err)
		}
	}
	if err := os.WriteFile(filepath.Join(staged, currentStateFilename), append(data, '\n'), 0o600); err != nil {
		return nil, fmt.Errorf("failed to write state file: %w", err)
	}
	if err := syncDirectory(staged); err != nil {
		return nil, fmt.Errorf("failed to sync staged directory: %w", err)
	}
	if err := os.Rename(staged, linkDir); err != nil {
		return nil, fmt.Errorf("failed to install link directory: %w", err)
	}
	keepStaged = true
	if err := syncDirectory(parent); err != nil {
		return nil, fmt.Errorf("failed to sync installed link directory: %w", err)
	}
	return result, nil
}

// relinkInPlace swaps each link with a rename of its own and writes the state
// file last, so a reader sees every link name either old or new and a
// consistent state file. Only symlinks are added or removed; regular files and
// directories in the link directory are never touched.
func relinkInPlace(linkDir string, names []string, links []fibe.GreenfieldLinkedPath, state []byte) error {
	if err := replaceFileInPlace(linkDir, linkOwnerFilename, []byte("managed by fibe local playground linking\n")); err != nil {
		return fmt.Errorf("failed to write ownership marker: %w", err)
	}
	wanted := make(map[string]bool, len(names))
	for i, name := range names {
		wanted[name] = true
		final := filepath.Join(linkDir, name)
		if info, err := os.Lstat(final); err == nil && info.Mode()&os.ModeSymlink == 0 {
			return fmt.Errorf("refusing to replace %s: it is not a link", final)
		} else if err != nil && !os.IsNotExist(err) {
			return fmt.Errorf("failed to inspect %s: %w", final, err)
		}
		temporary := filepath.Join(linkDir, "."+name+".fibe-link-"+strconv.Itoa(os.Getpid()))
		if err := os.Remove(temporary); err != nil && !os.IsNotExist(err) {
			return fmt.Errorf("failed to clear temporary link %s: %w", temporary, err)
		}
		if err := os.Symlink(links[i].Target, temporary); err != nil {
			return fmt.Errorf("failed to create symlink %s -> %s: %w", final, links[i].Target, err)
		}
		if err := os.Rename(temporary, final); err != nil {
			_ = os.Remove(temporary)
			return fmt.Errorf("failed to install symlink %s: %w", final, err)
		}
	}

	entries, err := os.ReadDir(linkDir)
	if err != nil {
		return fmt.Errorf("failed to read link directory %s: %w", linkDir, err)
	}
	for _, entry := range entries {
		if entry.Type()&os.ModeSymlink == 0 || wanted[entry.Name()] {
			continue
		}
		if err := os.Remove(filepath.Join(linkDir, entry.Name())); err != nil && !os.IsNotExist(err) {
			return fmt.Errorf("failed to remove previous link %s: %w", entry.Name(), err)
		}
	}

	if err := replaceFileInPlace(linkDir, currentStateFilename, state); err != nil {
		return fmt.Errorf("failed to write state file: %w", err)
	}
	return syncDirectory(linkDir)
}

func replaceFileInPlace(dir, name string, data []byte) error {
	temporary, err := os.CreateTemp(dir, "."+name+".tmp-")
	if err != nil {
		return err
	}
	defer os.Remove(temporary.Name())
	if _, err := temporary.Write(data); err != nil {
		_ = temporary.Close()
		return err
	}
	if err := temporary.Sync(); err != nil {
		_ = temporary.Close()
		return err
	}
	if err := temporary.Close(); err != nil {
		return err
	}
	return os.Rename(temporary.Name(), filepath.Join(dir, name))
}

func currentStateFromLinks(pg *Playground, linkDir, stateFile string, links []fibe.GreenfieldLinkedPath) CurrentState {
	repos := make([]RepoEntry, 0, len(links))
	for _, link := range links {
		repoRoot := findGitRoot(link.Target)
		if repoRoot == "" {
			repoRoot = link.Target
		}
		repos = append(repos, RepoEntry{
			ID:         link.Name,
			Service:    link.Service,
			Repository: link.Repository,
			Branch:     link.Branch,
			LinkPath:   link.Path,
			Target:     link.Target,
			RepoRoot:   repoRoot,
		})
	}
	return CurrentState{
		ID:        pg.ID,
		Name:      pg.DirName,
		DirName:   pg.DirName,
		Path:      pg.Path,
		Spec:      pg.Spec,
		LinkDir:   linkDir,
		StateFile: stateFile,
		JobMode:   pg.JobMode,
		Services:  pg.Services,
		Mounts:    Mounts(pg),
		Repos:     repos,
	}
}

func findGitRoot(start string) string {
	current := filepath.Clean(start)
	for {
		if _, err := os.Stat(filepath.Join(current, ".git")); err == nil {
			return current
		}
		parent := filepath.Dir(current)
		if parent == current {
			return ""
		}
		current = parent
	}
}

func prepareLinkDir(linkDir string) (bool, error) {
	abs, err := filepath.Abs(linkDir)
	if err != nil {
		return false, fmt.Errorf("failed to resolve target directory %s: %w", linkDir, err)
	}
	linkDir = filepath.Clean(abs)
	if filepath.Dir(linkDir) == linkDir {
		return false, fmt.Errorf("refusing to use filesystem root %s as a link directory", linkDir)
	}
	if home, err := os.UserHomeDir(); err == nil && sameCleanPath(linkDir, home) {
		return false, fmt.Errorf("refusing to use home directory %s as a link directory", linkDir)
	}
	if err := rejectSymlinkedAncestors(linkDir); err != nil {
		return false, err
	}
	if err := os.MkdirAll(filepath.Dir(linkDir), 0o700); err != nil {
		return false, fmt.Errorf("failed to create target parent %s: %w", filepath.Dir(linkDir), err)
	}
	if err := rejectSymlinkedAncestors(filepath.Dir(linkDir)); err != nil {
		return false, err
	}

	info, err := os.Lstat(linkDir)
	if err != nil {
		if os.IsNotExist(err) {
			return false, nil
		}
		return false, fmt.Errorf("failed to inspect target directory %s: %w", linkDir, err)
	}

	if info.Mode()&os.ModeSymlink != 0 {
		return false, fmt.Errorf("target path %s must be a directory, got symlink", linkDir)
	}
	if !info.IsDir() {
		return false, fmt.Errorf("target path %s must be a directory", linkDir)
	}

	entries, err := os.ReadDir(linkDir)
	if err != nil {
		return false, fmt.Errorf("failed to read target directory %s: %w", linkDir, err)
	}
	if len(entries) == 0 {
		return true, nil
	}
	if marker, err := os.Lstat(filepath.Join(linkDir, linkOwnerFilename)); err == nil && marker.Mode().IsRegular() {
		return true, nil
	}
	for _, entry := range entries {
		if entry.Name() == currentStateFilename && entry.Type().IsRegular() {
			continue
		}
		if entry.Type()&os.ModeSymlink != 0 {
			continue
		}
		return false, fmt.Errorf("refusing to replace non-empty unowned directory %s (unexpected entry %s)", linkDir, entry.Name())
	}
	return true, nil
}

func validateLinkComponent(label, value string) error {
	if value == "" {
		return nil
	}
	if value == "." || value == ".." || filepath.IsAbs(value) || filepath.Base(value) != value || strings.ContainsAny(value, `/\\`) {
		return fmt.Errorf("invalid %s link component %q", label, value)
	}
	return nil
}

func rejectSymlinkedAncestors(path string) error {
	path = filepath.Clean(path)
	var paths []string
	for current := path; ; current = filepath.Dir(current) {
		paths = append(paths, current)
		if filepath.Dir(current) == current {
			break
		}
	}
	for i := len(paths) - 1; i >= 0; i-- {
		info, err := os.Lstat(paths[i])
		if os.IsNotExist(err) {
			continue
		}
		if err != nil {
			return fmt.Errorf("failed to inspect target ancestor %s: %w", paths[i], err)
		}
		if info.Mode()&os.ModeSymlink != 0 {
			// macOS exposes standard temporary paths such as /var and /tmp as
			// root-level aliases. They are controlled by the operating system;
			// reject symlinks at every user-controlled depth below them.
			parent := filepath.Dir(paths[i])
			if filepath.Dir(parent) == parent {
				continue
			}
			return fmt.Errorf("target directory has symlinked ancestor %s", paths[i])
		}
		if i > 0 && !info.IsDir() {
			return fmt.Errorf("target ancestor %s is not a directory", paths[i])
		}
	}
	return nil
}

func syncDirectory(path string) error {
	// #nosec G304 -- path is a validated link directory or its parent, fsynced after a rename.
	dir, err := os.Open(path)
	if err != nil {
		return err
	}
	defer dir.Close()
	return dir.Sync()
}

func sameCleanPath(left, right string) bool {
	leftAbs, leftErr := filepath.Abs(left)
	rightAbs, rightErr := filepath.Abs(right)
	return leftErr == nil && rightErr == nil && filepath.Clean(leftAbs) == filepath.Clean(rightAbs)
}

func parseCompose(dirName, dirPath string, data []byte) Playground {
	pg := Playground{
		DirName:  dirName,
		Path:     dirPath,
		Spec:     dirName,
		Services: map[string]*Service{},
	}

	var doc map[string]any
	if err := yaml.Unmarshal(data, &doc); err != nil {
		return pg
	}

	pg.JobMode = composeJobMode(doc)
	services := asMap(doc["services"])
	for _, svcName := range sortedMapKeys(services) {
		svcMap := asMap(services[svcName])
		labels := normalizeLabels(svcMap["labels"])
		service := &Service{
			Name:      svcName,
			Image:     scalarString(svcMap["image"]),
			Traefik:   truthy(labels["traefik.enable"]),
			Expose:    labelExists(labels, "fibe.gg/port"),
			Subdomain: labels["fibe.gg/subdomain"],
			StartCmd:  trimCommand(labels["fibe.gg/start_command"]),
			JobWatch:  truthy(labels["fibe.gg/job_watch"]),
		}
		if pg.Spec == dirName {
			if spec := labels["fibe.gg/spec"]; spec != "" {
				pg.Spec = spec
			}
		}
		if pg.ID == "" {
			if playgroundName := labels["fibe.gg/playground"]; playgroundName != "" {
				pg.ID = trailingID(playgroundName)
			}
		}
		for _, volume := range volumeSources(svcMap["volumes"]) {
			setMount(service, volume)
			if service.HostMount != "" {
				break
			}
		}
		pg.Services[svcName] = service
	}
	if id := trailingID(dirName); id != "" {
		pg.ID = id
	}
	return pg
}

func composeJobMode(doc map[string]any) bool {
	// Job watching belongs to a service (including setup services in long-running
	// Playgrounds). Only runtime metadata identifies the whole project as a Task.
	namespace := asMap(doc["x-fibe.gg"])
	metadata := asMap(namespace["metadata"])
	return truthy(scalarString(metadata["job_mode"])) || truthy(scalarString(namespace["job_mode"]))
}

func asMap(value any) map[string]any {
	out := map[string]any{}
	switch typed := value.(type) {
	case map[string]any:
		return typed
	case map[any]any:
		for key, val := range typed {
			out[fmt.Sprint(key)] = val
		}
	}
	return out
}

func normalizeLabels(value any) map[string]string {
	labels := map[string]string{}
	switch typed := value.(type) {
	case map[string]any:
		for key, val := range typed {
			labels[key] = scalarString(val)
		}
	case map[any]any:
		for key, val := range typed {
			labels[fmt.Sprint(key)] = scalarString(val)
		}
	case []any:
		for _, item := range typed {
			label := scalarString(item)
			if label == "" {
				continue
			}
			key, val, ok := strings.Cut(label, "=")
			if !ok {
				key, val, ok = strings.Cut(label, ":")
			}
			if ok {
				labels[strings.TrimSpace(key)] = strings.TrimSpace(val)
			}
		}
	case []string:
		for _, label := range typed {
			key, val, ok := strings.Cut(label, "=")
			if !ok {
				key, val, ok = strings.Cut(label, ":")
			}
			if ok {
				labels[strings.TrimSpace(key)] = strings.TrimSpace(val)
			}
		}
	}
	return labels
}

func volumeSources(value any) []string {
	var out []string
	switch typed := value.(type) {
	case []any:
		for _, item := range typed {
			if source := volumeSource(item); source != "" {
				out = append(out, source)
			}
		}
	case []string:
		for _, item := range typed {
			if source := volumeSource(item); source != "" {
				out = append(out, source)
			}
		}
	}
	return out
}

func volumeSource(value any) string {
	switch typed := value.(type) {
	case string:
		source, _, _ := strings.Cut(strings.TrimSpace(typed), ":")
		return strings.Trim(source, `"'`)
	case map[string]any:
		return scalarString(typed["source"])
	case map[any]any:
		return scalarString(typed["source"])
	}
	return ""
}

func scalarString(value any) string {
	switch typed := value.(type) {
	case nil:
		return ""
	case string:
		return typed
	case bool:
		if typed {
			return "true"
		}
		return "false"
	case int:
		return strconv.Itoa(typed)
	case int64:
		return strconv.FormatInt(typed, 10)
	case float64:
		return strconv.FormatFloat(typed, 'f', -1, 64)
	default:
		return fmt.Sprint(typed)
	}
}

func trimCommand(cmd string) string {
	cmd = strings.TrimSpace(cmd)
	cmd = strings.TrimLeft(cmd, `"'`)
	cmd = strings.TrimRight(cmd, `"'`)
	return cmd
}

func truthy(value string) bool {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "true", "1", "yes", "on":
		return true
	}
	return false
}

func labelExists(labels map[string]string, key string) bool {
	value, ok := labels[key]
	return ok && strings.TrimSpace(value) != "false"
}

func setMount(service *Service, hostPath string) {
	repositoriesIdx := strings.Index(hostPath, "/repositories/")
	if repositoriesIdx == -1 {
		return
	}
	relative := hostPath[repositoriesIdx+len("/repositories/"):]
	parts := strings.SplitN(relative, "/", 3)
	if len(parts) < 2 {
		return
	}
	service.HostMount = hostPath
	rawRepository := parts[0]
	repositoryParts := strings.Split(rawRepository, "--")
	if len(repositoryParts) >= 3 {
		service.Repository = strings.Join(repositoryParts[1:len(repositoryParts)-1], "--")
	} else {
		service.Repository = rawRepository
	}
	service.Branch = parts[1]
}

func trailingID(name string) string {
	idx := strings.LastIndex(name, "--")
	if idx == -1 || idx+2 >= len(name) {
		return ""
	}
	id := name[idx+2:]
	if !isNumeric(id) {
		return ""
	}
	return id
}

func isNumeric(value string) bool {
	if value == "" {
		return false
	}
	for _, r := range value {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

func findByID(playgrounds []Playground, target string) *Playground {
	for i := range playgrounds {
		if playgrounds[i].ID == target {
			return &playgrounds[i]
		}
	}
	return nil
}

func exactNameMatches(playgrounds []Playground, target string) []*Playground {
	var matches []*Playground
	for i := range playgrounds {
		if playgrounds[i].DirName == target {
			matches = append(matches, &playgrounds[i])
		}
	}
	return matches
}

func exactSpecMatches(playgrounds []Playground, target string) []*Playground {
	var matches []*Playground
	for i := range playgrounds {
		if playgrounds[i].Spec == target {
			matches = append(matches, &playgrounds[i])
		}
	}
	return matches
}

func bareNameMatches(playgrounds []Playground, target string) []*Playground {
	var matches []*Playground
	for i := range playgrounds {
		if id := trailingID(playgrounds[i].DirName); id != "" && playgrounds[i].DirName == target+"--"+id {
			matches = append(matches, &playgrounds[i])
		}
	}
	return matches
}

func specPrefixMatches(playgrounds []Playground, target string) []*Playground {
	var matches []*Playground
	for i := range playgrounds {
		if strings.HasPrefix(playgrounds[i].Spec, target) {
			matches = append(matches, &playgrounds[i])
		}
	}
	return matches
}

func ambiguousError(target string, matches []*Playground) error {
	candidates := make([]string, 0, len(matches))
	for _, pg := range matches {
		label := pg.DirName
		if pg.Spec != "" {
			label += " (spec: " + pg.Spec
			if pg.ID != "" {
				label += ", id: " + pg.ID
			}
			label += ")"
		}
		candidates = append(candidates, label)
	}
	sort.Strings(candidates)
	return fmt.Errorf("multiple playgrounds found matching '%s': %s", target, strings.Join(candidates, ", "))
}

func serviceNames(services map[string]*Service) []string {
	names := make([]string, 0, len(services))
	for name := range services {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

func sortedMapKeys(values map[string]any) []string {
	keys := make([]string, 0, len(values))
	for key := range values {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}
