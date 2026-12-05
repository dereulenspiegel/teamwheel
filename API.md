# Teamwheel — Server Specification v1

A Teamwheel server does two jobs:

1. **Serves the wheel page** (one HTML file plus a few static assets) at shareable URLs.
2. **Stores one small encrypted JSON blob per wheel**, using plain GET and PUT.

The browser encrypts everything. The server never sees participant names or keys.

---

## Wheel links

```
https://wheel.example.com/w/7kQ2mXbN4pRtV9cY3hJdEf/#jPcEDmKPKpYDt1RXteNxin
                          └─┘└───── wheel ID ────┘  └─────── key ────────┘
                                 (path, the            (fragment, never
                              server sees it)        sent to the server)
```

* **Wheel ID**: 22 random base58 characters. The server uses it as the storage key.
* **Key**: 22 random base58 characters. The browser decrypts the wheel with it.
  Browsers never send the `#fragment` to the server.
* **Base58** (`123456789ABCDEFGHJKLMNPQRSTUVWXYZabcdefghijkmnopqrstuvwxyz`) has no
  punctuation and no look-alike characters, so links survive chat apps, Markdown,
  e-mail line wrapping and reading aloud.
* Opening a link shows that wheel in its current state. The link is the only thing
  you share. Anyone who has it can view and edit the wheel.

---

## Routes

| Method & path                | Response                                                        |
|------------------------------|-----------------------------------------------------------------|
| `GET /`                      | redirect (`302`/`307`) to `/w/{new id}/` (starts a new wheel)   |
| `GET /w/{id}/`               | the wheel page (`index.html`). Note the trailing slash.         |
| `GET /w/{id}/{asset}`        | static assets next to the page: `theme.css`, `logo.svg`         |
| `GET /api/wheels/{id}`       | stored blob, or `404`                                           |
| `PUT /api/wheels/{id}`       | store blob                                                      |
| `OPTIONS /api/wheels/{id}`   | CORS preflight (only needed if the API is on another origin)    |

Everything may live under a path prefix, for example `https://example.com/teamwheel/...`.
The page uses only **relative** URLs:

