package github

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
)

func TestAccGithubIssueLabel(t *testing.T) {
	t.Parallel()

	t.Run("creates_and_updates_labels", func(t *testing.T) {
		t.Parallel()

		skipUnlessMode(t, individual, organization, team, enterprise)
		repo := mustCreateTestRepository(t)
		config := func(description string, archived bool) string {
			return fmt.Sprintf(`
resource "github_issue_label" "test" {
  repository  = %q
  name        = "foo"
  color       = "000000"
  description = %q
  archived    = %t
}
`, repo.GetName(), description, archived)
		}

		const addr = "github_issue_label.test"
		resource.Test(t, resource.TestCase{
			ProviderFactories: providerFactories,
			Steps: []resource.TestStep{
				{
					Config: config("initial", true),
					ConfigStateChecks: []statecheck.StateCheck{
						statecheck.ExpectKnownValue(addr, tfjsonpath.New("description"), knownvalue.StringExact("initial")),
						expectLabelArchived(repo.GetName(), "foo", true),
					},
				},
				{
					ResourceName:            addr,
					ImportState:             true,
					ImportStateVerify:       true,
					ImportStateVerifyIgnore: []string{"etag"},
				},
				{
					Config: config("updated", false),
					ConfigStateChecks: []statecheck.StateCheck{
						statecheck.ExpectKnownValue(addr, tfjsonpath.New("description"), knownvalue.StringExact("updated")),
						expectLabelArchived(repo.GetName(), "foo", false),
					},
				},
				{
					Config: config("updated", true),
					ConfigStateChecks: []statecheck.StateCheck{
						expectLabelArchived(repo.GetName(), "foo", true),
					},
				},
			},
		})
	})

	t.Run("can delete labels from archived repositories without error", func(t *testing.T) {
		t.Parallel()

		randomID := acctest.RandStringFromCharSet(5, acctest.CharSetAlphaNum)
		repoName := fmt.Sprintf("%srepo-issue-label-arch-%s", testResourcePrefix, randomID)

		config := fmt.Sprintf(`
			resource "github_repository" "test" {
				name = "%s"
				auto_init = true
			}

			resource "github_issue_label" "test" {
				repository = github_repository.test.name
				name = "archived-test-label"
				color = "ff0000"
				description = "Test label for archived repo"
			}
		`, repoName)

		archivedConfig := strings.Replace(config,
			`auto_init = true`,
			`auto_init = true
				archived = true`, 1)

		resource.Test(t, resource.TestCase{
			PreCheck:          func() { skipUnauthenticated(t) },
			ProviderFactories: providerFactories,
			Steps: []resource.TestStep{
				{
					Config: config,
					Check: resource.ComposeTestCheckFunc(
						resource.TestCheckResourceAttr(
							"github_issue_label.test", "name",
							"archived-test-label",
						),
					),
				},
				{
					Config: archivedConfig,
					Check: resource.ComposeTestCheckFunc(
						resource.TestCheckResourceAttr(
							"github_repository.test", "archived",
							"true",
						),
					),
				},
				// This step should succeed - the label should be removed from state
				// without trying to actually delete it from the archived repo
				{
					Config: fmt.Sprintf(`
							resource "github_repository" "test" {
								name = "%s"
								auto_init = true
								archived = true
							}
						`, repoName),
				},
			},
		})
	})
}

func expectLabelArchived(repo, name string, archived bool) statecheck.StateCheck {
	return ExpectFunc(func(ctx context.Context, _ statecheck.CheckStateRequest) error {
		meta := testAccConf.meta
		label, _, err := requestIssueLabel(ctx, meta.v3client, http.MethodGet, meta.name, repo, name, nil)
		if err != nil {
			return err
		}
		if got := label.ArchivedAt != nil; got != archived {
			return fmt.Errorf("label %q: expected archived=%t, got %t", name, archived, got)
		}
		return nil
	})
}
