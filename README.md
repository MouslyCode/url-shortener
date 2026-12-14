# URL Shortener

API pemendek URL sederhana dengan Go 1.24+ dan standard library saja. Data disimpan di memori, jadi akan hilang saat proses berhenti.

## Menjalankan

```sh
go run .
```

Server memakai port `8080` secara default. Atur port dengan environment variable `PORT`:

```sh
PORT=3000 go run .
```

## API

- `POST /shorten` — kirim URL `http://` atau `https://` sebagai teks biasa (`text/plain`). Balasan `201 Created` berisi kode pendek.
- `GET /{code}` — mengalihkan ke URL tujuan dengan status `302 Found`; kode yang tidak dikenal membalas `404 Not Found`.
- `GET /health` — membalas `200 OK` dengan teks `ok`.

Contoh:

```sh
curl -i -X POST http://localhost:8080/shorten \
  -H 'Content-Type: text/plain' \
  --data 'https://example.com'
```

Tes:

```sh
go test ./...
```
