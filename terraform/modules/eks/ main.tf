# ─────────────────────────────────────────────
# modules/eks/main.tf
# Creates: EKS control plane, managed node group,
#          IRSA (IAM Roles for Service Accounts)
# ─────────────────────────────────────────────

module "eks" {
  source  = "terraform-aws-modules/eks/aws"
  version = "~> 20.0"

  cluster_name    = var.cluster_name
  cluster_version = var.cluster_version

  vpc_id     = var.vpc_id
  subnet_ids = var.private_subnet_ids

  # Allow public kubectl access (restrict CIDR in prod)
  cluster_endpoint_public_access       = true
  cluster_endpoint_public_access_cidrs = var.allowed_cidr_blocks

  # Enable IRSA so pods can assume IAM roles via OIDC
  enable_irsa = true

  # Managed node group – general workloads
  eks_managed_node_groups = {
    general = {
      name           = "${var.cluster_name}-general"
      instance_types = var.node_instance_types
      capacity_type  = "ON_DEMAND"

      min_size     = var.node_min_size
      max_size     = var.node_max_size
      desired_size = var.node_desired_size

      # Use latest EKS-optimised AMI
      use_latest_ami_release_version = true

      labels = {
        role        = "general"
        environment = var.environment
      }

      taints = []
    }
  }

  # Cluster add-ons
  cluster_addons = {
    coredns = {
      most_recent = true
    }
    kube-proxy = {
      most_recent = true
    }
    vpc-cni = {
      most_recent = true
    }
    aws-ebs-csi-driver = {
      most_recent = true
    }
  }

  tags = {
    Project     = var.project
    Environment = var.environment
  }
}