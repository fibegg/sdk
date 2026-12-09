package integration

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/cookiejar"
	"os"
	"strconv"
	"strings"
	"testing"

	"github.com/fibegg/sdk/fibe"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

// T07292 ports fibe-api-it-repositories/tests/repositories/github.rs::
// team_repository_operation_sdk_projection. Use an isolated Enterprise
// installation configured with the docker-e2e synthetic GitHub provider, a Team
// linked to fixture-org-a (501), and a bearer key and login for its human admin.
// FIBE_NATIVE_PROVIDER_FILE supplies the fixture's control URL and token.
func TestTeamRepositoryOperationSDKProjection(t *testing.T) {
	requireEnterprise(t, "Requires Enterprise Team repository operations.")
	if !envBool("FIBE_SDK_TEAM_REPOSITORY_FIXTURE") {
		t.Skip("FIBE_SDK_TEAM_REPOSITORY_FIXTURE=1 requires a disposable Enterprise Team with the synthetic provider")
	}
	require.True(t, envBool("FIBE_INTEGRATION"), "set FIBE_INTEGRATION=1 for the Team fixture")
	domain, key := os.Getenv("FIBE_DOMAIN"), os.Getenv("FIBE_API_KEY")
	email, password := os.Getenv("FIBE_NATIVE_EMAIL"), os.Getenv("FIBE_NATIVE_PASSWORD")
	if domain == "" || key == "" || email == "" || password == "" {
		t.Fatal("Team fixture requires FIBE_DOMAIN, FIBE_API_KEY, FIBE_NATIVE_EMAIL and FIBE_NATIVE_PASSWORD")
	}

	profilePath := os.Getenv("FIBE_NATIVE_PROVIDER_FILE")
	info, err := os.Lstat(profilePath)
	require.NoError(t, err)
	require.True(t, info.Mode().IsRegular() && info.Mode().Perm()&0o077 == 0, "provider profile must be a private regular file")
	profile, err := os.ReadFile(profilePath)
	require.NoError(t, err)
	var provider struct {
		Control      string `json:"control"`
		ControlToken string `json:"controlToken"`
		AppID        int64  `json:"appId"`
	}
	if err := json.Unmarshal(profile, &provider); err != nil || provider.Control == "" || provider.ControlToken == "" || provider.AppID <= 0 {
		t.Fatal("invalid synthetic provider profile")
	}

	var sdkStatus int
	var sdkBody []byte
	client := fibe.NewClient(fibe.WithDomain(domain), fibe.WithAPIKey(key), fibe.WithMaxRetries(0),
		fibe.WithResponseHook(func(response *http.Response) error {
			sdkStatus = response.StatusCode
			body, err := io.ReadAll(response.Body)
			_ = response.Body.Close()
			response.Body = io.NopCloser(bytes.NewReader(body))
			sdkBody = body
			return err
		}))
	me, err := client.APIKeys.Me(ctx())
	require.NoError(t, err)
	require.Equal(t, "Team", me.OwnerType)
	require.Positive(t, me.OwnerID)
	links, err := client.TeamGitInstallations(ctx(), me.OwnerID)
	require.NoError(t, err)
	const installationID = 501
	var connectionID int64
	for _, link := range links {
		if link.InstallationID == installationID && link.Organization == "fixture-org-a" &&
			link.VerifiedAuthority.AppID == strconv.FormatInt(provider.AppID, 10) && link.AuthorityStatus.Available {
			connectionID = link.ID
			break
		}
	}
	require.Positive(t, connectionID, "verified fixture-org-a connection")

	baseURL := client.BaseURL()
	httpClient := &http.Client{Timeout: integrationHTTPTimeout(), CheckRedirect: func(*http.Request, []*http.Request) error {
		return http.ErrUseLastResponse
	}}
	browser := newTeamOperationBrowser(t, httpClient, baseURL, email, password)
	browser.headers.Set("X-Fibe-Owner-Type", "Team")
	browser.headers.Set("X-Fibe-Owner-Id", strconv.FormatInt(me.OwnerID, 10))

	requestID := uuid.NewString()
	name := "sdk-projection-" + requestID
	const path = "/api/team_repository_operations"
	const uiPath = "/ui-api/v1/team_repository_operations"
	var publicID int64

	if !t.Run("list projections after an unknown provider outcome", func(t *testing.T) {
		// The existing fixture persists the requested repository, then replies
		// with conflicting evidence. Like the lost reply in Rust, this produces
		// an unknown operation whose real destination can be reconciled.
		control := http.Header{"Authorization": {"Bearer " + provider.ControlToken}}
		teamOperationRequest(t, httpClient, control, http.MethodPost, strings.TrimRight(provider.Control, "/")+"/control/create-mismatch",
			map[string]string{"full_name": "fixture-org-a/" + name}, http.StatusOK, nil)
		teamOperationRequest(t, httpClient, http.Header{"Authorization": {"Bearer " + key}}, http.MethodPost, baseURL+"/api/github_repositories",
			map[string]any{"operation_id": requestID, "name": name, "private": true, "auto_init": true, "github_installation_id": strconv.Itoa(installationID)},
			http.StatusServiceUnavailable, nil)

		operations, err := client.TeamRepositoryOperations(ctx(), me.OwnerID)
		require.NoError(t, err)
		require.Equal(t, http.StatusOK, sdkStatus)
		var rows []map[string]json.RawMessage
		require.NoError(t, json.Unmarshal(sdkBody, &rows), "top-level operation array")
		for i, operation := range operations {
			if operation.RequestID != requestID {
				continue
			}
			publicID = operation.ID
			require.Positive(t, publicID)
			require.Equal(t, "unknown", operation.State)
			require.True(t, operation.OutcomeUnknown)
			require.NotEmpty(t, operation.RecoveryAction)
			require.NotNil(t, operation.RequestedAt)
			require.Nil(t, operation.ReconciledAt)
			require.Contains(t, rows[i], "error_code")
			require.JSONEq(t, "null", string(rows[i]["reconciled_at"]))
			require.NotContains(t, rows[i], "request_id")
			require.NotContains(t, rows[i], "state")
			break
		}
		require.Positive(t, publicID, "unresolved operation listed")

		var listed struct {
			Data struct {
				Operations []map[string]any `json:"operations"`
			} `json:"data"`
		}
		browser.request(t, http.MethodGet, uiPath, nil, &listed)
		for _, row := range listed.Data.Operations {
			if row["request_id"] == requestID {
				require.Equal(t, requestID, row["team_repository_operation_id"])
				require.IsType(t, "", row["state"])
				require.IsType(t, "", row["updated_at"])
				return
			}
		}
		t.Fatal("unresolved browser operation missing")
	}) {
		return
	}

	body := map[string]int64{"connection_id": connectionID}
	if !t.Run("SDK and browser reconcile projections", func(t *testing.T) {
		operation, err := client.ReconcileTeamRepositoryOperation(ctx(), me.OwnerID, requestID, &connectionID)
		require.NoError(t, err)
		require.Equal(t, http.StatusOK, sdkStatus)
		require.Equal(t, publicID, operation.ID)
		require.Equal(t, requestID, operation.RequestID)
		require.Equal(t, "remote_created", operation.State)
		require.NotNil(t, operation.ReconciledAt, "SDK decodes reconciled_at as RFC3339")
		var raw map[string]json.RawMessage
		require.NoError(t, json.Unmarshal(sdkBody, &raw))
		require.NotContains(t, raw, "request_id")
		require.NotContains(t, raw, "state")

		browser.assertRecovery(t, uiPath+"/"+requestID+"/reconcile", body, requestID, "remote_created")
	}) {
		return
	}
	t.Run("browser adoption projection", func(t *testing.T) {
		row := browser.assertRecovery(t, uiPath+"/"+requestID+"/adopt", body, requestID, "completed")
		require.IsType(t, "", row["repository_id"])
	})
}

