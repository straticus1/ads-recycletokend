# ADS RecycleTokenD

**ADS RecycleTokenD** - Automatic token refresh for Oracle Cloud Infrastructure (OCI) and other cloud providers.

ADS RecycleTokenD is a background daemon that monitors and automatically refreshes cloud authentication tokens before they expire, solving the annoying problem of expired tokens interrupting your workflow.

## Features

- **Multi-Cloud Support**: Plugin architecture supporting OCI, AWS, GCP, Azure, Cloudflare
- **Automatic Refresh**: Monitors tokens and refreshes them before expiration
- **HTTP API**: Local REST API for querying token status and triggering refreshes
- **Daemon Mode**: Run in background or foreground with systemd support
- **Easy CLI**: Simple commands for setup, management, and client operations
- **Cloud Deployment**: Ansible playbooks for easy deployment to cloud instances

## Supported Providers

- **OCI** - Oracle Cloud Infrastructure authentication
- **Docker** - Oracle Container Registry (OCIR) authentication
- **AWS** - AWS CLI and SSO token management
- **GCP** - Google Cloud Platform authentication
- **Azure** - Azure CLI authentication
- **Cloudflare** - Cloudflare API token validation

## Installation

### From Source

```bash
git clone https://github.com/yourusername/ads-recycletokend.git
cd ads-recycletokend
make build
make install
```

### Pre-built Binaries

