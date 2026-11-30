package integration

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/fibegg/sdk/internal/testedition"
)

const (
	defaultE2EAdminAPIKey      = "fibe_test_secret_admin"
	defaultSDKAPIKey           = "fibe_test_secret_sdk"
	defaultSDKUserBAPIKey      = "fibe_test_secret_sdk_user_b"
	defaultSDKRateAPIKey       = "fibe_test_secret_sdk_rate_limit"
	seededRepositoryNamePrefix = "sdk-seed-repository"
	seededRepositoryRepoPrefix = "https://github.com/fibegg/sdk-sdk-seed"
	seededRepositoryEnvFile    = ".env.example"
)

func TestMain(m *testing.M) {
	if _, err := testedition.Mode(os.Getenv(testedition.Environment)); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	flag.Parse()
	if flag.Lookup("test.list").Value.String() != "" {
		os.Exit(m.Run())
	}
	if !envBool("FIBE_INTEGRATION") && !envBool("FIBE_E2E_BOOTSTRAP") && !envBool("SDK_E2E_BOOTSTRAP") {
		// Merely having ambient credentials must never turn `go test ./...`
		// into a live or localhost-mutating test run.
		for _, key := range []string{"FIBE_API_KEY", "FIBE_ADMIN_API_KEY", "USER_B_API_KEY", "RATE_LIMIT_TEST_KEY"} {
			_ = os.Unsetenv(key)
		}
	}
	cleanup, err := bootstrapDockerE2E()
	if err != nil {
		fmt.Fprintf(os.Stderr, "SDK docker e2e bootstrap failed: %v\n", err)
		os.Exit(1)
	}

	code := m.Run()
	if cliBinDir != "" {
		if err := os.RemoveAll(cliBinDir); err != nil {
			fmt.Fprintf(os.Stderr, "SDK test CLI cleanup failed: %v\n", err)
		}
	}
	if cleanup != nil {
		if err := cleanup(); err != nil {
			fmt.Fprintf(os.Stderr, "SDK docker e2e cleanup failed: %v\n", err)
		}
	}
	os.Exit(code)
}

func bootstrapDockerE2E() (func() error, error) {
	if !envBool("FIBE_E2E_BOOTSTRAP") && !envBool("SDK_E2E_BOOTSTRAP") {
		return nil, nil
	}

	baseURL := strings.TrimRight(firstEnv("FIBE_DOMAIN", "FIBE_URL", "FIBE_BASE_URL"), "/")
	if baseURL == "" {
		baseURL = "http://localhost:3000"
	}
	adminToken := envDefault("E2E_ADMIN_API_KEY", defaultE2EAdminAPIKey)
	sshKey, err := dockerE2ESSHPrivateKey()
	if err != nil {
		return nil, err
	}

	requestTimeout := minWaitDuration(time.Duration(envInt("FIBE_E2E_BOOTSTRAP_REQUEST_TIMEOUT_SECONDS", 180))*time.Second, 90*time.Second)
	if communityEdition() {
		if err := testedition.CheckServer(baseURL); err != nil {
			return nil, err
		}
	}
	client := &e2eBootstrapClient{baseURL: baseURL, adminToken: adminToken, http: &http.Client{Timeout: requestTimeout}}
	if err := client.waitForFibe(); err != nil {
		return nil, err
	}
	if _, err := client.currentPlayer(adminToken); err != nil {
		return nil, fmt.Errorf("validate e2e admin API key: %w", err)
	}

	runID := e2eRunID()
	tokenSuffix := strings.ReplaceAll(runID, "-", "_")
	token := envDefault("E2E_SDK_API_KEY", defaultSDKAPIKey+"_"+tokenSuffix)
	userBToken := envDefault("E2E_SDK_USER_B_API_KEY", defaultSDKUserBAPIKey+"_"+tokenSuffix)
	rateToken := envDefault("E2E_SDK_RATE_LIMIT_API_KEY", defaultSDKRateAPIKey+"_"+tokenSuffix)
	rootDomain := envDefault("TEST_HOST_ROOT_DOMAIN", dockerE2ERootDomain())
	tokens := map[string]string{"primary": token, "user_b": userBToken, "rate_limit": rateToken}
	if communityEdition() {
		tokens = map[string]string{"primary": token}
	}
	bootstrap, err := client.bootstrapSDK(runID, tokens, map[string]any{
		"host":            envDefault("TEST_HOST_HOST", "dind-sdk"),
		"port":            envDefault("TEST_HOST_PORT", "22"),
		"ssh_key_port":    envDefault("TEST_SSH_KEY_HOST_PORT", "2222"),
		"user":            envDefault("TEST_HOST_USER", "root"),
		"ssh_private_key": sshKey,
		"root_domain":     rootDomain,
	})
	if err != nil {
		return nil, err
	}
	if !bootstrap.Success {
		return nil, errors.New("bootstrap backdoor returned success=false")
	}
	for key, value := range bootstrap.Env {
		os.Setenv(key, value)
	}
	os.Setenv("FIBE_DOMAIN", baseURL)

	player, err := client.currentPlayer(os.Getenv("FIBE_API_KEY"))
	if err != nil {
		return nil, err
	}
	_ = player

	return func() error {
		// The SDK Hosts are shared: other lanes (Playwright provider and ENV-pack runtime flows) run Personal workloads on
		// them and may still be running when this lane finishes, so retiring them here would pull a live Host from under
		// them. A Docker E2E run discards its stack, and the next bootstrap retires any conflicting Host itself;
		// SDK_E2E_RETIRE_HOSTS=1 restores the eager cleanup for a persistent stack that nothing else uses.
		if !envBool("SDK_E2E_RETIRE_HOSTS") {
			return nil
		}
		var errs []string
		for _, id := range []int64{bootstrap.Host.ID, bootstrap.SSHKeyHost.ID} {
			if err := client.deactivateHost(id); err != nil {
				errs = append(errs, err.Error())
			}
		}
		if len(errs) > 0 {
			return errors.New(strings.Join(errs, "; "))
		}
		return nil
	}, nil
}

