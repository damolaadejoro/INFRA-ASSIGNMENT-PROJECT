include "root" {
  path = find_in_parent_folders("root.hcl")
}

locals {
  env_vars    = read_terragrunt_config(find_in_parent_folders("env.hcl"))
  project     = local.env_vars.locals.project
  environment = local.env_vars.locals.environment
}

terraform {
  source = "${get_repo_root()}//terraform/modules/vpc"
}

inputs = {
  project     = local.project
  environment = local.environment
  vpc_cidr    = "10.0.0.0/16"
  az_count    = 2
  public_subnet_cidrs  = ["10.0.1.0/24", "10.0.2.0/24"]
  private_subnet_cidrs = ["10.0.10.0/24", "10.0.11.0/24"]
}