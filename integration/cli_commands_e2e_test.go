package integration

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/fibegg/sdk/fibe"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var (
	cliBinPath string
	cliBinDir  string
	cliBinErr  error
	cliBinOnce sync.Once
)

func initCLIBin(t *testing.T) {
	t.Helper()
	cliBinOnce.Do(func() {
		// The harness can build the CLI once from the same SDK source as the test binary.
		if cliBinPath = os.Getenv("FIBE_E2E_CLI_BIN"); cliBinPath != "" {
			if !filepath.IsAbs(cliBinPath) {
				cliBinErr = fmt.Errorf("FIBE_E2E_CLI_BIN must be an absolute path")
			}
			return
		}
		// Each process owns its build output, including when pooled shards run together.
		cliBinDir, cliBinErr = os.MkdirTemp("", "fibe-cli-e2e-")
		if cliBinErr != nil {
			return
		}
		cliBinPath = filepath.Join(cliBinDir, "fibe")
		cmd := exec.Command("go", "build", "-o", cliBinPath, "../cmd/fibe")
		out, err := cmd.CombinedOutput()
		if err != nil {
			cliBinErr = fmt.Errorf("build fibe CLI: %w\n%s", err, out)
		}
	})
	requireNoError(t, cliBinErr)
}

func runCompiledCLI(t *testing.T, args ...string) (string, error) {
	t.Helper()
	return runCompiledCLIWithStdin(t, "", args...)
}

func runCompiledCLIWithStdin(t *testing.T, stdin string, args ...string) (string, error) {
	t.Helper()
	// Force JSON output explicitly via flag to avoid any env var ignorance
	cmdArgs := append(cliAuthArgs(t), args...)
	cmdArgs = append(cmdArgs, "--output", "json")
	initCLIBin(t)
	commandCtx, cancel := ctxTimeout(90 * time.Second)
	defer cancel()
	cmd := exec.CommandContext(commandCtx, cliBinPath, cmdArgs...)
	cmd.Env = append(os.Environ(), "FIBE_OUTPUT=json")
	if stdin != "" {
		cmd.Stdin = strings.NewReader(stdin)
	}
	out, err := cmd.CombinedOutput()
	requireNoError(t, commandCtx.Err(), "run test CLI")
	return string(out), err
}

func parseResourceID(t *testing.T, jsonOutput string) int64 {
	var v map[string]interface{}
	err := json.Unmarshal([]byte(jsonOutput), &v)
	require.NoError(t, err, "failed to parse json output: %s", jsonOutput)
	idFloat, ok := v["id"].(float64)
	require.True(t, ok, "id field missing or not float64 in: %s", jsonOutput)
	return int64(idFloat)
}

