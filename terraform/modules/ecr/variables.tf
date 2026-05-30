# modules/ecr/variables.tf

variable "repository_names" {
  description = "List of ECR repository names to create"
  type        = list(string)
  default     = ["configmirror"]
}

variable "allowed_pull_arns" {
  description = "IAM ARNs (e.g. EKS node role) allowed to pull images"
  type        = list(string)
  default     = []
}