# modules/rds/outputs.tf

output "db_endpoint" {
  description = "RDS instance endpoint (host:port)"
  value       = module.rds.db_instance_endpoint
}

output "db_host" {
  description = "RDS hostname only"
  value       = module.rds.db_instance_address
}

output "db_name" {
  description = "Database name"
  value       = module.rds.db_instance_name
}

output "db_secret_arn" {
  description = "ARN of the Secrets Manager secret holding the DB password"
  value       = module.rds.db_instance_master_user_secret_arn
}

output "db_security_group_id" {
  description = "ID of the RDS security group"
  value       = aws_security_group.rds.id
}