Place TLS PEM files here **before** starting **`nginx-proxy`** (Compose mounts them read-only):

| Host file | Contents |
|-----------|-----------|
| **`fullchain.pem`** | Leaf + intermediates (e.g. Certbot `fullchain.pem`) |
| **`privkey.pem`** | Private key matching that certificate |

Same certificate must cover **`kanasensei.ru`**, **`www.kanasensei.ru`**, and **`api.kanasensei.ru`** (SAN or wildcard `*.kanasensei.ru`). Adjust nginx server blocks if you use separate certs per hostname.

Example Certbot names:

```bash
sudo certbot certonly --standalone \
  -d kanasensei.ru -d www.kanasensei.ru -d api.kanasensei.ru
sudo cp /etc/letsencrypt/live/kanasensei.ru/fullchain.pem deploy/nginx-certs/
sudo cp /etc/letsencrypt/live/kanasensei.ru/privkey.pem deploy/nginx-certs/
```

Fix ownership/modes so Docker can read them (often root-readable `:ro` bind mount is enough).

*.pem files are ignored by git — **never commit keys.**