func TestCLI_E2E_Commands(t *testing.T) {
	t.Parallel()
	userClient(t) // Ensure server is up and env vars are set

	webhookURL := "https://sdk-cli-webhook.invalid/" + uniqueName("hook")
	tests := []struct {
		name          string
		resource      string
		createCmdName string
		updateCmdName string
		createArgs    []string
		updateArgs    []string
		missingArgErr string
		cleanupDelete bool
		deleteArgs    []string
		skipGet       bool
	}{
		{
			name:          "secrets",
			resource:      "secrets",
			createCmdName: "create",
			updateCmdName: "update",
			createArgs:    []string{"--key", uniqueName("key"), "--value", "testval"},
			updateArgs:    []string{"--value", "newval"},
			missingArgErr: "required field 'key' not set",
			cleanupDelete: true,
		},
		{
			name:          "webhooks",
			resource:      "webhooks",
			createCmdName: "create",
			updateCmdName: "update",
			createArgs:    []string{"--url", webhookURL, "--event", "artefact.created", "--secret", "webhook_secret_key_123"},
			updateArgs:    []string{"--url", webhookURL + "-updated"},
			missingArgErr: "required field 'url' not set",
			cleanupDelete: true,
		},
		{
			name:          "job-env",
			resource:      "job-env",
			createCmdName: "set",
			updateCmdName: "update",
			createArgs:    []string{strings.ReplaceAll(uniqueName("ENV_VAR"), "-", "_") + "=123"},
			updateArgs:    []string{"--value", "456"},
			missingArgErr: "accepts 1 arg",
			cleanupDelete: true,
		},
		{
			name:          "api-keys",
			resource:      "api-keys",
			createCmdName: "create",
			updateCmdName: "update",
			createArgs:    []string{"--label", uniqueName("test-key"), "--scope", "agents:read"},
			updateArgs:    nil, // api-keys don't have update
			missingArgErr: "required field 'label' not set",
			cleanupDelete: true,
			skipGet:       true,
		},
		{
			name:          "templates",
			resource:      "templates",
			createCmdName: "create",
			updateCmdName: "update",
			createArgs:    []string{"--name", uniqueName("test-template"), "--body", "version: '3'", "--description", "cli test description long enough"},
			updateArgs:    []string{"--name", uniqueName("test-template-renamed")},
			missingArgErr: "required field 'name' not set",
			cleanupDelete: true,
			deleteArgs:    []string{"--yes"},
		},
	}

	for _, tc := range tests {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			switch tc.name {
			case "secrets", "webhooks", "job-env", "templates":
				requireEnterprise(t, "Case-level review: retained core operations remain enabled; Vault, Audit Logs, Tasks/job mode, catalogue administration, outgoing webhooks, Gitea and fixtures requiring them are Enterprise.")
			}
			t.Parallel()

			out, err := runCompiledCLI(t, tc.resource, tc.createCmdName)
			require.Error(t, err)
			assert.True(t, strings.Contains(out, tc.missingArgErr) || strings.Contains(out, "required") || strings.Contains(out, "expected KEY=VALUE"), "output should complain about missing args: %s", out)

			createCmd := append([]string{tc.resource, tc.createCmdName}, tc.createArgs...)
			out, err = runCompiledCLI(t, createCmd...)
			require.NoError(t, err, "failed to create: %s", out)

			id := parseResourceID(t, out)

			if !tc.skipGet {
				out, err = runCompiledCLI(t, tc.resource, "get", strconv.FormatInt(id, 10))
				require.NoError(t, err, "failed to get: %s", out)
				assert.Contains(t, out, `"id"`)
			}

			out, err = runCompiledCLI(t, tc.resource, "list")
			require.NoError(t, err, "failed to list: %s", out)

			if tc.updateArgs != nil {
				updateCmd := append([]string{tc.resource, tc.updateCmdName, strconv.FormatInt(id, 10)}, tc.updateArgs...)
				out, err = runCompiledCLI(t, updateCmd...)
				require.NoError(t, err, "failed to update: %s", out)
			}

			if tc.cleanupDelete {
				deleteCmd := append([]string{tc.resource, "delete", strconv.FormatInt(id, 10)}, tc.deleteArgs...)
				out, err = runCompiledCLI(t, deleteCmd...)
				require.NoError(t, err, "failed to delete: %s", out)
			}
		})
	}
}

