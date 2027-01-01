package fibe

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"testing"
)

func TestCredentialStoreIsAtomicPrivateAndReturnsCopies(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config", "credentials.json")
	store := NewCredentialStore(path)
	entry := &CredentialEntry{APIKey: "secret", Domain: "fibe.gg"}
	if err := store.SetProfile("work", entry); err != nil {
		t.Fatal(err)
	}
	entry.APIKey = "mutated"
	got, err := store.GetProfile("work")
	if err != nil || got.APIKey != "secret" {
		t.Fatalf("stored entry=%#v err=%v", got, err)
	}
	got.APIKey = "caller mutation"
	again, err := store.GetProfile("work")
	if err != nil || again.APIKey != "secret" {
		t.Fatalf("store leaked mutable entry=%#v err=%v", again, err)
	}
	info, err := os.Stat(path)
	if err != nil || info.Mode().Perm() != 0o600 {
		t.Fatalf("credential mode=%v err=%v", info.Mode().Perm(), err)
	}
	dirInfo, err := os.Stat(filepath.Dir(path))
	if err != nil || dirInfo.Mode().Perm() != 0o700 {
		t.Fatalf("credential dir mode=%v err=%v", dirInfo.Mode().Perm(), err)
	}
}

func TestCredentialStoreConcurrentUpdatesDoNotGetLost(t *testing.T) {
	store := NewCredentialStore(filepath.Join(t.TempDir(), "credentials.json"))
	var wg sync.WaitGroup
	for i := 0; i < 50; i++ {
		i := i
		wg.Add(1)
		go func() {
			defer wg.Done()
			entry := &CredentialEntry{APIKey: fmt.Sprintf("key-%d", i), Domain: fmt.Sprintf("domain-%d", i)}
			if err := store.SetProfile(fmt.Sprintf("profile-%d", i), entry); err != nil {
				t.Errorf("set profile: %v", err)
			}
		}()
	}
	wg.Wait()
	profiles, err := store.ListProfiles()
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 50; i++ {
		if profiles[fmt.Sprintf("profile-%d", i)] == nil {
			t.Fatalf("profile-%d was lost", i)
		}
	}
}

