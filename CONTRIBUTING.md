# Contributing

Use Go 1.27.3+ on Windows 10 / 11. Keep UI code native and follow the pinned MyGo / Lobe MyGo APIs. Do not add a web frontend, bundled browser, telemetry or upload of book content.

Run `go fmt ./...`, `go test ./...` and `go vet ./...` before submitting a pull request. For changes to reading or windows, also run `go run ./cmd/smoke`; it uses temporary data. Use `--data-dir` when manually testing the app.

Translation catalogs use the Simplified Chinese source message as the key. Add a message to every catalog under `internal/i18n/locales/`. Keep titles, authors and book text in their original language.

Preserve character positions when changing layout. Keep file import bounded, never follow external EPUB resources, and do not modify or delete original books. Avoid tests that depend on the public Internet; use `httptest` for update checks.

Explain the user-visible change and relevant validation in pull requests. Do not commit executables, test output, personal books, local state, or secrets.
