package integration

import (
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/fibegg/sdk/fibe"
)

// from fibe-enterprise/crates/fibe-api/src/specs/mounted_files/tests.rs:86 mount_paths_are_container_files
func TestRtru175MountPathsAreContainerFiles(t *testing.T) {
	requireEdition(t)
	runEdition(t, "mount_paths_are_container_files", func(t *testing.T) {
		client := userClient(t)
		testContext, cancel := ctxTimeout(30 * time.Second)
		defer cancel()

		spec, err := client.Specs.Create(testContext, &fibe.SpecCreateParams{
			Name:            uniqueName("rtr-u175-mount-path"),
			BaseComposeYAML: minimalComposeYAML(),
			Services:        []fibe.SpecServiceDef{{Name: "web", Type: fibe.ServiceTypeStatic}},
		})
		requireNoError(t, err, "create Spec")
		if spec == nil || spec.ID == nil || *spec.ID <= 0 {
			t.Fatal("create Spec returned no usable ID")
		}
		specID := *spec.ID
		t.Cleanup(func() {
			cleanupContext, cancel := ctxTimeout(10 * time.Second)
			defer cancel()
			if err := client.Specs.Delete(cleanupContext, specID); err != nil {
				requireAPIError(t, err, fibe.ErrCodeNotFound, http.StatusNotFound)
			}
		})

		filename := uniqueName("rtr-u175-mount") + ".txt"
		for _, mountPath := range []string{"relative", "/", "/a/../b", "/a/./b", "/a:b", "/a\nb"} {
			err := client.Specs.AddMountedFile(testContext, specID, strings.NewReader("mount fixture"), filename,
				&fibe.MountedFileParams{MountPath: mountPath, ReadOnly: ptr(true)})
			apiErr := requireAPIError(t, err, "UNPROCESSABLE_ENTITY", http.StatusUnprocessableEntity)
			if apiErr.Message != "Mount path must be an absolute container file path" {
				t.Errorf("mount path %q returned message %q", mountPath, apiErr.Message)
			}
		}
		err = client.Specs.AddMountedFile(testContext, specID, strings.NewReader("mount fixture"), filename,
			&fibe.MountedFileParams{MountPath: "/app/config.txt", ReadOnly: ptr(false)})
		requireNoError(t, err, "mount a valid absolute container file path")
		t.Cleanup(func() {
			cleanupContext, cancel := ctxTimeout(10 * time.Second)
			defer cancel()
			requireNoError(t, client.Specs.RemoveMountedFile(cleanupContext, specID, filename), "remove mount")
		})

		detail, err := client.Specs.Get(testContext, specID)
		requireNoError(t, err, "read back the Spec mount")
		if len(detail.MountedFiles) != 1 || detail.MountedFiles[0].Filename != filename {
			t.Fatalf("expected only %q in the Spec mount list, got %+v", filename, detail.MountedFiles)
		}
	})
}
