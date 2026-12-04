data "github_issue_labels" "test" {
  repository = "example_repository"
}

output "active_labels" {
  value = [for label in data.github_issue_labels.test.labels : label.name if !label.archived]
}
