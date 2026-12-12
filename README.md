<div align="center">

<a href="https://cobra.dev">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset=".github/cobra-logo-dark.svg">
    <source media="(prefers-color-scheme: light)" srcset=".github/cobra-logo-light.svg">
    <img alt="Cobra" src=".github/cobra-logo-light.svg" height="64">
  </picture>
</a>

**A Commander for modern Go CLI interactions.**

[Website](https://cobra.dev) · [Docs](https://cobra.dev/docs/) · [Go Reference](https://pkg.go.dev/github.com/spf13/cobra) · [Used by 225k+ repos](https://github.com/spf13/cobra/network/dependents) · [Sponsor](https://github.com/sponsors/spf13)

[![Test](https://img.shields.io/github/actions/workflow/status/spf13/cobra/test.yml?branch=main&style=flat-square&label=test&logo=githubactions&logoColor=white)](https://github.com/spf13/cobra/actions?query=workflow%3ATest)
[![Go Reference](https://img.shields.io/badge/go%20reference-pkg.go.dev-00ADD8?style=flat-square&logo=go&logoColor=white)](https://pkg.go.dev/github.com/spf13/cobra)
[![Go Report Card](https://img.shields.io/badge/go%20report%20card-checked-brightgreen?style=flat-square)](https://goreportcard.com/report/github.com/spf13/cobra)
[![License](https://img.shields.io/github/license/spf13/cobra?style=flat-square)](LICENSE.txt)

</div>

# Quickstart

```bash
go get -u github.com/spf13/cobra@latest
```

```go
package main

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

func main() {
	root := &cobra.Command{Use: "greet", Short: "Print a greeting",
		Run: func(*cobra.Command, []string) { fmt.Println("Hello, Cobra!") }}
	if err := root.Execute(); err != nil {
		os.Exit(1)
	}
}
```

```bash
go run . --help
```

# Why Cobra

| Metric | Value |
| --- | --- |
| GitHub stars | **45.0k** |
| Direct Go modules | **99k+** |
| GitHub repos using Cobra | **225k+** ([dependents](https://github.com/spf13/cobra/network/dependents)) |

Used by [Kubernetes](https://kubernetes.io/), [Hugo](https://gohugo.io), [GitHub CLI](https://github.com/cli/cli), [Helm](https://helm.sh), [Istio](https://istio.io), [Docker](https://github.com/moby/moby), [CockroachDB](https://www.cockroachlabs.com/), and [Pulumi](https://www.pulumi.com). [This list](site/content/projects_using_cobra.md) contains a more extensive list of projects using Cobra.

# Overview

Cobra is a library providing a simple interface to create powerful modern CLI
interfaces similar to git & go tools.

Cobra provides:
* Easy subcommand-based CLIs: `app server`, `app fetch`, etc.
* Fully POSIX-compliant flags (including short & long versions)
* Nested subcommands
* Global, local and cascading flags
* Intelligent suggestions (`app srver`... did you mean `app server`?)
* Automatic help generation for commands and flags
* Grouping help for subcommands
* Automatic help flag recognition of `-h`, `--help`, etc.
* Automatically generated shell autocomplete for your application (bash, zsh, fish, powershell)
* Automatically generated man pages for your application
* Command aliases so you can change things without breaking them
* The flexibility to define your own help, usage, etc.
* Optional seamless integration with [viper](https://github.com/spf13/viper) for 12-factor apps

# Concepts

Cobra is built on a structure of commands, arguments & flags.

**Commands** represent actions, **Args** are things and **Flags** are modifiers for those actions.

The best applications read like sentences when used, and as a result, users
intuitively know how to interact with them.

The pattern to follow is
`APPNAME VERB NOUN --ADJECTIVE`
    or
`APPNAME COMMAND ARG --FLAG`.

A few good real world examples may better illustrate this point.

In the following example, 'server' is a command, and 'port' is a flag:

    hugo server --port=1313

In this command we are telling Git to clone the url bare.

    git clone URL --bare

## Commands

Command is the central point of the application. Each interaction that
the application supports will be contained in a Command. A command can
have children commands and optionally run an action.

In the example above, 'server' is the command.

[More about cobra.Command](https://pkg.go.dev/github.com/spf13/cobra#Command)

## Flags

A flag is a way to modify the behavior of a command. Cobra supports
fully POSIX-compliant flags as well as the Go [flag package](https://golang.org/pkg/flag/).
A Cobra command can define flags that persist through to children commands
and flags that are only available to that command.

In the example above, 'port' is the flag.

Flag functionality is provided by the [pflag
library](https://github.com/spf13/pflag), a fork of the flag standard library
which maintains the same interface while adding POSIX compliance.

# Installing

Using Cobra is easy. First, use `go get` to install the latest version
of the library.

```
go get -u github.com/spf13/cobra@latest
```

Next, include Cobra in your application:

```go
import "github.com/spf13/cobra"
```

# Usage

`cobra-cli` is a command line program to generate cobra applications and command files.
It will bootstrap your application scaffolding to rapidly
develop a Cobra-based application. It is the easiest way to incorporate Cobra into your application.

It can be installed by running:

```
go install github.com/spf13/cobra-cli@latest
```

For complete details on using the Cobra-CLI generator, please read [The Cobra Generator README](https://github.com/spf13/cobra-cli/blob/main/README.md)

For complete details on using the Cobra library, please read [The Cobra User Guide](site/content/user_guide.md).

# Works together · spf13 Go ecosystem

| Project | Description | Link |
| --- | --- | --- |
| **Cobra** | A Commander for modern Go CLI interactions (this repo) | [cobra.dev](https://cobra.dev) |
| **Viper** | Go configuration with fangs | [viper.spf13.com](https://viper.spf13.com) |
| **pflag** | POSIX/GNU-style flags for Go, drop-in ready | [pflag.spf13.com](https://pflag.spf13.com) |
| **Afero** | Universal filesystem abstraction for Go | [afero.spf13.com](https://afero.spf13.com) |
| **FileFlow** | Safe, atomic file transfers across drives | [fileflow.spf13.com](https://fileflow.spf13.com) |
| **Pathologize** | Fix what ails your file paths | [pathologize.spf13.com](https://pathologize.spf13.com) |

# License

Cobra is released under the Apache 2.0 license. See [LICENSE.txt](LICENSE.txt).

<div align="center">
<sub>Maintained by <a href="https://github.com/spf13">@spf13</a> · <a href="https://github.com/sponsors/spf13">Sponsor Cobra</a></sub>
</div>
