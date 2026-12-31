# Contributing
All contributions are welcome. Commits and PR titles should follow standard [conventional commits](https://www.conventionalcommits.org/en/v1.0.0/) syntax.

## Commit Messages
Run `make install-hooks` to check commit messages locally. If you already have a
`commit-msg` hook, the installer leaves it in place. You can add
`bin/commitlint lint < "$1" || exit 1` to your existing shell hook.

To check a message without installing a hook, run `make commitlint` and then
`echo 'fix(controller): retry failed updates' | bin/commitlint lint`.
GitHub Actions checks each non-merge commit introduced by a pull request.
