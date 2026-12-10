# go-clone

[![Release](https://img.shields.io/github/v/release/devsolux/go-clone.svg)](https://github.com/devsolux/go-clone/releases/latest)
[![Release workflow](https://github.com/devsolux/go-clone/actions/workflows/go.yaml/badge.svg)](https://github.com/devsolux/go-clone/actions/workflows/go.yaml)
[![License](https://img.shields.io/github/license/devsolux/go-clone)](LICENSE)

go-clone saves a web page and the stylesheets, scripts, and images referenced directly by its HTML. It writes `index.html` and the downloaded assets to a folder named after the site's hostname, with local links to those assets.

## Install

Download the archive for your operating system and architecture from [GitHub Releases](https://github.com/devsolux/go-clone/releases). Binaries are available for Linux, macOS, and Windows on AMD64 and ARM64. Extract the archive and place `go-clone` or `go-clone.exe` in a directory on your `PATH`.

With Go 1.27.5 or later, you can also install from source.

```sh
go install github.com/devsolux/go-clone@latest
```

## Usage

```sh
go-clone https://example.com/
go-clone https://example.com/ --serve --open
go-clone https://example.com/ --serve --servePort 8080
```

The local preview listens on `127.0.0.1:5000` by default. Use `--open` to launch it in your browser and `Ctrl+C` to stop it. When cloning from a checkout of this repository, run the command from `mirrors/` to keep downloaded pages out of Git.

| Option | Description |
| --- | --- |
| `-C`, `--cookie` | Pre-set request cookies in `name=value` form. |
| `-o`, `--open` | Open the saved page or local preview in your default browser. |
| `-p`, `--proxy_string` | Use an HTTP, HTTPS, or SOCKS5 proxy URL. |
| `-s`, `--serve` | Start a local HTTP preview. |
| `-P`, `--servePort` | Set the preview port. Use `0` to choose an available port. |
| `-u`, `--user_agent` | Use a custom User-Agent header. |
| `-h`, `--help` | Show command help. |

Each URL captures one page. Links to other pages still point to the original site. Responsive image variants and assets loaded by CSS or JavaScript can still require a network connection.

## Verify a release

Download your archive, `checksums.txt`, and `checksums.txt.sigstore.json` into the same directory. Use Cosign to verify the checksum manifest and GNU `sha256sum` to check the archive.

```sh
cosign verify-blob --bundle checksums.txt.sigstore.json \
  --certificate-identity 'https://github.com/devsolux/go-clone/.github/workflows/go.yaml@refs/heads/main' \
  --certificate-oidc-issuer 'https://token.actions.githubusercontent.com' \
  checksums.txt &&
sha256sum --check --ignore-missing checksums.txt
```

## Development

```sh
go build ./...
go test -race ./...
go vet ./...
```

Install the pinned development tools with `make tools`, then run `make lint` and `make vulncheck`.

## Publish a release

Create and push a version tag for the commit you want to release. In GitHub, open **Actions → Release → Run workflow**, select `main`, and enter the tag. You can also dispatch the workflow with the GitHub CLI.

```sh
gh workflow run go.yaml --ref main -f tag=v1.2.3
```

GoReleaser builds the tagged source, signs the checksum manifest with Sigstore using GitHub Actions OIDC, and publishes the archives and verification files to GitHub Releases.

## License

[MIT](LICENSE)