// TestCLI_E2E_ComplexCommands requires a real Host for playgrounds and tasks,
// and a Gitea provider fixture for repositories and gitea_repos.
func TestCLI_E2E_ComplexCommands(t *testing.T) {
	t.Parallel()
	c := userClient(t)

	t.Run("playgrounds", func(t *testing.T) {
		t.Parallel()
		specID, hostID := setupPlaygroundDeps(t, c)

		out, err := runCompiledCLI(t, "playgrounds", "create")
		require.Error(t, err)
		assert.True(t, strings.Contains(out, "required field 'name' not set") || strings.Contains(out, "required"), "expected name error: %s", out)

		pgName := uniqueName("cli-e2e-pg")
		createArgs := []string{"playgrounds", "create", "--name", pgName, "--spec", strconv.FormatInt(specID, 10)}
		if hostID > 0 {
			createArgs = append(createArgs, "--host", strconv.FormatInt(hostID, 10))
		}
		out, err = runCompiledCLI(t, createArgs...)
		require.NoError(t, err, "failed to create playground: %s", out)
		id := parseResourceID(t, out)

		out, err = runCompiledCLI(t, "playgrounds", "update", strconv.FormatInt(id, 10), "--name", pgName+"-renamed")
		require.NoError(t, err, "failed to update playground: %s", out)

		_, err = runCompiledCLI(t, "playgrounds", "get", strconv.FormatInt(id, 10))
		require.NoError(t, err)

		out, err = runCompiledCLI(t, "playgrounds", "debug", strconv.FormatInt(id, 10))
		require.NoError(t, err, "failed to debug playground: %s", out)

		_, err = runCompiledCLI(t, "playgrounds", "delete", strconv.FormatInt(id, 10))
		require.NoError(t, err)
	})

	t.Run("specs", func(t *testing.T) {
		t.Parallel()

		out, err := runCompiledCLI(t, "specs", "create")
		require.Error(t, err)
		assert.True(t, strings.Contains(out, "required field 'name' not set") || strings.Contains(out, "required"), "expected name error: %s", out)

		psName := uniqueName("cli-e2e-ps")
		composeContent := "version: '3'\nservices:\n  app:\n    image: alpine"
		payload := map[string]interface{}{
			"name":              psName,
			"base_compose_yaml": composeContent,
			"services": []map[string]interface{}{
				{"name": "app", "type": "static"},
			},
		}
		b, _ := json.Marshal(payload)
		tmpPath := filepath.Join(t.TempDir(), "payload.json")
		os.WriteFile(tmpPath, b, 0644)

		out, err = runCompiledCLI(t, "specs", "create", "--from-file", tmpPath)
		require.NoError(t, err, "failed to create spec: %s", out)
		id := parseResourceID(t, out)

		_, err = runCompiledCLI(t, "specs", "update", strconv.FormatInt(id, 10), "--name", psName+"-renamed")
		require.NoError(t, err)

		_, err = runCompiledCLI(t, "specs", "delete", strconv.FormatInt(id, 10))
		require.NoError(t, err)
	})

	t.Run("repositories", func(t *testing.T) {
		requireEnterprise(t, "Case-level review: retained core operations remain enabled; Vault, Audit Logs, Tasks/job mode, catalogue administration, outgoing webhooks, Gitea and fixtures requiring them are Enterprise.")
		t.Parallel()

		out, err := runCompiledCLI(t, "repositories", "create")
		require.Error(t, err)
		assert.True(t, strings.Contains(out, "required field 'url' not set") || strings.Contains(out, "required"), "expected repo url error: %s", out)

		repoURL := seedWritableGiteaRepoURL(t, userClient(t), "cli-e2e-repository")
		out, err = runCompiledCLI(t, "repositories", "create", "--url", repoURL, "--provider", "gitea", "--private", "--default-branch", "main", "--name", uniqueName("cli-e2e-repository"))
		require.NoError(t, err, "failed to create repository: %s", out)
		id := parseResourceID(t, out)

		_, err = runCompiledCLI(t, "repositories", "get", strconv.FormatInt(id, 10))
		require.NoError(t, err)

		_, err = runCompiledCLI(t, "repositories", "delete", strconv.FormatInt(id, 10))
		require.NoError(t, err)
	})

	t.Run("agents", func(t *testing.T) {
		t.Parallel()

		out, err := runCompiledCLI(t, "agents", "create")
		require.Error(t, err)
		assert.True(t, strings.Contains(out, "required field 'name' not set") || strings.Contains(out, "required"), "expected name error: %s", out)

		agentName := uniqueName("cli-e2e-agent")
		out, err = runCompiledCLI(t, "agents", "create", "--name", agentName, "--provider", "gemini")
		require.NoError(t, err, "failed to create agent: %s", out)
		id := parseResourceID(t, out)

		out, err = runCompiledCLI(t, "agents", "update", strconv.FormatInt(id, 10), "--name", agentName+"-renamed")
		require.NoError(t, err, "failed to update agent: %s", out)

		_, err = runCompiledCLI(t, "agents", "get", strconv.FormatInt(id, 10))
		require.NoError(t, err)

		_, err = runCompiledCLI(t, "agents", "list")
		require.NoError(t, err)

		t.Run("mutters", func(t *testing.T) {
			requireEnterprise(t, "Case-level review: retained core operations remain enabled; Vault, Audit Logs, Tasks/job mode, catalogue administration, outgoing webhooks, Gitea and fixtures requiring them are Enterprise.")
			out, err = runCompiledCLI(t, "mutters", "create", strconv.FormatInt(id, 10))
			require.Error(t, err)
			assert.True(t, strings.Contains(out, "required field 'type' not set") || strings.Contains(out, "required"), "expected type error: %s", out)

			out, err = runCompiledCLI(t, "mutters", "create", strconv.FormatInt(id, 10), "--type", "observation", "--body", "test observation")
			require.NoError(t, err, "failed to create mutter: %s", out)

			out, err = runCompiledCLI(t, "mutters", "get", strconv.FormatInt(id, 10))
			require.NoError(t, err, "failed to get mutters: %s", out)

		})

		out, err = runCompiledCLI(t, "agents", "duplicate", strconv.FormatInt(id, 10))
		require.NoError(t, err, "failed to duplicate agent: %s", out)
		dupID := parseResourceID(t, out)
		_, err = runCompiledCLI(t, "agents", "delete", strconv.FormatInt(dupID, 10))
		require.NoError(t, err)

		out, err = runCompiledCLI(t, "agents", "runtime-status", strconv.FormatInt(id, 10))
		require.NoError(t, err, "failed to get agent runtime-status: %s", out)

		_, err = runCompiledCLI(t, "agents", "send-message", strconv.FormatInt(id, 10))
		require.Error(t, err) // missing text

		out, err = runCompiledCLI(t, "agents", "send-message", strconv.FormatInt(id, 10), "--text", "hello")
		require.Error(t, err, "non-running agents should reject chat sends")
		assert.Contains(t, out, "AGENT_COMMUNICATION_FAILED")

		_, err = runCompiledCLI(t, "agents", "delete", strconv.FormatInt(id, 10))
		require.NoError(t, err)
	})

	t.Run("artefacts", func(t *testing.T) {
		requireEnterprise(t, "Case-level review: retained core operations remain enabled; Vault, Audit Logs, Tasks/job mode, catalogue administration, outgoing webhooks, Gitea and fixtures requiring them are Enterprise.")
		t.Parallel()
		agentName := uniqueName("cli-e2e-artefact-agent")
		out, err := runCompiledCLI(t, "agents", "create", "--name", agentName, "--provider", "gemini")
		require.NoError(t, err)
		agentID := parseResourceID(t, out)
		t.Cleanup(func() { runCompiledCLI(t, "agents", "delete", strconv.FormatInt(agentID, 10)) })

		tmpFile := filepath.Join(t.TempDir(), "test.txt")
		os.WriteFile(tmpFile, []byte("hello world"), 0644)

		out, err = runCompiledCLI(t, "artefacts", "create", strconv.FormatInt(agentID, 10), "--name", uniqueName("test-artefact"), "--file", tmpFile)
		require.NoError(t, err, "failed to create artefact: %s", out)
		artID := parseResourceID(t, out)

		_, err = runCompiledCLI(t, "artefacts", "get", strconv.FormatInt(agentID, 10), strconv.FormatInt(artID, 10))
		require.NoError(t, err)

		_, err = runCompiledCLI(t, "artefacts", "list", strconv.FormatInt(agentID, 10))
		require.NoError(t, err)

		runCompiledCLI(t, "agents", "delete", strconv.FormatInt(agentID, 10))
	})

	t.Run("templates_versions", func(t *testing.T) {
		requireEnterprise(t, "Case-level review: retained core operations remain enabled; Vault, Audit Logs, Tasks/job mode, catalogue administration, outgoing webhooks, Gitea and fixtures requiring them are Enterprise.")
		t.Parallel()
		tmplName := uniqueName("cli-e2e-tmpl-ver")
		out, err := runCompiledCLI(t, "templates", "create", "--name", tmplName, "--body", "version: '3'")
		require.NoError(t, err)
		tmplID := parseResourceID(t, out)

		tmpFile := filepath.Join(t.TempDir(), "test.yaml")
		os.WriteFile(tmpFile, []byte("version: '3.8'"), 0644)

		out, err = runCompiledCLI(t, "templates", "versions", "create", strconv.FormatInt(tmplID, 10), "--body", "@"+tmpFile)
		require.NoError(t, err, "failed to create template version: %s", out)

		_, err = runCompiledCLI(t, "templates", "versions", "list", strconv.FormatInt(tmplID, 10))
		require.NoError(t, err)

		runCompiledCLI(t, "templates", "delete", strconv.FormatInt(tmplID, 10))
	})

	t.Run("tasks", func(t *testing.T) {
		requireEnterprise(t, "Case-level review: retained core operations remain enabled; Vault, Audit Logs, Tasks/job mode, catalogue administration, outgoing webhooks, Gitea and fixtures requiring them are Enterprise.")
		t.Parallel()
		hostID := testHostID(t)
		if hostID == 0 {
			t.Skip("set FIBE_TEST_HOST_ID to trigger tasks")
		}
		psName := uniqueName("cli-e2e-job")
		tmpFile := filepath.Join(t.TempDir(), "job.json")
		payload := &fibe.SpecCreateParams{
			Name:            psName,
			BaseComposeYAML: jobComposeYAML(),
			JobMode:         ptr(true),
			Services:        []fibe.SpecServiceDef{jobWatchedService("worker")},
		}
		b, _ := json.Marshal(payload)
		os.WriteFile(tmpFile, b, 0644)

		out, err := runCompiledCLI(t, "specs", "create", "--from-file", tmpFile)
		require.NoError(t, err)
		psID := parseResourceID(t, out)

		out, err = runCompiledCLI(t, "tasks", "trigger", "--spec", strconv.FormatInt(psID, 10), "--host", strconv.FormatInt(hostID, 10))
		require.NoError(t, err, "failed to trigger task: %s", out)
		taskID := parseResourceID(t, out)

		_, err = runCompiledCLI(t, "tasks", "get", strconv.FormatInt(taskID, 10))
		require.NoError(t, err)

		_, err = runCompiledCLI(t, "tasks", "list", "--spec", strconv.FormatInt(psID, 10))
		require.NoError(t, err)

		_, err = runCompiledCLI(t, "tasks", "delete", strconv.FormatInt(taskID, 10))
		require.NoError(t, err)

		runCompiledCLI(t, "specs", "delete", strconv.FormatInt(psID, 10))
	})

	t.Run("gitea_repos", func(t *testing.T) {
		requireEnterprise(t, "Case-level review: retained core operations remain enabled; Vault, Audit Logs, Tasks/job mode, catalogue administration, outgoing webhooks, Gitea and fixtures requiring them are Enterprise.")
		t.Parallel()
		repoName := uniqueName("cli-e2e-gitea")
		out, err := runCompiledCLI(t, "gitea-repos", "create", "--name", repoName, "--private")
		if err != nil && strings.Contains(out, "GITEA_CONNECTION_REQUIRED") {
			t.Skip("Gitea account is not connected for this integration environment")
		}
		require.NoError(t, err, "failed to create gitea repo: %s", out)
	})

	t.Run("monitor", func(t *testing.T) {
		t.Parallel()
		out, err := runCompiledCLI(t, "monitor", "list", "--per-page", "1")
		require.NoError(t, err, "failed to list monitor: %s", out)
	})

	t.Run("misc_commands", func(t *testing.T) {
		t.Parallel()

		out, err := runCompiledCLI(t, "status")
		require.NoError(t, err, "failed to get status: %s", out)

		out, err = runCompiledCLI(t, "doctor")
		require.NoError(t, err, "failed to run doctor: %s", out)

		out, err = runCompiledCLI(t, "schema", "--resource", "agent", "--operation", "create")
		require.NoError(t, err, "failed to run schema: %s", out)
	})
}
