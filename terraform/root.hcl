locals {
  env_vars = read_terragrunt_config(find_in_parent_folders("env.hcl"))

  project     = local.env_vars.locals.project
  environment = local.env_vars.locals.environment
  aws_region  = local.env_vars.locals.aws_region
  aws_account = local.env_vars.locals.aws_account
}

remote_state {
  backend = "s3"
  config = {
    bucket         = "${local.project}-tfstate-${local.environment}-${local.aws_account}"
    key            = "${path_relative_to_include()}/terraform.tfstate"
    region         = local.aws_region
    encrypt        = true
    dynamodb_table = "${local.project}-tfstate-lock-${local.environment}"
  }
  generate = {
    path      = "backend.tf"
    if_exists = "overwrite_terragrunt"
  }
}

generate "provider" {
  path      = "provider.tf"
  if_exists = "overwrite_terragrunt"
  contents = <<-PROV
    terraform {
      required_version = ">= 1.6.0"
      required_providers {
        aws    = { source = "hashicorp/aws",    version = "~> 5.0" }
        random = { source = "hashicorp/random", version = "~> 3.6" }
      }
    }
    provider "aws" {
      region = "${local.aws_region}"
      default_tags {
        tags = {
          Project     = "${local.project}"
          Environment = "${local.environment}"
          ManagedBy   = "Terragrunt"
        }
      }
    }
  PROV
}

inputs = {
  project     = local.project
  environment = local.environment
  aws_region  = local.aws_region
  aws_account = local.aws_account
}

