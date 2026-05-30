# modules/ecr/outputs.tf

output "repository_urls" {
  description = "Map of repository name → URL (used in CI/CD)"
  value       = { for k, v in aws_ecr_repository.this : k => v.repository_url }
}

output "repository_arns" {
  description = "Map of repository name → ARN"
  value       = { for k, v in aws_ecr_repository.this : k => v.arn }
}