func TestAuthProfileStoreConcurrentUpdatesAndSymlinkRejection(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	store := NewAuthProfileStore(path)
	var wg sync.WaitGroup
	for i := 0; i < 50; i++ {
		i := i
		wg.Add(1)
		go func() {
			defer wg.Done()
			if err := store.SetProfile(fmt.Sprintf("profile-%d", i), fmt.Sprintf("domain-%d", i)); err != nil {
				t.Errorf("set profile: %v", err)
			}
		}()
	}
	wg.Wait()
	cfg, err := store.Load()
	if err != nil || len(cfg.Profiles) != 50 {
		t.Fatalf("profiles=%d err=%v", len(cfg.Profiles), err)
	}

	target := filepath.Join(t.TempDir(), "outside.json")
	if err := os.WriteFile(target, []byte(`{"profiles":{}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(t.TempDir(), "config.json")
	if err := os.Symlink(target, link); err != nil {
		t.Fatal(err)
	}
	linked := NewAuthProfileStore(link)
	if _, err := linked.Load(); err == nil {
		t.Fatal("symlink store was read")
	}
	if err := linked.Save(&AuthProfileConfig{}); err == nil {
		t.Fatal("symlink store was overwritten")
	}
}

func TestCredentialStoreConcurrentProcessesDoNotLoseUpdates(t *testing.T) {
	if path := os.Getenv("FIBE_STORE_HELPER_PATH"); path != "" {
		index, err := strconv.Atoi(os.Getenv("FIBE_STORE_HELPER_INDEX"))
		if err != nil {
			t.Fatal(err)
		}
		entry := &CredentialEntry{APIKey: fmt.Sprintf("key-%d", index), Domain: fmt.Sprintf("domain-%d", index)}
		if err := NewCredentialStore(path).SetProfile(fmt.Sprintf("profile-%d", index), entry); err != nil {
			t.Fatal(err)
		}
		return
	}

	path := filepath.Join(t.TempDir(), "credentials.json")
	executable, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	const processCount = 12
	type runningCommand struct {
		command *exec.Cmd
		output  *bytes.Buffer
	}
	commands := make([]runningCommand, 0, processCount)
	for i := 0; i < processCount; i++ {
		command := exec.Command(executable, "-test.run=^TestCredentialStoreConcurrentProcessesDoNotLoseUpdates$")
		command.Env = append(os.Environ(),
			"FIBE_STORE_HELPER_PATH="+path,
			"FIBE_STORE_HELPER_INDEX="+strconv.Itoa(i),
		)
		output := &bytes.Buffer{}
		command.Stdout = output
		command.Stderr = output
		if err := command.Start(); err != nil {
			t.Fatal(err)
		}
		commands = append(commands, runningCommand{command: command, output: output})
	}
	for _, running := range commands {
		if err := running.command.Wait(); err != nil {
			t.Fatalf("credential writer failed: %v\n%s", err, running.output.Bytes())
		}
	}
	profiles, err := NewCredentialStore(path).ListProfiles()
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < processCount; i++ {
		if profiles[fmt.Sprintf("profile-%d", i)] == nil {
			t.Fatalf("profile-%d was lost across concurrent processes", i)
		}
	}
}

// A sandboxed process, such as a command an AI assistant runs, may read the
// stores but not open their lock files for writing. Reads must still work;
// writes must still refuse.
func TestStoresReadWhenLockFilesAreNotWritable(t *testing.T) {
	if runtime.GOOS == "windows" || os.Geteuid() == 0 {
		t.Skip("needs POSIX permissions enforced for this user")
	}
	dir := filepath.Join(t.TempDir(), "fibe")
	credentials := NewCredentialStore(filepath.Join(dir, "credentials.json"))
	profiles := NewAuthProfileStore(filepath.Join(dir, "config.json"))
	if err := credentials.SetProfile("work", &CredentialEntry{APIKey: "secret", Domain: "https://fibe.example.net"}); err != nil {
		t.Fatal(err)
	}
	if err := profiles.SetProfile("work", "https://fibe.example.net"); err != nil {
		t.Fatal(err)
	}
	for _, lock := range []string{"credentials.json.lock", "config.json.lock"} {
		if err := os.Chmod(filepath.Join(dir, lock), 0o400); err != nil {
			t.Fatal(err)
		}
	}

	entry, err := credentials.GetProfile("work")
	if err != nil || entry == nil || entry.APIKey != "secret" {
		t.Fatalf("GetProfile = %#v, %v; want the saved key", entry, err)
	}
	if all, err := credentials.ListProfiles(); err != nil || all["work"] == nil {
		t.Fatalf("ListProfiles = %#v, %v; want the work profile", all, err)
	}
	cfg, err := profiles.Load()
	if err != nil || cfg.Profiles["work"].Domain != "https://fibe.example.net" {
		t.Fatalf("Load = %#v, %v; want the work profile", cfg, err)
	}
	if err := credentials.SetProfile("other", &CredentialEntry{APIKey: "x", Domain: "fibe.gg"}); !errors.Is(err, fs.ErrPermission) {
		t.Fatalf("SetProfile without the lock = %v, want a permission error", err)
	}
}

func TestCredentialsIgnoreDomainKeysAndAllowProfileLogin(t *testing.T) {
	filename := filepath.Join(t.TempDir(), "credentials.json")
	if err := os.WriteFile(filename, []byte(`{"domains":{"fibe.gg":{"domain":"fibe.gg","api_key":"fixture"}}}`), 0600); err != nil {
		t.Fatal(err)
	}
	store := NewCredentialStore(filename)
	for _, key := range []string{"default", "fibe.gg"} {
		if entry, err := store.GetProfile(key); err != nil || entry != nil {
			t.Fatalf("imported domain credential %q: %v", key, err)
		}
	}
	if profiles, err := store.ListProfiles(); err != nil || len(profiles) != 0 {
		t.Fatalf("imported domain list: %v", err)
	}
	if err := store.SetProfile("default", &CredentialEntry{Domain: "fibe.gg", APIKey: "current"}); err != nil {
		t.Fatal(err)
	}
	if entry, err := store.GetProfile("default"); err != nil || entry == nil || entry.APIKey != "current" {
		t.Fatalf("profile login failed: %v", err)
	}
	data, err := os.ReadFile(filename)
	if err != nil || strings.Contains(string(data), `"domains"`) {
		t.Fatalf("unexpected domain mirror: %v", err)
	}
}