Download from the [releases page](https://github.com/yourusername/ads-recycletokend/releases).

## Quick Start

### 1. Interactive Setup

```bash
ads-recycletokend setup
```

This will walk you through configuring tokens for your cloud providers.

### 2. Start the Daemon

```bash
# Run in background (daemon mode)
ads-recycletokend daemon start -d

# Or run in foreground
ads-recycletokend daemon start -f
```

### 3. Check Status

```bash
# Daemon status
ads-recycletokend daemon status

# List all tokens
ads-recycletokend client list

# Check specific token
ads-recycletokend client status my-token-name

# Force refresh
ads-recycletokend client refresh my-token-name
```

## Configuration

Configuration is stored in JSON format at:
- `~/.ads-recycletokend/config.json` (user)
- `/etc/ads-recycletokend/config.json` (system)

### Example Configuration

```json
{
  "log_level": "info",
  "check_interval": "5m",
  "refresh_threshold": "30m",
  "http_port": 8765,
  "http_host": "127.0.0.1",
  "pid_file": "/Users/ryan/.ads-recycletokend/ads-recycletokend.pid",
  "log_file": "/Users/ryan/.ads-recycletokend/ads-recycletokend.log",
  "tokens": [
    {
      "name": "oci-main",
      "provider": "oci",
      "enabled": true,
      "config": {
        "profile": "DEFAULT",
        "region": "us-ashburn-1"
      }
    },
    {
      "name": "aws-main",
      "provider": "aws",
      "enabled": true,
      "config": {
        "profile": "default",
        "region": "us-east-1"
      }
    }
  ]
}
```

## CLI Commands

### Daemon Management

```bash
# Start daemon
ads-recycletokend daemon start [--daemon|-d] [--foreground|-f]

# Stop daemon
ads-recycletokend daemon stop

# Restart daemon
ads-recycletokend daemon restart

# Check status
ads-recycletokend daemon status
```

### Client Operations

```bash
# List all monitored tokens
ads-recycletokend client list

# Get status of specific token
ads-recycletokend client status <token-name>

# Force refresh token
ads-recycletokend client refresh <token-name>

# Check daemon health
ads-recycletokend client health
```

### Setup

```bash
# Interactive setup wizard
ads-recycletokend setup

# Specify config file
ads-recycletokend --config /path/to/config.json setup
```

## HTTP API

The daemon exposes a local HTTP API on `http://localhost:8765` (configurable):

### Endpoints

**GET /health**
```bash
curl http://localhost:8765/health
```

**GET /list**
```bash
curl http://localhost:8765/list
```

**GET /status?name=<token-name>**
```bash
curl http://localhost:8765/status?name=oci-main
```

**POST /refresh?name=<token-name>**
```bash
curl -X POST http://localhost:8765/refresh?name=oci-main
```

## Cloud Deployment

### Ansible Deployment

Deploy to cloud instances using Ansible:

```bash
# Update inventory and configuration
vi deploy/ansible/inventory.yml
vi deploy/ansible/group_vars/all.yml

# Deploy
make deploy

# Or deploy local build
make deploy-local
```

See [deploy/ansible/README.md](deploy/ansible/README.md) for detailed deployment instructions.

## Provider Configuration

### OCI (Oracle Cloud Infrastructure)

```json
{
  "name": "oci-main",
  "provider": "oci",
  "enabled": true,
  "config": {
    "profile": "DEFAULT",
    "region": "us-ashburn-1"
  }
}
```

### Docker (Oracle Container Registry)

```json
{
  "name": "oci-docker",
  "provider": "docker",
  "enabled": true,
  "config": {
    "registry": "us-ashburn-1.ocir.io",
    "profile": "DEFAULT"
  }
}
```

### AWS

```json
{
  "name": "aws-main",
  "provider": "aws",
  "enabled": true,
  "config": {
    "profile": "default",
    "region": "us-east-1"
  }
}
```

### GCP (Google Cloud Platform)

```json
{
  "name": "gcp-main",
  "provider": "gcp",
  "enabled": true,
  "config": {
    "project": "my-project-id"
  }
}
```

### Azure

```json
{
  "name": "azure-main",
  "provider": "azure",
  "enabled": true,
  "config": {
    "subscription": "my-subscription-id"
  }
}
```

### Cloudflare

```json
{
  "name": "cloudflare-main",
  "provider": "cloudflare",
  "enabled": true,
  "config": {
    "api_token": "your-api-token"
  }
}
```

Or use environment variable:
```bash
export CLOUDFLARE_API_TOKEN=your-token
```

## Development

### Building

```bash
# Build for current platform
make build

# Build for all platforms
make build-all

# Run tests
make test

# Format code
make fmt
```

### Project Structure

```
ads-recycletokend/
├── cmd/
│   └── ads-recycletokend/        # Main entry point
├── internal/
│   ├── api/                 # HTTP API server
│   ├── cli/                 # CLI commands
│   ├── config/              # Configuration management
│   ├── daemon/              # Daemon process management
│   └── token/               # Token manager
├── pkg/
│   └── provider/            # Cloud provider plugins
│       ├── provider.go      # Provider interface
│       ├── oci/             # OCI provider
│       ├── docker/          # Docker/OCIR provider
│       ├── aws/             # AWS provider
│       ├── gcp/             # GCP provider
│       ├── azure/           # Azure provider
│       └── cloudflare/      # Cloudflare provider
└── deploy/
    └── ansible/             # Ansible playbooks
```

### Adding a New Provider

1. Create a new provider package in `pkg/provider/yourprovider/`
2. Implement the `Provider` interface:

```go
package yourprovider

import "github.com/yourusername/ads-recycletokend/pkg/provider"

type YourProvider struct{}

func init() {
    provider.Register("yourprovider", &YourProvider{})
}

func (p *YourProvider) Name() string {
    return "yourprovider"
}

func (p *YourProvider) ValidateConfig(config map[string]interface{}) error {
    // Validate configuration
    return nil
}

func (p *YourProvider) CheckToken(config map[string]interface{}) (*provider.TokenInfo, error) {
    // Check token validity
    return &provider.TokenInfo{
        Valid:     true,
        ExpiresAt: time.Now().Add(1 * time.Hour),
    }, nil
}

func (p *YourProvider) RefreshToken(config map[string]interface{}) error {
    // Refresh the token
    return nil
}
```

3. Import in `cmd/ads-recycletokend/main.go`:

```go
_ "github.com/yourusername/ads-recycletokend/pkg/provider/yourprovider"
```

## Use Cases

- **CI/CD Pipelines**: Keep tokens fresh for automated deployments
- **Development Environments**: Never interrupt your flow with expired tokens
- **Multi-Cloud Operations**: Manage tokens across multiple cloud providers
- **Container Registries**: Automated Docker login for container operations
- **Long-Running Services**: Ensure services always have valid credentials

## Troubleshooting

### Daemon Won't Start

Check logs:
```bash
tail -f ~/.ads-recycletokend/ads-recycletokend.log
```

Check if already running:
```bash
ads-recycletokend daemon status
```

### Token Refresh Fails

Check provider CLI tools are installed and configured:
```bash
# OCI
oci session authenticate

# AWS
aws sts get-caller-identity

# GCP
gcloud auth list

# Azure
az account show
```

### API Not Responding

Verify daemon is running and check the port:
```bash
ads-recycletokend daemon status
netstat -an | grep 8765
```

## License

MIT License - see LICENSE file for details

## Contributing

Contributions welcome! Please open an issue or submit a pull request.
