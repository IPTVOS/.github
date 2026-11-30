# Security policy

## Reporting a vulnerability

**Do not open a public issue, discussion or pull request for a security
problem.** Report it privately through GitHub instead:

| The problem is in | Report it at |
|---|---|
| the STB Emulator | <https://github.com/IPTVOS/iptvos-stb-emulator/security/advisories/new> |
| the WHMCS module | <https://github.com/IPTVOS/whmcs-module/security/advisories/new> |
| the IPTV OS panel, iptv-os.com, the docs or anything else | <https://github.com/IPTVOS/.github/security/advisories/new> |

Only the maintainers see a private report. Please include:

- what is affected (product, version, page or endpoint),
- the steps to reproduce it, or a proof of concept,
- what an attacker could do with it,
- whether you want to be credited, and under which name.

Use made-up data. Do not include real customer data, portal URLs, MAC
addresses, keys or tokens; if you came across any, tell us what kind of data
it was and delete your copy.

## What happens next

- We confirm that we received the report.
- We look into it, keep you informed in the report and tell you when a fix
  is released.
- Fixes for the hosted panel are applied to every panel when they are
  released; fixes for the STB Emulator and the WHMCS module come as a new
  release.
- We publish an advisory once a fix is available, and credit you if you wish.

## Testing

Test only against your own installation, your own account or a panel you are
allowed to test. Do not access or change other people's data, do not degrade
the service for others (no denial-of-service, no mass scanning), and stop
and report as soon as you have shown the problem.

## Supported versions

| Product | Supported |
|---|---|
| IPTV OS panel (hosted) | the current release; panels are updated by IPTV OS |
| STB Emulator | the latest release |
| WHMCS module | the latest release |
