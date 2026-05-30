# ─────────────────────────────────────────────
# modules/ecr/main.tf
# Creates one ECR repository per name in the list,
# with image scanning and a lifecycle policy.
# ─────────────────────────────────────────────

resource "aws_ecr_repository" "this" {
  for_each = toset(var.repository_names)

  name                 = each.value
  image_tag_mutability = "MUTABLE"

  image_scanning_configuration {
    scan_on_push = true   # Scan every pushed image for CVEs
  }

  tags = {
    Name = each.value
  }
}

# Keep only the 20 most recent images to control storage costs
resource "aws_ecr_lifecycle_policy" "this" {
  for_each   = aws_ecr_repository.this
  repository = each.value.name

  policy = jsonencode({
    rules = [
      {
        rulePriority = 1
        description  = "Expire untagged images after 7 days"
        selection = {
          tagStatus   = "untagged"
          countType   = "sinceImagePushed"
          countUnit   = "days"
          countNumber = 7
        }
        action = { type = "expire" }
      },
      {
        rulePriority = 2
        description  = "Keep last 20 tagged images"
        selection = {
          tagStatus   = "any"
          countType   = "imageCountMoreThan"
          countNumber = 20
        }
        action = { type = "expire" }
      }
    ]
  })
}

# Allow EKS nodes to pull images from ECR
data "aws_iam_policy_document" "ecr_pull" {
  statement {
    sid    = "AllowEKSPull"
    effect = "Allow"

    principals {
      type        = "AWS"
      identifiers = var.allowed_pull_arns
    }

    actions = [
      "ecr:GetDownloadUrlForLayer",
      "ecr:BatchGetImage",
      "ecr:BatchCheckLayerAvailability",
    ]
  }
}

resource "aws_ecr_repository_policy" "this" {
  for_each   = length(var.allowed_pull_arns) > 0 ? aws_ecr_repository.this : {}
  repository = each.value.name
  policy     = data.aws_iam_policy_document.ecr_pull.json
}