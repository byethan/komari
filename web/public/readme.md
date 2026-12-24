# Default dashboard

Run `bash scripts/prepare-web.sh` from the repository root before building the server.
The script obtains the maintained dashboard at the commit in `frontend.lock` and creates
`defaultTheme/komari-theme.json`, `defaultTheme/LICENSE` and `defaultTheme/dist.tar.zst`.
Generated files stay outside version control.
