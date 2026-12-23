# Contributing

Thanks for helping. This file applies to every repository of the
[IPTVOS](https://github.com/IPTVOS) organization that has no
`CONTRIBUTING.md` of its own. A repository's own file comes first (the STB
Emulator, for example, has a clean-room rule).

## Issues

- **Search first.** If an issue already exists, add what you know to it.
- **One problem per issue.** Use the issue form: the product version, what
  you did, what you expected and what happened.
- **Security problems are not issues.** See [SECURITY.md](SECURITY.md).
- **Setup questions** go to the [Discord questions-and-bugs forum](https://iptv-os.com/discord).
- **Panel and installer** reports belong in [IPTV OS](https://github.com/IPTVOS/iptvos/issues/new/choose). Use the [community forms](https://github.com/IPTVOS/.github/issues/new/choose) for website reports.
  Keep personal account matters out of public channels.

## Privacy

Never put real customer data, real MAC addresses, portal URLs, account keys,
API keys or passwords in issues, logs, screenshots, tests or commits. Use
made-up values such as `panel.example.com` and `00:1A:2B:3C:4D:5E`, and cut
them out of logs before you attach them.

## Pull requests

- Open an issue first for anything larger than a small fix, so we can agree
  on the approach before you spend time on it.
- Branch from the default branch; one topic per pull request; small commits.
- Commit messages in English, imperative mood, first line under ~72
  characters.
- Add or update tests for what you change, and run the repository's tests
  before you push (the README says how). CI must pass.
- Say in the pull request what you tested and what you could not test.
- Text that users read follows [STYLE.md](STYLE.md): plain English, no claims
  we cannot back up.
- A maintainer reviews and merges. Releases are built only by CI.

## Secrets

Never commit keys, tokens, certificates or `.env` files. Signing and
publishing happen in CI with secrets that maintainers manage.

## Licence

By contributing you agree that your contribution is licensed under the
licence of the repository you contribute to (see its `LICENSE`).

## Code of conduct

Everyone taking part follows the [code of conduct](CODE_OF_CONDUCT.md).