type e2eBootstrapClient struct {
	baseURL    string
	adminToken string
	http       *http.Client
}

type e2eResource struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

type e2eBootstrapPayload struct {
	Success    bool              `json:"success"`
	Env        map[string]string `json:"env"`
	Host       e2eResource       `json:"host"`
	SSHKeyHost e2eResource       `json:"ssh_key_host"`
}

func (c *e2eBootstrapClient) waitForFibe() error {
	waitCtx, waitCancel := context.WithTimeout(context.Background(), minWaitDuration(time.Duration(envInt("FIBE_E2E_BOOTSTRAP_TIMEOUT_SECONDS", 600))*time.Second, 90*time.Second))
	defer waitCancel()
	deadline, _ := waitCtx.Deadline()
	var lastErr error
	for time.Now().Before(deadline) {
		req, err := http.NewRequestWithContext(waitCtx, http.MethodGet, c.baseURL+"/up", nil)
		if err != nil {
			return err
		}
		resp, err := c.http.Do(req)
		if err == nil && resp.StatusCode >= 200 && resp.StatusCode < 300 {
			resp.Body.Close()
			return nil
		}
		if resp != nil {
			lastErr = fmt.Errorf("HTTP %d", resp.StatusCode)
			resp.Body.Close()
		} else {
			lastErr = err
		}
		time.Sleep(time.Second)
	}
	return fmt.Errorf("Fibe not ready at %s/up: %w", c.baseURL, lastErr)
}

func (c *e2eBootstrapClient) currentPlayer(token string) (e2eResource, error) {
	var player e2eResource
	err := c.requestJSON(http.MethodGet, "/api/me", token, nil, &player, http.StatusOK)
	if err != nil {
		return player, err
	}
	if player.ID == 0 {
		return player, errors.New("/api/me returned no player id")
	}
	return player, nil
}

func (c *e2eBootstrapClient) bootstrapSDK(runID string, tokens map[string]string, host map[string]any) (e2eBootstrapPayload, error) {
	var payload e2eBootstrapPayload
	err := c.requestJSON(http.MethodPost, "/e2e_backdoor/bootstrap", c.adminToken, map[string]any{
		"mode":   "sdk",
		"run_id": runID,
		"tokens": tokens,
		"host":   host,
	}, &payload, http.StatusOK)
	return payload, err
}

func (c *e2eBootstrapClient) deactivateHost(hostID int64) error {
	var payload struct {
		Success bool `json:"success"`
	}
	err := c.requestJSON(http.MethodPost, "/e2e_backdoor/operation", c.adminToken, map[string]any{
		"operation": "deactivate_host",
		"host_id":   hostID,
	}, &payload, http.StatusOK)
	if err != nil {
		return err
	}
	if !payload.Success {
		return errors.New("deactivate_host operation returned success=false")
	}
	return nil
}

