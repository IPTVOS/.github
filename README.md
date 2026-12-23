<picture>
  <source media="(prefers-color-scheme: dark)" srcset="https://raw.githubusercontent.com/IPTVOS/.github/main/assets/banners/profile-dark.svg">
  <img alt="IPTV OS 2.0 — Your panel, your server. Free to install on Ubuntu. Optional paid modules." src="https://raw.githubusercontent.com/IPTVOS/.github/main/assets/banners/profile-light.svg" width="100%">
</picture>

<p align="center"><b>The IPTVOS organization profile, the shared README style and the community files of every IPTVOS repository.</b></p>

<p align="center">
  <a href="https://github.com/IPTVOS">Organization page</a> ·
  <a href="STYLE.md">README style</a> ·
  <a href="https://iptv-os.com">Website</a>
</p>

## What is in here

| Path | What it is |
|---|---|
| [`profile/README.md`](profile/README.md) | the page shown on [github.com/IPTVOS](https://github.com/IPTVOS) |
| [`STYLE.md`](STYLE.md) | the README skeleton, banner, badges and tone every repository uses |
| [`assets/banners/`](assets/banners) | the README banners, light and dark, one pair per repository |
| [`assets/avatar-500.png`](assets/avatar-500.png) | the organization avatar (500×500), also as [`avatar.svg`](assets/avatar.svg) |
| [`tools/banner/`](tools/banner) | the generator of the banners and the avatar |
| [`CONTRIBUTING.md`](CONTRIBUTING.md), [`SECURITY.md`](SECURITY.md), [`CODE_OF_CONDUCT.md`](CODE_OF_CONDUCT.md), [`.github/ISSUE_TEMPLATE/`](.github/ISSUE_TEMPLATE), [`PULL_REQUEST_TEMPLATE.md`](PULL_REQUEST_TEMPLATE.md) | defaults for every repository that has no file of its own |

## A new banner

Add an entry to [`tools/banner/banners.json`](tools/banner/banners.json), then:

```sh
cd tools/banner && go run .
```

Commit the JSON and the generated SVGs together. Details: [STYLE.md](STYLE.md#the-banner).

## Licence

The text and the tools in this repository are MIT ([LICENSE](LICENSE)). The
Sora font in `tools/banner/fonts/` is under the SIL Open Font License
([OFL.txt](tools/banner/fonts/OFL.txt)). The IPTV OS name, logo and banners
belong to IPTV OS and are not covered by the MIT licence.

---

<p align="center">
  <sub>Made by <a href="https://iptv-os.com">IPTV OS</a> ·
  <a href="https://github.com/IPTVOS/.github/blob/main/guides/README.md">Docs</a> ·
  <a href="https://github.com/IPTVOS">GitHub</a> ·
  <a href="https://discord.gg/V3rVVaVP2H">Discord</a></sub>
</p>
