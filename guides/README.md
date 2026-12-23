# IPTV OS 2.0 operator guide

[Server requirements](https://iptv-os.com/install) · [Features](https://iptv-os.com/features) · [Release notes](https://iptv-os.com/changelog) · [Service status](https://iptv-os.com/status)

IPTV OS runs on a server you manage. The panel is free to install, with optional paid modules. Bring your own media and the rights to distribute it.

## Prepare a server

Start with a fresh Ubuntu 26.04 LTS or 24.04 LTS server on amd64 or arm64. Allow at least 2 GB RAM and 20 GB disk space. We recommend 4 GB and 40 GB or more. Plan additional storage for media and backups. You need root or sudo access and ports 80 and 443 available.

Review the [server check script](https://iptv-os.com/check.sh) before running it on the server. It checks the operating system and processor and prints memory and root volume size. Verify free space and port availability separately.

```sh
curl -fsS https://iptv-os.com/check.sh | sh
```

## Set up the panel

Use the [installation guide](https://iptv-os.com/install) and [operator manual](https://docs.iptv-os.com/) to install 2.0.0 Stable. Streaming starts automatically on fresh installations. The command above only checks the server.

1. Choose a domain or a public IP. For automatic HTTPS, point the domain's DNS record to your server before installation.
2. After installation, open the address printed by the installer. Use the one-time setup token to create the owner account. Keep terminal output private.
3. Enable two-factor authentication and store backups off the server.
4. Add an authorized source and a stream, create a package and test playback with a test line. Review the [streaming guide](https://iptv-os.com/features/streaming) before adding load balancers.

## Plan a migration

Use the [migration guide](https://iptv-os.com/features/migrate) to check what the importer supports. Back up the source system, review the preview and verify a test installation before switching users over.

## Updates and help

Check the [changelog](https://iptv-os.com/changelog) before an update. Keep a separate backup you can restore.

- Ask general questions in [Discord](https://iptv-os.com/discord) under **questions-and-bugs**.
- Search [existing panel reports](https://github.com/IPTVOS/iptvos/issues) before [filing a panel issue](https://github.com/IPTVOS/iptvos/issues/new/choose). For the website, use the [website forms](https://github.com/IPTVOS/.github/issues/new/choose).
- [Report security concerns privately](https://github.com/IPTVOS/.github/blob/main/SECURITY.md). Never post tokens, server addresses, customer information or raw logs.
