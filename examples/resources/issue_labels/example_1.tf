# Manage an active label and an archived label
resource "github_issue_labels" "test_repo" {
  repository = "test-repo"

  label {
    name  = "Urgent"
    color = "FF0000"
  }

  label {
    name     = "Legacy"
    color    = "FF0000"
    archived = true
  }
}
