# modules/rds/variables.tf

variable "project" {
  description = "Project name"
  type        = string
}

variable "environment" {
  description = "Deployment environment"
  type        = string
}

variable "vpc_id" {
  description = "VPC ID where RDS will be placed"
  type        = string
}

variable "db_subnet_group_name" {
  description = "Name of the DB subnet group (from VPC module output)"
  type        = string
}

variable "eks_node_security_group_id" {
  description = "Security group ID of EKS nodes – allowed to reach RDS"
  type        = string
}

variable "instance_class" {
  description = "RDS instance type"
  type        = string
  default     = "db.t3.micro"
}

variable "allocated_storage" {
  description = "Initial allocated storage in GB"
  type        = number
  default     = 20
}

variable "db_name" {
  description = "Name of the default database"
  type        = string
  default     = "configmirror"
}

variable "db_username" {
  description = "Master DB username"
  type        = string
  default     = "pawapay_admin"
}