### Security

- Built with Go 1.27.5, which fixes GO-2026-7038 in `encoding/json` and GO-2026-7049, GO-2026-7051 and GO-2026-7052 in `net/http`. ship sends requests to GitHub and decodes its JSON answers, so the fixed standard library matters on its call paths.
