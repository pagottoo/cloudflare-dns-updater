# Cloudflare DNS Updater

This Go script updates a Cloudflare DNS A record with the current public IPv4 address of the machine running the script.

## Prerequisites

- Go 1.20 or higher
- A Cloudflare account
- An API Token with permissions to edit DNS records for your zone
- The Zone ID of your domain

## Configuration

The script uses environment variables for configuration:

- `CF_API_TOKEN`: Your Cloudflare API Token
- `CF_ZONE_ID`: The Zone ID of your domain
- `CF_RECORD_NAME`: The full DNS record name to update (e.g., `sub.example.com`)

## Usage

1.  Set the environment variables:

    ```bash
    export CF_API_TOKEN="your_api_token"
    export CF_ZONE_ID="your_zone_id"
    export CF_RECORD_NAME="sub.example.com"
    ```

2.  Run the script:

    ```bash
    go run main.go
    ```

## Building

To build a binary:

```bash
go build -o cf-updater main.go
```

Then run it:

```bash
./cf-updater
```

## Automation

You can set up a cron job to run this script periodically to keep your DNS record updated.

## Docker

To build the Docker image:

```bash
docker build -t cloudflare-dns-updater .
```

To run the container locally:

```bash
docker run --rm \
  -e CF_API_TOKEN="your_api_token" \
  -e CF_ZONE_ID="your_zone_id" \
  -e CF_RECORD_NAME="sub.example.com" \
  cloudflare-dns-updater
```

## Kubernetes

Manifests are located in the `k8s/` directory.

1.  Edit `k8s/config.yaml` with your configuration and secrets.
2.  Apply the configuration:
    ```bash
    kubectl apply -f k8s/config.yaml
    ```
3.  Edit `k8s/cronjob.yaml` to set your image repository.
    *   The GitHub Action in this repo publishes to `ghcr.io/<your-username>/cloudflare-dns-updater`.
4.  Apply the CronJob:
    ```bash
    kubectl apply -f k8s/cronjob.yaml
    ```

## CI/CD

This repository includes a GitHub Action workflow (`.github/workflows/docker-publish.yml`) that automatically builds and pushes a multi-arch Docker image (linux/amd64, linux/arm64) to the GitHub Container Registry (GHCR) on pushes to the `main` branch or when a tag starting with `v` is pushed.
