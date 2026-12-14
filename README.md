# linear-cli

`linear_todos.sh` lists the Todo issues of a Linear project. It prints the identifier and the URL of each issue.

The script needs a Linear API key. The key is in a local, offline KeePassXC database, not in this repo. `fnox` reads the key when the script runs and asks for the master password on the terminal.

## Requirements

- `fnox`, `hurl` and `jq` must be on the `PATH`.
- KeePassXC is optional. `fnox` reads the database without it. The KeePassXC app is useful only to browse or change the database by hand.

## Setup

1. Create a personal API key in Linear.
2. Go to the repo directory and run `fnox set LINEAR_API_KEY`.
3. Enter the key and the master password of the database when `fnox` asks. `fnox` hides both as you type.
4. Run `fnox get LINEAR_API_KEY` to make sure that the master password opens the database.
5. Optional: make a symlink to the script in a directory on the `PATH`, for example `ln -s "$PWD/linear_todos.sh" ~/.local/bin/ttodos`.

If the database does not exist, `fnox set` creates it with the master password that you enter. It asks for that password one time only, so step 4 is the check for a typing error.

## Use

- `linear_todos.sh [project_name]` prints the identifier and the URL of each Todo issue. The default project is `logbook`.
- `fnox get LINEAR_API_KEY` prints the key.
- `fnox exec -- <command>` runs a command with the key in its environment.
- `fnox set LINEAR_API_KEY` stores a new value in the database.

Run the `fnox` commands from the repo directory. Set `FNOX_KEEPASS_PASSWORD` to skip the password prompt.

## How it works

- `linear_todos.sh` gets `LINEAR_API_KEY` with `fnox get`. Then it runs `todos.hurl` with `hurl` and filters the response with `jq`.
- The script passes `--config` with the path of the `fnox.toml` next to it, so a symlink can start the script from any directory. By default, `fnox` looks for `fnox.toml` only in the current directory and its parents.
- `todos.hurl` holds the GraphQL query.
- `fnox.toml` names the database and the entry path. It holds no secret values.
- `default_provider = "keepass"` in `fnox.toml` protects against a mistake. Without it, `fnox set` with no `--provider` writes the value into `fnox.toml` in plain text.
- The database is `~/.local/share/keepassxc/secrets.kdbx`, outside the repo. Only the owner can read the directory and the file. The entry path is `linear/api-key`: group `linear`, entry `api-key`.
- `.gitignore` excludes `.env` files, because `fnox export --format env > .env` writes secrets to disk. It also excludes the local `fnox` override files and any `.kdbx` file.

## Known limits

- A database that `fnox` 1.52.0 creates has light key derivation settings: Argon2d, 50 rounds, 1024 KB of memory. With these settings, a short master password is easier to brute-force if someone copies the file. To raise the settings, open the database in KeePassXC and go to Database > Database Security > Encryption Settings. No test confirmed that `fnox` keeps the raised settings on a later write.
- `keepassxc-cli db-create` cannot create the database for `fnox`. It writes KDBX 3.1, and `fnox` cannot save that format.

## Development

`mise.toml` pins the lint tools: `hk`, `shellcheck`, `taplo` and `pkl`. Run `mise trust` one time, then `mise install`.

- `mise run lint` checks all files with `hk`. `hk.pkl` lists the steps: `shellcheck`, `taplo`, `taplo_format`, `pkl` and `pkl_format`.
- `mise run lint_fix` applies the fixes that `hk` has. These fixes format the TOML files and the Pkl files.
- `mise run test_secrets` runs two checks on the files that git does not ignore. `fnox scan` looks for lines that resemble secrets. It is a heuristic, so a clean scan is not proof that the repo has no secret. `fnox scan` has no rule for Linear keys, so `git grep` then fails if a file contains `lin_api_` and 20 or more letters or digits. It prints the name of each such file, not the key.
- `mise run test_everything` runs `lint`, then `test_secrets`. Run it before you commit.
