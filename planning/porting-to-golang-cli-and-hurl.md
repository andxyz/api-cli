# Porting to a Go CLI and hurl templates

This is the design history of `aapi`, the Go rewrite of `linear_todos.sh`. Andrew and Claude Code planned and built it on 14 and 15 December 2026. This file records the request, what changed on the way, and why. The [README](../README.md) describes the result.

## The request

The old script joined `bash`, `fnox`, KeePassXC, `hurl` and `jq`. Andrew asked for one Go program instead:

- Subcommands, such as `aapi linear_todos`, from a modern Go CLI library with fish autocomplete
- `hurl` files inside the binary, with a template language
- Templates that get secrets from `age`, and a password prompt if `age` is locked
- An architecture plan and a simple diagram before any code

## What we tested first

| Finding | Effect on the design |
| --- | --- |
| We found no usable Go library for `hurl`. The real one is in Rust | `aapi` runs the `hurl` binary |
| `hurl` already uses `{{ }}` for its own variables | Go templates use `<% %>` |
| `hurl --verbose` prints a key in full if the key is part of the request text. It prints `***` if it gets the key as a secret | A template writes a placeholder, never the value |
| `hurl` can read secrets from a pipe | The key is no longer on the command line. The old script put it there, where `ps` can show it |
| `hurl` escapes quotes in a GraphQL `variables` block | Arguments are variables, not text that we paste into the query |

## Four questions

| Question | Options | Andrew's choice |
| --- | --- | --- |
| How does a template get a secret? | The `age` Go library, the library plus a function that runs other programs, or the `age` command | The Go library. The `age` command would ask for the password once per secret |
| How often does `aapi` ask for the password? | Every run, a cache in the macOS Keychain, or a background agent with a timeout | The Keychain cache. Claude had suggested every run |
| What defines a subcommand? | A small Go file plus a `hurl` file, or only a `hurl` file with a header block | A Go file plus a `hurl` file |
| What happens to the old scripts? | Replace them, or keep both for now | Replace them |

Claude then changed one detail. The cache holds the unlocked `age` key, not the password. So the password is never stored, and a cached run skips the password check, which takes about a second on purpose.

## Draft 1: too many dependencies

Draft 1 used `cobra`, `age`, `golang.org/x/term`, `go-keyring` and `gojq`. Andrew sent it back:

- `cobra`, `hurl`, `age` and the standard library are fine. `go-keyring` and `gojq` are not, because they are still below version 1.0.
- We do not need `jq` at all. The GraphQL query can ask for only the fields that we want.
- What we do need is readable JSON, and a way to turn color on and off in a terminal.

Both libraries turned out to be old projects, from 2016 and 2019. But the releases in the draft were only days old, and we needed neither library.

| Draft 1 | Draft 2 |
| --- | --- |
| `gojq` filters the response | The query asks only for `identifier` and `url`. `hurl` already formats and colors JSON |
| No color setting | `--color auto`, `always` or `never`. `NO_COLOR` also works |
| `go-keyring` | About 40 lines that call Apple's `security` command. On macOS, `go-keyring` only does the same |
| A flat list of identifiers and URLs | The GraphQL response, with the issues in `data.issues.nodes`. This is the cost of dropping the filter |

## Draft 2: only for macOS

Andrew sent draft 2 back with two changes:

- It must support macOS and Linux. Windows does not matter. Andrew suggested a fork in the code at build time for the Linux keychain.
- Stored files belong under `andxyz-com-api-cli`, which joins Andrew's domain and the name of the GitHub repo. `aapi` is only a short name for the command line. Many commands start with `a`, but few start with `aa`.

| Draft 2 | Draft 3 |
| --- | --- |
| One cache, for macOS | `cache_darwin.go` and `cache_linux.go`. Go picks one by its file name. A Windows build fails |
| No Linux support | The user keyring of the Linux kernel. It works over SSH and needs no package. GNOME Keyring and KWallet survive a reboot, but they need a desktop session and one more library or package |
| `~/.local/share/aapi` | `~/.local/share/andxyz-com-api-cli` |
| `AAPI_PASSWORD` | `ANDXYZ_COM_API_CLI_PASSWORD` |
| `AAPI_DIR` moves the store | Removed. `XDG_DATA_HOME` does the same |

We also learned that `aa` plus Tab is not unique. macOS has an `aa` command, and AppArmor on Ubuntu adds `aa-status` and others. `aap` plus Tab works.

## Draft 3: approved

These rules came out of the planning:

1. A template never contains the value of a secret.
2. Arguments always go to `hurl` as variables.
3. Autocomplete never asks for the password.
4. Everything that we store is named `andxyz-com-api-cli`. `aapi` is only the command.
5. A new dependency needs a good reason. The direct ones are `cobra`, `age`, and two packages from the Go team that `age` already uses.

## What changed during the work

| Problem | Solution |
| --- | --- |
| `hurl` reads the project name `007` as the number 7 | `aapi` puts quotes around every variable |
| After an API error, `hurl` printed `list <[Object()]>` and not the message | The template checks `$.errors[0].message`, so `hurl` prints the message |
| The source of `go-keyring` warns that `security -i` can hide a failure | `aapi` reads the key back after it stores it |
| Linux lets a process change the permissions of a key only if it possesses the key | `aapi` creates the key in its own keyring, then links it to the user keyring |
| Ctrl-C at the password prompt can leave the terminal with hidden input | `aapi` restores the terminal before it stops |

## The move

1. `aapi secrets init` created the store.
2. `fnox get LINEAR_API_KEY | aapi secrets set linear/api-key -` copied the key from KeePassXC.
3. The old script and `aapi linear_todos` returned the same issues.
4. Only then did we remove the old scripts.

We tested `aapi` on macOS with the real Keychain, and in Linux containers with and without access to the kernel keyring.

Last, Andrew asked for a README for end users, with a short technical section, and for this file.

## Known limits

- While `aapi` is unlocked, any program that runs under the same account can read the key.
- Nobody has tested a normal login on a real Linux machine yet.
- Autocomplete does not know the Linear project names, because that list needs the API key.
