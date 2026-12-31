# TODO

Things to do that are not done yet.

## Stretch goals

- [ ] **Consider importing existing rules.** Nothing recreates aliases from
  Purelymail's rule list. Rules created by hand or by an earlier database are
  not tracked, and the server leaves them alone on purpose.
- [ ] **Cache `GET /v1/admin/domains` on the server.** Shell completion calls it
  on every Tab press, and it calls Purelymail each time. A timed cache in
  `Service.ListAllDomains` (a few minutes, failures not stored) would stop that.
  `ApproveDomain` checks Purelymail by itself, so a stale list cannot approve a
  domain that is gone. Do it if the delay is annoying or Purelymail ever refuses
  requests (`RESEARCH.md` found no rate limit documented).
- [ ] **Package the CLI for nixpkgs.** `PLAN.md` planned it from the start ("the
  CLI into nixpkgs and elsewhere"). Release builds exist (GoReleaser archives,
  one per OS and architecture), so the CLI is the easy part: a `buildGoModule`
  derivation for `./cmd/purelymask`. Decide first whether the server goes in
  too: it needs the dashboard built with pnpm and Node, which is harder to
  package.
- [ ] **Buy domains on Porkbun.** Buy domains on sale for the first year, with
  auto-expiry and no renewal, and add them to Purelymail. Not designed. Start
  with research in `RESEARCH.md`.
