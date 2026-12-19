---
title: Install zuzu
description: Add zuzu to a Go module, or install the command zuzu from Homebrew, apt, dnf, a release or Go. zuzu is pure Go, so it needs no cgo, no C library and no browser.
sidebar:
  order: 1
---

zuzu is a Go library and a command. The library draws a chart in your program. The command `zuzu` draws a file of Mermaid, Graphviz, Vega or Vega-Lite as SVG, PNG or PDF, with no program of your own.

## The library

zuzu is the Go module `github.com/xo/zuzu`. Add it to your module:

```bash
go get github.com/xo/zuzu
```

zuzu is pure Go. It builds with `CGO_ENABLED=0`, for every platform that Go builds for, and for WebAssembly. It reads no file and makes no request of its own. A spec that names its data by `url` reads it through a loader that you give, as [Data from files](/guides/data/) shows.

## What the module holds

The package `zuzu` reads a spec and draws it. These packages hold the rest:

| Package | What it holds |
| --- | --- |
| `github.com/xo/zuzu/theme` | the modes, the color schemes and the looks |
| `github.com/xo/zuzu/text/excalifont` | Excalifont, the font of the look drawn by hand |
| `github.com/xo/zuzu/text/mono`, `humanist`, `serif`, `rounded` | four more fonts: IBM Plex Mono, Inter, IBM Plex Serif and Nunito |
| `github.com/xo/zuzu/text/emoji` | Noto Color Emoji |
| `github.com/xo/zuzu/icons/...` | packs of icons for Mermaid, such as `fa`, `mdi` and `carbon` |
| `github.com/xo/zuzu/elk` | the layout engine ELK, in a module of its own under the EPL-2.0 |

A font or a pack of icons is in a package of its own. A program that does not import the package does not hold its data.

The API reference is at [pkg.go.dev/github.com/xo/zuzu](https://pkg.go.dev/github.com/xo/zuzu).

## The command

The command is one program, `zuzu` (`zuzu.exe` on Windows). It holds the fonts, the emoji, the icons and the layout engine ELK, so it needs no other file.

### Homebrew (macOS and Linux)

```bash
brew install xo/xo/zuzu
```

### Debian and Ubuntu

The apt repository at `apt.xoxo.sh` has zuzu for amd64 and arm64. The package holds the static program of a release and depends on nothing, so it installs on every release of Debian and Ubuntu. The repository holds the other programs of xo too, so the key and the source take the name `xo`. If you added the repository for another program of xo, go to step 3.

1. Add the signing key and the repository:

   ```bash
   sudo install -d -m 0755 /etc/apt/keyrings
   sudo curl -fsSLo /etc/apt/keyrings/xo.gpg https://apt.xoxo.sh/zuzu.gpg
   echo 'deb [signed-by=/etc/apt/keyrings/xo.gpg] https://apt.xoxo.sh stable main' \
     | sudo tee /etc/apt/sources.list.d/xo.list
   ```

   Add the repository only once. A second source for it with another key file stops `apt update` with the error "Conflicting values set for option Signed-By".

2. Make sure that the key is the key of the repository. Its fingerprint is `676217B50889051349CA59A528421EF60123BBBF`:

   ```bash
   gpg --show-keys /etc/apt/keyrings/xo.gpg
   ```

3. Install zuzu:

   ```bash
   sudo apt update
   sudo apt install zuzu
   ```

`sudo apt upgrade` installs each new release.

### RHEL and Fedora

The RPM repository at `rpm.xoxo.sh` has zuzu for x86_64 and aarch64. It works with dnf and yum on RHEL, CentOS Stream, Rocky Linux, AlmaLinux, Oracle Linux, Fedora and Amazon Linux. The package holds the static program of a release and depends on nothing.

1. Add the repository:

   ```bash
   sudo curl -fsSLo /etc/yum.repos.d/zuzu.repo https://rpm.xoxo.sh/zuzu.repo
   ```

2. Install zuzu:

   ```bash
   sudo dnf install zuzu
   ```

   dnf asks to import the signing key the first time. Make sure that its fingerprint is `676217B50889051349CA59A528421EF60123BBBF`, the same key as the apt repository.

On openSUSE, add the repository with `sudo zypper addrepo https://rpm.xoxo.sh/zuzu.repo`, then run `sudo zypper install zuzu`.

`sudo dnf upgrade` installs each new release.

### A release

1. Download the file for your system from the [releases of zuzu](https://github.com/xo/zuzu/releases). Each release has Linux, macOS and Windows, on amd64 and arm64.
2. Extract `zuzu` or `zuzu.exe` from the `.tar.bz2` or `.zip` file.
3. Move the program to a directory in your `PATH` (Linux and macOS) or `%PATH%` (Windows).

### Go

The command needs Go 1.27.3 or later:

```bash
go install github.com/xo/zuzu/cmd/zuzu@latest
```

### Make sure that it works

```bash
zuzu --version
```

zuzu prints its version. This command draws a Mermaid file as SVG:

```bash
zuzu flow.mmd > flow.svg
```

`zuzu --help` lists the flags, such as `-o` for the output file, `-m dark` for the dark mode and `--scheme` for a color scheme.
