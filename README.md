# linear-cli

`linear_todos.sh` lists the Todo issues of a Linear project. It prints the identifier and the URL of each issue.

The script needs a Linear API key. The key is in a local, offline KeePassXC database, not in this repo. `fnox` reads the key when the script runs and asks for the master password on the terminal.

## Requirements

- `fnox`, `hurl` and `jq` must be on the `PATH`.
- `cargo` must be on the `PATH`. `mise install` uses it to build `keepassxcr`, the tool that creates and changes the database.
- The KeePassXC macOSX App is optional. The KeePassXC app is useful only to browse or change the database by hand.
- `fnox` can read the keepass db file without it.

## Setup

1. Create a personal API key in Linear
2. Go to the repo directory and run `mise trust`, then `mise install`
3. Run `mise run db_create` and choose a master password. It asks for the password two times
4. Run `mise run db_set linear/api-key`. Enter the master password, then the key. It hides both as you type
5. Run `fnox get LINEAR_API_KEY` to make sure that `fnox` reads the key
6. Optional: make a symlink to the script in a directory on the `PATH`, for example `ln -s "$PWD/linear_todos.sh" ~/.local/bin/ttodos`

Do not let `fnox set` create the database. A database that `fnox` creates has light key derivation settings.

## Use

- `linear_todos.sh [project_name]` prints the identifier and the URL of each Todo issue. The default project is `logbook`.
- `fnox get LINEAR_API_KEY` prints the key.
- `fnox exec -- <command>` runs a command with the key in its environment.
- `mise run db_set linear/api-key` stores a new value in the database, for example after you rotate the key.

Run the `fnox` and `mise` commands from the repo directory. Set `FNOX_KEEPASS_PASSWORD` to skip the prompt for the master password.

## How it works

- `linear_todos.sh` gets `LINEAR_API_KEY` with `fnox get`. Then it runs `todos.hurl` with `hurl` and filters the response with `jq`.
- The script passes `--config` with the path of the `fnox.toml` next to it, so a symlink can start the script from any directory. By default, `fnox` looks for `fnox.toml` only in the current directory and its parents.
- `todos.hurl` holds the GraphQL query.
- `fnox.toml` names the database and the entry path. It holds no secret values.
- The database is `~/.local/share/keepassxc/secrets.kdbx`, outside the repo. Only the owner can read the directory and the file. The entry path is `linear/api-key`: group `linear`, entry `api-key`.
- `keepass_db.sh` reads the database path from `fnox.toml` and calls `keepassxcr`. `create` makes a KDBX 4 database with Argon2id, 64 MiB of memory and 3 iterations. `set` adds an entry or replaces its value.
- `fnox` only reads this database. It can save only KDBX 4.1 files, and `keepassxcr` and KeePassXC write KDBX 4.0, so `fnox set` fails with "Unsupported database version".
- `default_provider = "keepass"` in `fnox.toml` protects against a mistake. Without it, `fnox set` with no `--provider` writes the value into `fnox.toml` in plain text. With it, `fnox set` fails and writes nothing.
- `.gitignore` excludes `.env` files, because `fnox export --format env > .env` writes secrets to disk. It also excludes the local `fnox` override files and any `.kdbx` file.

## Known limits

- A database that `fnox` 1.52.0 creates has light key derivation settings: Argon2d, 50 iterations and 1 MiB of memory. With these settings, a short master password is easier to brute-force if someone copies the file. `fnox` has no option to change them. `mise run test_kdf` fails for such a database.
- `keepassxc-cli db-create` has no option for Argon2. It writes KDBX 3.1 with AES-KDF, which is not memory-hard.
- `keepassxcr` 0.3.1 is a new project. It always uses the same Argon2 values and has no option for memory or iterations.
- `keepassxcr db-create` replaces an existing file without a warning. Use `mise run db_create`, which stops if the file exists.

## Development

`mise.toml` pins the tools: `hk`, `shellcheck`, `taplo`, `pkl` and `keepassxcr`. Run `mise trust` one time, then `mise install`.

- `mise run lint` checks all files with `hk`. `hk.pkl` lists the steps: `shellcheck`, `taplo`, `taplo_format`, `pkl` and `pkl_format`.
- `mise run lint_fix` applies the fixes that `hk` has. These fixes format the TOML files and the Pkl files.
- `mise run test_secrets` runs two checks on the files that git does not ignore. `fnox scan` looks for lines that resemble secrets. It is a heuristic, so a clean scan is not proof that the repo has no secret. `fnox scan` has no rule for Linear keys, so `git grep` then fails if a file contains `lin_api_` and 20 or more letters or digits. It prints the name of each such file, not the key.
- `mise run test_kdf` reads the header of the database. The header is not encrypted, so the check needs no password. It passes if the key derivation is Argon2d or Argon2id with 64 MiB or more of memory and 3 or more iterations. These are the memory and the iterations of the second recommended option of RFC 9106. It skips the check if the database does not exist.
- `mise run test_everything` runs `lint`, then `test_secrets`, then `test_kdf`. Run it before you commit.
