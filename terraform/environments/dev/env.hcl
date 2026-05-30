locals {
  project     = "pawapay"
  environment = "dev"
  aws_region  = "eu-west-1"
  aws_account = "658150330796"

  vpc_cidr             = "10.0.0.0/16"
  public_subnet_cidrs  = ["10.0.1.0/24", "10.0.2.0/24"]
  private_subnet_cidrs = ["10.0.10.0/24", "10.0.11.0/24"]
  az_count             = 2

  cluster_version    = "1.29"
  node_instance_type = "t3.medium"
  node_desired_count = 2
  node_min_count     = 1
  node_max_count     = 3
  use_spot_instances = false

  rds_instance_class   = "db.t3.micro"
  rds_engine_version   = "15.4"
  rds_db_name          = "configmirror"
  rds_username         = "pawapay_admin"
  rds_multi_az         = false
  rds_deletion_protect = false
  rds_skip_final_snap  = true

  ecr_repositories    = ["configmirror-operator"]
  ecr_retention_count = 10
  ecr_untagged_days   = 1
}
