include "root" {
  path = find_in_parent_folders("root.hcl")
}
locals {
  env = read_terragrunt_config(find_in_parent_folders("env.hcl")).locals
}
terraform {
  source = "../../../modules/rds"
}
dependency "vpc" {
  config_path = "../vpc"
  mock_outputs_allowed_terraform_commands = ["validate", "plan", "init"]
  mock_outputs = {
    vpc_id             = "vpc-mock00000000"
    private_subnet_ids = ["subnet-mock0001", "subnet-mock0002"]
  }
}
inputs = {
  vpc_id             = dependency.vpc.outputs.vpc_id
  private_subnet_ids = dependency.vpc.outputs.private_subnet_ids
  instance_class      = local.env.rds_instance_class
  engine_version      = local.env.rds_engine_version
  db_name             = local.env.rds_db_name
  username            = local.env.rds_username
  multi_az            = local.env.rds_multi_az
  deletion_protection = local.env.rds_deletion_protect
  skip_final_snapshot = local.env.rds_skip_final_snap
}