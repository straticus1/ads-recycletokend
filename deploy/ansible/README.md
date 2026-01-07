# ADS RecycleTokenD Ansible Deployment

This directory contains Ansible playbooks for deploying ADS RecycleTokenD to cloud instances.

## Prerequisites

- Ansible 2.9+
- SSH access to target hosts
- Sudo privileges on target hosts

## Quick Start

1. Update inventory file with your hosts:
```bash
vi inventory.yml
```

2. Configure tokens in group_vars:
```bash
vi group_vars/all.yml
```

3. Deploy:
```bash
ansible-playbook -i inventory.yml playbook.yml
```

## Directory Structure

```
deploy/ansible/
├── inventory.yml              # Host inventory
├── playbook.yml              # Main playbook
├── group_vars/
│   └── all.yml              # Global variables and token configs
└── templates/
    ├── config.json.j2        # Configuration template
    └── ads-recycletokend.service.j2  # Systemd service template
```

## Configuration

### Inventory Variables

- `ads-recycletokend_version`: Version to deploy (default: latest)
- `ads-recycletokend_user`: Service user (default: ads-recycletokend)
- `ads-recycletokend_group`: Service group (default: ads-recycletokend)
- `ads-recycletokend_install_dir`: Installation directory (default: /opt/ads-recycletokend)
- `ads-recycletokend_config_dir`: Config directory (default: /etc/ads-recycletokend)
- `ads-recycletokend_log_dir`: Log directory (default: /var/log/ads-recycletokend)
- `ads-recycletokend_http_port`: HTTP API port (default: 8765)
- `ads-recycletokend_check_interval`: Token check interval (default: 5m)
- `ads-recycletokend_refresh_threshold`: Refresh threshold (default: 30m)

### Token Configuration

Edit `group_vars/all.yml` to configure tokens:

```yaml
ads-recycletokend_tokens:
  - name: "my-oci-token"
    provider: "oci"
    enabled: true
    config:
      profile: "DEFAULT"
      region: "us-ashburn-1"

  - name: "my-aws-token"
    provider: "aws"
    enabled: true
    config:
      profile: "default"
      region: "us-east-1"
```

## Deployment Scenarios

### Production Deployment

```bash
ansible-playbook -i inventory.yml playbook.yml --extra-vars "ads-recycletokend_version=v1.0.0"
```

### Development Deployment (Local Binary)

```bash
ansible-playbook -i inventory.yml playbook.yml --extra-vars "ads-recycletokend_version=local"
```

### Specific Hosts

```bash
ansible-playbook -i inventory.yml playbook.yml --limit prod-1
```

## Management Commands

### Check Status

```bash
ansible ads-recycletokend -i inventory.yml -m shell -a "systemctl status ads-recycletokend"
```

### View Logs

```bash
ansible ads-recycletokend -i inventory.yml -m shell -a "journalctl -u ads-recycletokend -n 100"
```

### Restart Service

```bash
ansible ads-recycletokend -i inventory.yml -m systemd -a "name=ads-recycletokend state=restarted" --become
```

## Cloud-Specific Notes

### Oracle Cloud Infrastructure (OCI)

Ensure the OCI CLI is configured on target hosts:
```bash
ansible ads-recycletokend -i inventory.yml -m shell -a "oci session authenticate"
```

### AWS

Configure AWS credentials:
```bash
ansible ads-recycletokend -i inventory.yml -m shell -a "aws configure"
```

### GCP

Install and configure gcloud:
```bash
ansible ads-recycletokend -i inventory.yml -m shell -a "gcloud auth login"
```

### Azure

Install and configure Azure CLI:
```bash
ansible ads-recycletokend -i inventory.yml -m shell -a "az login"
```

## Troubleshooting

### Service Won't Start

Check logs:
```bash
journalctl -u ads-recycletokend -xe
```

Check configuration:
```bash
/opt/ads-recycletokend/ads-recycletokend --config /etc/ads-recycletokend/config.json daemon start --foreground
```

### API Not Responding

Check if service is running:
```bash
systemctl status ads-recycletokend
```

Test API:
```bash
curl http://localhost:8765/health
```

### Token Refresh Failing

Check token status:
```bash
/opt/ads-recycletokend/ads-recycletokend client list --config /etc/ads-recycletokend/config.json
```

Manually refresh:
```bash
/opt/ads-recycletokend/ads-recycletokend client refresh <token-name> --config /etc/ads-recycletokend/config.json
```
