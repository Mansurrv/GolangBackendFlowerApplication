# Terraform (AWS) - 3 VM cluster

Creates 3 EC2 instances in the default VPC:
- 1 master
- 2 workers

Also creates a Security Group allowing:
- SSH: 22
- HTTP: 80
- HTTPS: 443
- Kubernetes API: 6443
- Prometheus: 9090
- Grafana: 3000

## Usage

```bash
cd infra/terraform/aws
terraform init
terraform apply
```

Required variables:
- `key_name` (existing EC2 key pair name)