func (c *e2eBootstrapClient) requestJSON(method, path, token string, body any, out any, okStatuses ...int) error {
	var reader io.Reader
	if body != nil {
		raw, err := json.Marshal(body)
		if err != nil {
			return err
		}
		reader = bytes.NewReader(raw)
	}
	req, err := http.NewRequest(method, c.baseURL+path, reader)
	if err != nil {
		return err
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}
	for _, status := range okStatuses {
		if resp.StatusCode == status {
			if len(raw) == 0 || out == nil {
				return nil
			}
			return json.Unmarshal(raw, out)
		}
	}
	return fmt.Errorf("%s %s failed with HTTP %d: %s", method, path, resp.StatusCode, string(raw))
}

func dockerE2ESSHPrivateKey() (string, error) {
	if value := os.Getenv("TEST_HOST_PRIVATE_KEY"); value != "" {
		return value, nil
	}
	path := os.Getenv("TEST_HOST_PRIVATE_KEY_PATH")
	if path == "" {
		return "", errors.New("TEST_HOST_PRIVATE_KEY or TEST_HOST_PRIVATE_KEY_PATH is required for SDK e2e bootstrap")
	}
	deadline := time.Now().Add(minWaitDuration(time.Duration(envInt("FIBE_E2E_BOOTSTRAP_FILE_TIMEOUT_SECONDS", 600))*time.Second, 90*time.Second))
	for time.Now().Before(deadline) {
		raw, err := os.ReadFile(path)
		if err == nil && len(raw) > 0 {
			return string(raw), nil
		}
		time.Sleep(time.Second)
	}
	return "", fmt.Errorf("timed out waiting for %s", path)
}

func dockerE2ERootDomain() string {
	return "sdk." + envDefault("FIBE_E2E_DNS_SUFFIX", "e2e.fibe.test")
}

func e2eRunID() string {
	raw := firstEnv("E2E_RUN_ID", "FIBE_E2E_RUN_ID")
	if raw == "" {
		raw = fmt.Sprintf("%s-%d", time.Now().UTC().Format("20060102150405"), os.Getpid())
	}
	return e2eSlug(raw, 24)
}

func ensurePrivateE2EHost(t *testing.T, prefix string) (e2eResource, bool) {
	t.Helper()
	if !envBool("FIBE_E2E_BOOTSTRAP") && !envBool("SDK_E2E_BOOTSTRAP") {
		return e2eResource{}, false
	}

	rawID := strings.TrimSpace(os.Getenv("FIBE_TEST_HOST_ID"))
	if rawID == "" {
		t.Fatal("FIBE_TEST_HOST_ID is required after SDK e2e bootstrap")
	}
	id, err := strconv.ParseInt(rawID, 10, 64)
	if err != nil {
		t.Fatalf("parse FIBE_TEST_HOST_ID: %v", err)
	}
	if id <= 0 {
		t.Fatalf("invalid FIBE_TEST_HOST_ID %q", rawID)
	}
	return e2eResource{ID: id, Name: prefix}, true
}

func e2eSlug(value string, maxLength int) string {
	var builder strings.Builder
	lastDash := false
	for _, r := range strings.ToLower(value) {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			builder.WriteRune(r)
			lastDash = false
			continue
		}
		if !lastDash && builder.Len() > 0 {
			builder.WriteByte('-')
			lastDash = true
		}
	}
	result := strings.Trim(builder.String(), "-")
	if maxLength > 0 && len(result) > maxLength {
		result = strings.Trim(result[:maxLength], "-")
	}
	if result == "" {
		return "run"
	}
	return result
}

func envBool(name string) bool {
	switch strings.ToLower(strings.TrimSpace(os.Getenv(name))) {
	case "1", "true", "yes", "on":
		return true
	default:
		return false
	}
}

func envDefault(name, fallback string) string {
	if value := strings.TrimSpace(os.Getenv(name)); value != "" {
		return value
	}
	return fallback
}

func firstEnv(names ...string) string {
	for _, name := range names {
		if value := strings.TrimSpace(os.Getenv(name)); value != "" {
			return value
		}
	}
	return ""
}

func envInt(name string, fallback int) int {
	value := strings.TrimSpace(os.Getenv(name))
	if value == "" {
		return fallback
	}
	parsed, err := strconv.Atoi(value)
	if err != nil || parsed < 1 {
		return fallback
	}
	return parsed
}
