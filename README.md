# Teamwheel

A wheel of fortune for picking event participants fairly.

```
go build && ./teamwheel   # http://localhost:7079
```

The server is a single binary, and the web page in `public/` is embedded at build time
(so rebuild after changing it). Environment variables: `TEAMWHEEL_LISTENADDR` (default `:7079`),
`TEAMWHEEL_DATADIR` (default `./data`).

Or with Docker:

```
docker run -p 7079:7079 -v teamwheel-data:/app/data ghcr.io/dereulenspiegel/teamwheel:latest
```

## Releasing

Versions are CalVer: `vYEAR.MONTH.N`, where `N` starts at 0 each month. Example: `v2026.12.0`.
Tag a commit and push the tag:

```
git tag v2026.12.0
git push origin v2026.12.0
```

[`release.yml`](.github/workflows/release.yml) then:
1. checks the tag format
2. runs the tests
3. pushes the image `ghcr.io/dereulenspiegel/teamwheel` (tags `2026.12.0`, `2026.12`, `latest`)
4. creates a GitHub release with binaries for Linux, macOS and Windows

Every push and pull request runs [`ci.yml`](.github/workflows/ci.yml), which checks formatting,
vets, tests and builds the Docker image.

Open http://localhost:7079. It creates a new wheel and puts its link in the address bar:

```
http://localhost:7079/w/7kQ2mXbN4pRtV9cY3hJdEf/#jPcEDmKPKpYDt1RXteNxin
                        └──── wheel ID ──────┘  └──── secret key ────┘
```

Click **Share link** and paste the link into any chat. Opening it shows the wheel in its
current state. Everything after `#` stays in the browser. It is the key that encrypts the
wheel with AES-256-GCM, so the server only ever stores ciphertext. Anyone with the full link
can view and edit the wheel. If you lose the link, the wheel is gone. Encryption needs
HTTPS or `localhost`.

* **Participants:** one name per line in the text box. Changes save automatically.
* **Spin:** click the hub or press Space. The person drawn moves to *Selected*.
* **Put back:** use "Put back" in the result dialog (returns the name to its old spot),
  next to any selected name, or "Put all back".
* **Fairness:** the winner is chosen first with `crypto.getRandomValues` and rejection
  sampling, so every name has exactly a 1/n chance. The animation only plays out that result.
* **Other backend:** see [API.md](API.md). A server only serves the page and stores encrypted blobs. To use an API on another origin, add `?api=https://host/api/wheels`
  to a wheel link.

## Theming

All colours, fonts, the logo and the page background are CSS variables in
[`public/theme.css`](public/theme.css). The wheel canvas reads them too, so that one file
is the only place to edit. To change the slice colours, edit the `--seg-N` / `--seg-N-ink`
pairs. You can add as many pairs as you like. Replace `public/logo.svg`, or point `--logo`
at another image.
