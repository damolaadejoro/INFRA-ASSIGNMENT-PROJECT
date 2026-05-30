# ─────────────────────────────────────────────
# modules/rds/main.tf
# Creates: PostgreSQL RDS instance (private),
#          security group, subnet group.
# Credentials stored in AWS Secrets Manager.
# ─────────────────────────────────────────────

# Security group: allow Postgres only from EKS nodes
resource "aws_security_group" "rds" {
  name        = "${var.project}-${var.environment}-rds-sg"
  description = "Allow PostgreSQL traffic from EKS node security group"
  vpc_id      = var.vpc_id

  ingress {
    description     = "PostgreSQL from EKS nodes"
    from_port       = 5432
    to_port         = 5432
    protocol        = "tcp"
    security_groups = [var.eks_node_security_group_id]
  }

  egress {
    from_port   = 0
    to_port     = 0
    protocol    = "-1"
    cidr_blocks = ["0.0.0.0/0"]
  }

  tags = {
    Name = "${var.project}-${var.environment}-rds-sg"
  }
}

module "rds" {
  source  = "terraform-aws-modules/rds/aws"
  version = "~> 6.0"

  identifier = "${var.project}-${var.environment}-db"

  # Engine
  engine               = "postgres"
  engine_version       = "15"
  family               = "postgres15"
  major_engine_version = "15"
  instance_class       = var.instance_class

  # Storage
  allocated_storage     = var.allocated_storage
  max_allocated_storage = var.allocated_storage * 2   # Auto-scaling up to 2x

  # Database
  db_name  = var.db_name
  username = var.db_username
  port     = 5432

  # Store password in AWS Secrets Manager automatically
  manage_master_user_password = true

  # Networking
  db_subnet_group_name   = var.db_subnet_group_name
  vpc_security_group_ids = [aws_security_group.rds.id]
  publicly_accessible    = false

  # HA: multi-AZ in prod, single-AZ in dev
  multi_az = var.environment == "prod"

  # Backups
  backup_retention_period = var.environment == "prod" ? 7 : 1
  backup_window           = "03:00-04:00"
  maintenance_window      = "Mon:04:00-Mon:05:00"

  # Don't take a final snapshot in non-prod (speeds up destroy)
  skip_final_snapshot = var.environment != "prod"
  deletion_protection = var.environment == "prod"

  # Enhanced monitoring
  monitoring_interval    = 60
  monitoring_role_name   = "${var.project}-${var.environment}-rds-monitoring"
  create_monitoring_role = true

  # Parameter group
  parameters = [
    {
      name  = "log_connections"
      value = "1"
    },
    {
      name  = "log_disconnections"
      value = "1"
    }
  ]

  tags = {
    Project     = var.project
    Environment = var.environment
  }
}