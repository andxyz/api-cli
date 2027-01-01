# api-cli

`aapi` turns API calls into short terminal commands, such as `aapi lineartodos` to list your Linear todos. It keeps your API keys in encrypted files on your computer, and one password unlocks them all.

![Typing aapi and pressing Tab lists the commands. Running aapi linear_todos prints two Linear issues as colored JSON.](docs/linear_todos.gif)

## Install

You need macOS or Linux, [mise](https://mise.jdx.dev), and [hurl](https://hurl.dev/docs/installation.html) 8 on your `PATH`.

1. Clone this repo and go to its directory
2. Run `mise trust`, then `mise install`, then `mise run install`. This puts `aapi` in `~/.local/bin` and adds its fish completions
3. Run `aapi secrets init` and choose a password
4. Create a personal API key in your Linear settings. Then run `aapi secrets set linear/api-key` and paste the key
5. In each repo that has a Linear project, run `mise set LINEAR_PROJECT="name of the project"` and commit `mise.toml`
6. For `ghrecent`, install [gh](https://cli.github.com) and run `gh auth login`

## Use

| Command | What it does |
| --- | --- |
| `aapi lineartodos [project]` | Lists the Todo issues of a project |
| `aapi linearcurrent [project]` | Lists the 5 issues in progress with the latest status change |
| `aapi linearnext [project]` | Lists the 5 Todo issues with the highest priority |
| `aapi linearactive [project]` | Lists the top 3 issues in progress, for each project |
| `aapi lineardone [project]` | Lists the last 10 completed issues, for each project |
| `aapi linearstart ISSUE` | Shows an issue, such as `LB-25`, and the command that starts Claude on it in a worktree |
| `aapi linearfollowup [ISSUE]` | Suggests the next branch for an issue that already has one. The default is the issue of the current branch |
| `aapi ghrecent` | Lists the 10 GitHub repos that you own with the latest push. Each one has its URL and its pull requests URL |
| `aapi secrets set NAME` | Stores or replaces a secret. Add `-` to read it from stdin |
| `aapi secrets get NAME` | Prints a secret |
| `aapi secrets list` | Prints the names of your secrets |
| `aapi secrets lock` | Makes the next command ask for the password again |

- Press Tab to complete commands, options and secret names. Type `aap` first, because other commands also start with `aa`. For shells other than fish, see `aapi completion --help`.
- The output has color in a terminal and no color in a pipe. Change this with `--color always` or `--color never`.

### The project of a repo

`lineartodos`, `linearcurrent` and `linearnext` use the project in `LINEAR_PROJECT`. `aapi` reads it from the environment, or else from `[env]` in the nearest `mise.toml`. If no project is set, `lineartodos` uses `logbook`. The other two print a `mise set` command with a suggested name.

### Suggested wt commands

Most Linear commands end with [`wt`](https://worktrunk.dev) commands that you can copy and run. `aapi` never runs them.

```text
$ aapi linearcurrent > /dev/null
project: api-cli (from mise.toml)
wt switch andxyz/lb-23-template-ideas
```

- An issue without a branch gets `wt switch -c` and the branch name from Linear.
- An issue with a branch gets `wt switch` and that branch.
- If its branches are merged and deleted, the issue gets the next name: after `impl-1` comes `impl-2`.
- These lines go to stderr. So you can pipe the JSON to another program.

## Your password

- `aapi` asks for your password once. It then stays unlocked until you run `aapi secrets lock`. On Linux, a reboot or a full logout also locks it.
- While it is unlocked, any program that runs under your account can read your keys.
- Nobody can recover a forgotten password. Delete `~/.local/share/andxyz-com-api-cli`, then start again from step 3 with new API keys.
- In a script or a container, set `ANDXYZ_COM_API_CLI_PASSWORD` to skip the question.

## How it works

Each Linear command has a small request template. `aapi` fills in the template and adds the key that it needs. Then `hurl` sends the request. `hurl` or `aapi` prints the answer as JSON.

`ghrecent` runs `gh` instead. `gh` has its own login, so this command needs no API key and no password.

### Tech details

- **Commands:** Go with [cobra](https://github.com/spf13/cobra), which also generates the shell completions.
- **Requests:** [hurl](https://hurl.dev) files, built into the binary. Go templates use `<% %>`, because hurl already uses `{{ }}`.
- **Secrets:** [age](https://github.com/FiloSottile/age) files in `~/.local/share/andxyz-com-api-cli`. The password unlocks one private key, and that key decrypts every secret. Secrets go to hurl through a pipe, never on the command line.
- **Staying unlocked:** the unlocked key is in the Keychain on macOS and in the kernel keyring on Linux. Go picks the right code at build time.
- **New commands:** for an API that needs a stored key, add a template in `internal/request/templates` and a Go file in `internal/cli`. Run `mise run test_everything` before you commit.
- **Design history:** [planning/porting-to-golang-cli-and-hurl.md](planning/porting-to-golang-cli-and-hurl.md) and [planning/linear-templates.md](planning/linear-templates.md)

```mermaid
flowchart TD
    fish["fish shell with Tab completion"] --> cobra["cobra<br/>finds the command"]
    cobra --> template["Go template<br/>linear_todos.hurl"]
    template -->|needs a secret| cache["Keychain or kernel keyring<br/>is the key unlocked?"]
    cache -->|no| prompt["password prompt"]
    prompt --> age["age<br/>decrypts the secret"]
    cache -->|yes| age
    template -->|request| hurl["hurl"]
    age -->|secret through a pipe| hurl
    hurl -->|sends| api["Linear API"]
    hurl -->|prints| json["readable JSON"]
```