type teamOperationBrowser struct {
	client  *http.Client
	baseURL string
	headers http.Header
}

func newTeamOperationBrowser(t *testing.T, client *http.Client, baseURL, email, password string) *teamOperationBrowser {
	t.Helper()
	jar, err := cookiejar.New(nil)
	require.NoError(t, err)
	sessionClient := *client
	sessionClient.Jar = jar
	browser := &teamOperationBrowser{client: &sessionClient, baseURL: baseURL, headers: http.Header{"Origin": {baseURL}}}
	bootstrap := func() {
		var response struct {
			Data struct {
				CSRFToken string `json:"csrf_token"`
			} `json:"data"`
		}
		browser.request(t, http.MethodGet, "/ui-api/v1/bootstrap", nil, &response)
		require.NotEmpty(t, response.Data.CSRFToken)
		browser.headers.Set("X-CSRF-Token", response.Data.CSRFToken)
	}
	bootstrap()
	browser.request(t, http.MethodPost, "/ui-api/v1/session", map[string]string{"email": email, "password": password}, nil)
	bootstrap()
	teamOperationRequest(t, browser.client, browser.headers, http.MethodPost, baseURL+"/ui-api/v1/security/sudo",
		map[string]string{"sudo_password": password}, http.StatusNoContent, nil)
	return browser
}

func (b *teamOperationBrowser) request(t *testing.T, method, path string, body, response any) {
	t.Helper()
	teamOperationRequest(t, b.client, b.headers, method, b.baseURL+path, body, http.StatusOK, response)
}

func (b *teamOperationBrowser) assertRecovery(t *testing.T, path string, body any, requestID, state string) map[string]any {
	t.Helper()
	var response struct {
		Data map[string]any `json:"data"`
	}
	b.request(t, http.MethodPost, path, body, &response)
	require.Equal(t, requestID, response.Data["team_repository_operation_id"])
	require.Equal(t, state, response.Data["state"])
	return response.Data
}

func teamOperationRequest(t *testing.T, client *http.Client, headers http.Header, method, url string, body any, status int, out any) {
	t.Helper()
	var reader io.Reader
	if body != nil {
		data, err := json.Marshal(body)
		require.NoError(t, err)
		reader = bytes.NewReader(data)
	}
	req, err := http.NewRequestWithContext(ctx(), method, url, reader)
	require.NoError(t, err)
	req.Header = headers.Clone()
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Content-Type", "application/json")
	response, err := client.Do(req)
	require.NoError(t, err)
	defer response.Body.Close()
	require.Equal(t, status, response.StatusCode, "%s %s", method, req.URL.Path)
	if out != nil {
		require.NoError(t, json.NewDecoder(response.Body).Decode(out))
	}
}
