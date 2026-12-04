# Keep the retired label on existing issues
resource "github_issue_label" "test_repo" {
  repository = "test-repo"
  name       = "Legacy"
  color      = "FF0000"
  archived   = true
}
