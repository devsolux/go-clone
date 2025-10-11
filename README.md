# go-clone

[![Build Status](https://github.com/devsolux/go-clone/actions/workflows/go.yaml/badge.svg)](https://github.com/devsolux/go-clone/actions/workflows/go.yaml)
[![License](https://img.shields.io/github/license/devsolux/go-clone)](/LICENSE)
[![Release](https://img.shields.io/github/v/release/devsolux/go-clone.svg)](https://github.com/devsolux/go-clone/releases/latest)

> Clone a website — fast and simple!

go-clone downloads a website to a local folder, grabbing HTML, CSS, JS, images and other assets while preserving the
original site’s relative link structure. Open any saved page in your browser and navigate the mirrored site just like
the live version.

Download

- Precompiled binaries for Windows, macOS and Linux are available on the releases page:
  https://github.com/devsolux/go-clone/releases

Install (with Go)

- If you have the Go toolchain and modules enabled:

```bash
go install github.com/devsolux/go-clone@latest
go-clone <url> [options]
```

Options

- Common CLI options:

```bash
OPTIONS:
  -C, --cookie strings        Pre-set these cookies
  -h, --help                  Show help for go-clone
  -o, --open                  Automatically open the saved site in the default browser
  -p, --proxy_string string   Proxy connection string (supports http and socks5). See: https://pkg.go.dev/github.com/gocolly/colly#Collector.SetProxy
  -s, --serve                 Serve the generated files using Echo
  -P, --servePort int         Port to serve on (default: 5000)
  -u, --user_agent string     Custom User-Agent header
```

Notes

- The mirrored site keeps relative links so you can browse offline.
- Use the --serve flag to quickly preview the mirror via a local web server.

## Usage Binary (check releases)

```bash
curl -L -o go-clone_0.1.0_darwin_arm64.tar.gz https://github.com/devsolux/go-clone/releases/download/v0.1.0/go-clone_0.1.0_darwin_arm64.tar.gz
tar -xzf go-clone_0.1.0_darwin_arm64.tar.gz
cd go-clone_0.1.0_darwin_arm64
sudo mv go-clone /usr/local/bin/go-clone
chmod +x /usr/local/bin/go-clone

which go-clone
go-clone --help
```

## Installed Modules

```bash

go mod init github.com/devsolux/go-clone

# Pinned versions
go get github.com/PuerkitoBio/goquery@v1.10.3
go get github.com/labstack/echo/v4@v4.13.4

# Latest versions
go get github.com/gocolly/colly/v2@latest
go get github.com/spf13/cobra@latest

go mod tidy
```

## License

This project is licensed under the terms described in the [LICENSE](LICENSE) file.

