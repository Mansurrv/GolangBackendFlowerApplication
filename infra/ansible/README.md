# Ansible

This folder contains a minimal, self-contained playbook to:
- install Docker Engine
- initialize Docker Swarm on the master node
- join worker nodes to the swarm
- deploy the stack (`infra/swarm/docker-compose.yml`)

## Inventory

Copy `inventory.example.ini` to `inventory.ini` and set real IPs / SSH user.

## Run

```bash
cd infra/ansible
ansible-playbook -i inventory.ini site.yml
```

