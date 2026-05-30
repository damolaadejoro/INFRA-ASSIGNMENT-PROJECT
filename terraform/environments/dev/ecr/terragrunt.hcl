include "root" {
  path = find_in_parent_folders("root.hcl")
}
locals {
  env = read_terragrunt_config(find_in_parent_folders("env.hcl")).locals
}
terraform {
  source = "../../../modules/ecr"
}

dependency "eks" {
  config_path = "../eks"
  mock_outputs_allowed_terraform_commands = ["validate", "plan", "init"]
  mock_outputs = {
    node_group_role_arn = "arn:aws:iam::123456789012:role/mock-node-role"
  }
}
inputs = {
  repositories          = local.env.ecr_repositories
  image_retention_count = local.env.ecr_retention_count
  untagged_expiry_days  = local.env.ecr_untagged_days
  allowed_push_arns  = ["arn:aws:iam::${local.env.aws_account}:role/${local.env.project}-github-actions-${local.env.environment}"]
  eks_node_role_arns = [dependency.eks.outputs.node_group_role_arn]
}