* assets: `theme.css`, `logo.svg` (inside the wheel's "folder" `/w/{id}/`)
* API: `../../api/wheels/{id}`
* other wheels: `../{id}/`

So mounting the whole tree under any prefix works, as long as the `/` redirect points
into the same prefix.

### The page and assets

* Every `/w/{id}/` returns the same, unchanged `index.html`.
* **The server generates new IDs** in the `/` redirect: 22 base58 characters from a CSPRNG.
* **The browser generates the key.** When a page has no `#key` and the wheel doesn't exist
  yet, it creates one and rewrites the address bar to `/w/{id}/#{key}`.
* If `{id}` doesn't match the ID regex below, the page switches to a new random ID of its own.
* Serving `/w/{id}` (no slash) is optional. If you do, redirect it to `/w/{id}/`. Otherwise
  the relative URLs break.
* The server may embed the assets in its binary instead of reading files.
* Recommended headers for the page: `Content-Type: text/html; charset=utf-8`,
  `Cache-Control: no-cache`, `X-Robots-Tag: noindex`.
* Assets can be cached normally.

---

## Storage API

### Wheel ID

| Rule    | Value                       |
|---------|-----------------------------|
| Regex   | `^[A-Za-z0-9]{16,64}$`      |

The client always generates 22 base58 characters. Servers MUST reject IDs that
don't match the regex with `400`. A wheel exists once something has been PUT to it.
The server never issues IDs.

### `GET /api/wheels/{id}`

| Status | Meaning                          | Body                                   |
|--------|----------------------------------|----------------------------------------|
| `200`  | Wheel exists                     | the stored JSON, exactly as it was PUT |
| `404`  | Nothing stored under this ID yet | optional error object                  |
| `400`  | Malformed ID                     | optional error object                  |

Headers: `Content-Type: application/json`, `Cache-Control: no-store`.

### `PUT /api/wheels/{id}`

Replaces the stored blob with the request body (`Content-Type: application/json`).

| Status | Meaning                                                   |
|--------|-----------------------------------------------------------|
| `204`  | Stored (`200` is also accepted)                           |
| `400`  | Malformed ID, or the body is not a JSON object            |
| `413`  | Body too large                                            |

* MUST accept bodies of at least **128 KiB**.
* MUST treat the body as opaque. Only check that it parses as a JSON object.
* Last write wins. No locking or versioning is needed.

### Example

```http
PUT /api/wheels/7kQ2mXbN4pRtV9cY3hJdEf HTTP/1.1
Content-Type: application/json

{"v":1,"alg":"A256GCM","iv":"aVOSrj7UDdPPTmHt","ct":"M4xEQMgXoDQh3mar7gGd…"}

HTTP/1.1 204 No Content
```

```http
GET /api/wheels/7kQ2mXbN4pRtV9cY3hJdEf HTTP/1.1

HTTP/1.1 200 OK
Content-Type: application/json
Cache-Control: no-store

{"v":1,"alg":"A256GCM","iv":"aVOSrj7UDdPPTmHt","ct":"M4xEQMgXoDQh3mar7gGd…"}
```

### Errors and CORS

* Error bodies are optional, for example `{"error":"…"}`. Clients only look at the status.
* If the page and the API are on different origins (the page has a `?api=<url>`
  override), the API MUST send:
  `Access-Control-Allow-Origin: *`,
  `Access-Control-Allow-Methods: GET, PUT, OPTIONS`,
  `Access-Control-Allow-Headers: Content-Type`.
  It MUST also answer `OPTIONS` with `204`.

### Deployment notes

* Use HTTPS. Browsers only allow Web Crypto on `https://` or `http://localhost`.
* Never list wheels.
* Keep wheel IDs out of access logs if you can. They don't reveal any content, but
  they let someone overwrite a wheel.
* Chat apps fetch `/w/{id}/` (without the key) to build link previews. That is harmless:
  the preview shows only the generic Open Graph tags in `index.html`.

---

# Appendix — client encryption

Servers can ignore this section. It documents the format for anyone writing a different client.

**Key derivation:**
* Algorithm: HKDF-SHA-256 (RFC 5869).
* Input keying material: the UTF-8 bytes of the 22-character key from the fragment.
* Salt: empty.
* `info`: `teamwheel/v1/aes-256-gcm`.
* Output: 32 bytes, used as an AES-256-GCM key.

**Envelope** (what gets PUT):

```json
{ "v": 1, "alg": "A256GCM", "iv": "<base64url 12 bytes>", "ct": "<base64url ciphertext‖tag>" }
```

* `iv`: a new random 96-bit nonce for every save.
* `ct`: AES-256-GCM output with the 16-byte tag appended (Web Crypto format).
* base64url: RFC 4648 §5, with no padding.
* **AAD**: the UTF-8 bytes of the wheel ID. Ciphertext copied into a different wheel fails to decrypt.
* Clients MUST refuse to decrypt an envelope with an unknown `v` or `alg`, or a failed tag check.
  They MUST NOT then overwrite the wheel.

**Plaintext** (UTF-8 JSON):

```json
{ "version": 1, "participants": ["Alice", "Bob"], "selected": ["Carol"] }
```

| Field          | Meaning                                                   |
|----------------|-----------------------------------------------------------|
| `participants` | names still on the wheel, in display order                |
| `selected`     | names already drawn, oldest first (off the wheel)         |

* A new wheel is `{"version":1,"participants":[],"selected":[]}`.
* Names are trimmed and non-empty. Duplicates are allowed.
* Clients MUST ignore unknown fields.

**What each party can do:**

| Party                    | Read names | Overwrite / delete | Forge accepted data |
|--------------------------|:----------:|:------------------:|:-------------------:|
| Has the full link        | ✔          | ✔                  | ✔                   |
| Knows only the wheel ID  | ✘          | ✔                  | ✘                   |
| Storage / DB leak        | ✘          | –                  | ✘                   |

* A link without the `#key` part can't decrypt the wheel. The page says the link is
  incomplete and refuses to edit.
* A lost key cannot be recovered.
