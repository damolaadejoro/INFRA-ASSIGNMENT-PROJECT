include "root" {
  path = find_in_parent_folders("root.hcl")
}

locals {
  env = read_terragrunt_config(find_in_parent_folders("env.hcl")).locals
}

terraform {
  source = "../../../modules/eks"
}

dependency "vpc" {
  config_path = "../vpc"
  mock_outputs_allowed_terraform_commands = ["validate", "plan", "init"]
  mock_outputs = {
    vpc_id             = "vpc-mock00000000"
    private_subnet_ids = ["subnet-mock0001", "subnet-mock0002"]
    public_subnet_ids  = ["subnet-mock0003", "subnet-mock0004"]
  }
}

inputs = {
  vpc_id             = dependency.vpc.outputs.vpc_id
  private_subnet_ids = dependency.vpc.outputs.private_subnet_ids
  public_subnet_ids  = dependency.vpc.outputs.public_subnet_ids
  cluster_version    = local.env.cluster_version
  node_instance_type = local.env.node_instance_type
  node_desired_count = local.env.node_desired_count
  node_min_count     = local.env.node_min_count
  node_max_count     = local.env.node_max_count
  use_spot_instances = local.env.use_spot_instances
  ami_type           = "AL2_x86_64"
  public_api_endpoint   = true
  additional_admin_arns = []
}
