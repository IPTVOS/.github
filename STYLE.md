# README style

Every repository of the [IPTVOS](https://github.com/IPTVOS) organization
uses the same README skeleton, banner, badges and tone. This file is the
reference. When you start a repository or touch the top of a README, follow
it.

## The skeleton

Sections in this order. Sections marked *optional* are left out when there
is nothing true to say in them; the others are always there.

| # | Part | What goes in it |
|---|---|---|
| 1 | **Header** | banner, badges, one-line pitch, link line (see below) |
| 2 | Screenshot *optional* | one real screenshot of the product, never a mockup |
| 3 | `## Features` | 4–8 bullets: what it does today. Each starts with a bold noun phrase |
| 4 | `## Install` (or `## Getting started`) | the shortest path from nothing to running |
| 5 | `## Usage` *optional* | the first things a user does, keys, commands |
| 6 | `## Documentation` | links to the 2.0 guide pages and to `docs/` in the repo |
| 7 | Repository sections *optional* | anything the project needs (building, release, privacy, code signing policy, uninstalling, repository layout) |
| 8 | `## Contributing` | one paragraph and a link to `CONTRIBUTING.md` |
| 9 | `## Licence` | the licence and what it does not cover (name, logo) |
| 10 | **Footer** | the shared footer (see below) |

Long technical READMEs (the panel, the app) keep their body as it is: the
header and the footer are the same everywhere, `## Licence` is the last
section, and sections 3–9 keep this order where they exist. Do not move
sections a policy depends on (the STB Emulator's *Code signing policy* and
*Uninstalling* are required by SignPath).

## The header

```html
<picture>
  <source media="(prefers-color-scheme: dark)" srcset="https://raw.githubusercontent.com/IPTVOS/.github/main/assets/banners/SLUG-dark.svg">
  <img alt="IPTVOS TITLE: TAGLINE" src="https://raw.githubusercontent.com/IPTVOS/.github/main/assets/banners/SLUG-light.svg" width="100%">
</picture>

<p align="center">
  BADGES
</p>

<p align="center"><b>One-line pitch: what it is and who it is for.</b></p>

<p align="center">
  <a href="https://iptv-os.com">Website</a> ·
  <a href="https://github.com/IPTVOS/.github/blob/main/guides/README.md">Docs</a> ·
  <a href="…/releases">Download</a> ·
  <a href="CHANGELOG.md">Changelog</a>
</p>
```

- The README has no `# H1`: the banner is the title, and its `alt` text
  carries the name and the tagline for screen readers and search.
- The banner is loaded from this repository (`raw.githubusercontent.com`),
  so one change here restyles every README, and private repositories show it
  too.
- The pitch is the repository's GitHub description, word for word.
- The link line has 2–4 links that exist for this repository. Leave out
  *Download* when there are no releases, and *Docs* when the 2.0 guide
  has no page for it (link the repository's own docs instead).

## The banner

`tools/banner` renders the banners from `tools/banner/banners.json`, one
light and one dark SVG per entry, 1280×320, every word as glyph outlines in
[Sora](https://fonts.google.com/specimen/Sora) (the brand font, SIL OFL), so
they look the same everywhere and load no font.

```json
{ "slug": "iptvos-stb-emulator", "eyebrow": "Open source · MIT · Windows",
  "title": "STB Emulator", "tagline": "A free, MAG-compatible set-top box emulator for Windows." }
```

- `slug`: the repository name (`profile` for the organization page).
- `eyebrow`: 1–3 short facts, separated by ` · `, shown in capitals
  (licence, platform, kind). Facts only: no "best", no numbers we cannot
  show.
- `title`: the product name without "IPTVOS" (the logo is on the banner).
- `tagline`: one sentence, at most ~70 characters. The tool stops with an
  error if a line does not fit.

```sh
cd tools/banner && go run .    # writes ../../assets/banners/*.svg and the avatar
```

Commit the JSON and the SVGs together. Do not edit the SVGs by hand.

Colours: navy `#0b1220`, white, mint `#34d399` (the eyebrow dot, the glow),
on light `#475569` for the tagline and `#047857` for the eyebrow (both pass
WCAG AA on the banner's background).

## Badges

Flat-square, navy label, mint value, one line, at most five, in this order:

| Badge | Public repositories | Private repositories |
|---|---|---|
| Latest release | `github/v/release` | – |
| CI | `github/actions/workflow/status` | – |
| Licence | `github/license` | – |
| Website | static | static |
| Docs | static, if the 2.0 guide has a page for it | static |

```md
[![Release](https://img.shields.io/github/v/release/IPTVOS/REPO?style=flat-square&labelColor=0b1220&color=34d399&label=release)](https://github.com/IPTVOS/REPO/releases)
[![CI](https://img.shields.io/github/actions/workflow/status/IPTVOS/REPO/ci.yml?branch=main&style=flat-square&labelColor=0b1220&label=CI)](https://github.com/IPTVOS/REPO/actions/workflows/ci.yml)
[![Licence](https://img.shields.io/github/license/IPTVOS/REPO?style=flat-square&labelColor=0b1220&color=34d399&label=licence)](LICENSE)
[![Website](https://img.shields.io/badge/website-iptv--os.com-34d399?style=flat-square&labelColor=0b1220)](https://iptv-os.com)
[![Docs](https://img.shields.io/badge/docs-IPTV_OS_2.0-34d399?style=flat-square&labelColor=0b1220)](https://github.com/IPTVOS/.github/blob/main/guides/README.md)
```

Add `&include_prereleases` to the release badge while a repository has only
pre-releases. If GitHub does not detect the licence (the repository page shows
no licence name), use a static badge instead:
`https://img.shields.io/badge/licence-MIT-34d399?style=flat-square&labelColor=0b1220`.
Shields.io cannot read private repositories, so they show only the static
badges. No download counters, star counters or "made with" badges.

## The footer

```html
---

<p align="center">
  <sub>Made by <a href="https://iptv-os.com">IPTV OS</a> ·
  <a href="https://github.com/IPTVOS/.github/blob/main/guides/README.md">Docs</a> ·
  <a href="https://github.com/IPTVOS">GitHub</a> ·
  <a href="https://discord.gg/V3rVVaVP2H">Discord</a></sub>
</p>
```

A trademark note goes directly under the header, as a quote, so nobody
misses it (the STB Emulator: "Not affiliated with Infomir").

## Tone

- **Plain English.** Short sentences, active voice, British spelling
  (*licence*, *behaviour*), as in the existing READMEs.
- **Say what it does, not how great it is.** No "blazing fast",
  "revolutionary", "best-in-class". No emoji in headings.
- **Every claim can be checked** in the code, `CHANGELOG.md` or the docs.
  No customer counts, no uptime figures, no comparisons we cannot back up.
  A feature that is planned is written as planned.
- **Address the reader as *you*.** Name buttons and menus exactly as the
  product shows them, in bold: **Settings → Updates**.
- **No real channel names, portal URLs, MAC addresses or keys** in text,
  screenshots or examples. Use `panel.example.com`, `00:1A:2B:3C:4D:5E`.

## Repository metadata

Set for every repository (Settings, or `gh api`):

- **Description**: the one-line pitch, under 120 characters, no emoji.
- **Website**: `https://iptv-os.com`, or the product's own site.
- **Topics**: `iptv` and `iptvos`, then 3–8 that say what it is
  (`stb-emulator`, `whmcs-module`, `android-tv`, …), lower case.

```sh
gh api -X PATCH repos/IPTVOS/REPO -f description='…' -f homepage='https://iptv-os.com'
gh api -X PUT repos/IPTVOS/REPO/topics -f 'names[]=iptv' -f 'names[]=iptvos' …
```

## Shared files

This repository holds the organization's defaults: [CONTRIBUTING.md](CONTRIBUTING.md),
[SECURITY.md](SECURITY.md), [CODE_OF_CONDUCT.md](CODE_OF_CONDUCT.md), the issue
forms and the pull request template. A repository that needs its own rules
(the STB Emulator's clean-room rule) keeps its own `CONTRIBUTING.md` and
links back here for the rest.
