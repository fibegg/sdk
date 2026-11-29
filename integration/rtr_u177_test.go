package integration

import (
	"crypto/rand"
	"fmt"
	"net/http"
	"os"
	"slices"
	"testing"
	"time"

	"github.com/fibegg/sdk/fibe"
)

func TestRtru177TemplateSearch(t *testing.T) {
	requireEnterprise(t, "Requires customer Template publication and bearer catalogue search.")

	// from fibe-enterprise/crates/fibe-bazaar/src/spec_template_http.rs:200 bearer_text_search_ranks_the_best_match_before_truncating_ten_results
	t.Run("bearer_text_search_ranks_the_best_match_before_truncating_ten_results", func(t *testing.T) {
		if !envBool("FIBE_INTEGRATION") && !envBool("FIBE_E2E_BOOTSTRAP") && !envBool("SDK_E2E_BOOTSTRAP") {
			t.Skip("FIBE_INTEGRATION=1 is required for live integration tests")
		}
		if os.Getenv("FIBE_ADMIN_API_KEY") == "" {
			t.Fatal("template ranking requires the administrator API key fixture")
		}
		owner := superAdminClient(t)
		queryContext, cancel := ctxTimeout(50 * time.Second)
		defer cancel()

		key, err := owner.APIKeys.Create(queryContext, &fibe.APIKeyCreateParams{
			Label:  uniqueName("template-search-reader"),
			Scopes: []string{"import_templates:read"},
		})
		requireNoError(t, err, "issue template read key")
		if key.ID == nil || *key.ID <= 0 {
			t.Fatal("template read key has no ID")
		}
		t.Cleanup(func() {
			cleanupContext, cancel := ctxTimeout(5 * time.Second)
			defer cancel()
			if err := owner.APIKeys.Delete(cleanupContext, *key.ID); err != nil {
				requireAPIError(t, err, fibe.ErrCodeNotFound, http.StatusNotFound)
			}
		})
		if key.Token == nil || *key.Token == "" {
			t.Fatal("template read key has no token")
		}
		reader := owner.WithKey(*key.Token)

		createPublicTemplate := func(name string) int64 {
			template, err := owner.ImportTemplates.Create(queryContext, &fibe.ImportTemplateCreateParams{
				Name:         name,
				Description:  "fixture",
				TemplateBody: "services: {}",
			})
			requireNoError(t, err, "create template")
			if template.ID == nil || *template.ID <= 0 {
				t.Fatal("created template has no ID")
			}
			id := *template.ID
			t.Cleanup(func() {
				cleanupContext, cancel := ctxTimeout(5 * time.Second)
				defer cancel()
				if err := owner.ImportTemplates.Delete(cleanupContext, id); err != nil {
					requireAPIError(t, err, fibe.ErrCodeNotFound, http.StatusNotFound)
				}
			})
			if len(template.Versions) != 1 || template.Versions[0].ID == nil || *template.Versions[0].ID <= 0 {
				t.Fatal("created template has no usable initial version")
			}
			version, err := owner.ImportTemplates.TogglePublic(queryContext, id, *template.Versions[0].ID)
			requireNoError(t, err, "publish template version")
			if version.Public == nil || !*version.Public {
				t.Fatal("template version is not public")
			}
			return id
		}

		prefix := rand.Text()
		query := prefix + "-react"
		exactID := createPublicTemplate(query)
		fixtureIDs := []int64{exactID}
		for index := 0; index < 10; index++ {
			fixtureIDs = append(fixtureIDs, createPublicTemplate(fmt.Sprintf("%s-rea-%03d", prefix, index)))
		}

		recency, err := reader.ImportTemplates.List(queryContext, &fibe.ImportTemplateListParams{
			Name: prefix, Sort: "updated_at_desc",
		})
		requireNoError(t, err, "list fixtures by update time")
		if len(recency.Data) != 11 || recency.Data[10].ID == nil || *recency.Data[10].ID != exactID {
			t.Fatal("expected ten partial matches to precede the exact match in update order")
		}

		nameOrder, err := reader.ImportTemplates.List(queryContext, &fibe.ImportTemplateListParams{
			Name: prefix, Sort: "name_asc",
		})
		requireNoError(t, err, "list fixtures by name")
		if len(nameOrder.Data) != 11 || nameOrder.Data[10].ID == nil || *nameOrder.Data[10].ID != exactID {
			t.Fatal("expected ten partial matches to precede the exact match in catalogue name order")
		}

		result, err := reader.ImportTemplates.Search(queryContext, query, nil)
		requireNoError(t, err, "search templates with the read-only key")
		if len(result.Data) != 10 {
			t.Fatalf("expected 10 search results, got %d", len(result.Data))
		}
		for _, template := range result.Data {
			if template.ID == nil || !slices.Contains(fixtureIDs, *template.ID) {
				t.Fatalf("search returned a template outside the fixture set: %+v", template)
			}
		}
		if !slices.ContainsFunc(result.Data, func(template fibe.ImportTemplate) bool {
			return template.ID != nil && *template.ID == exactID
		}) {
			t.Fatalf("exact template %d is missing from the search results", exactID)
		}
		if result.Data[0].ID == nil || *result.Data[0].ID != exactID {
			t.Fatalf("expected exact template %d as the first search result, got %+v", exactID, result.Data[0])
		}
	})
}
