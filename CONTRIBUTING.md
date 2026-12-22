# Contributing to JobStride

Thanks for helping. For anything bigger than a small fix, please open an issue first so we can agree on the
approach before you spend time on it.

## Good places to start

- **Add a company.** Add a row to `backend/seed/companies.csv`. Check that its job board is one JobStride reads
  and that it lists jobs in India.
- **Report a form that isn't filled correctly.** Include the job board, the question and what happened. Remove all
  personal details from screenshots and HTML.
- **Support another job board.** Readers are in `backend/internal/infrastructure/source`, and form fillers are in
  `backend/internal/infrastructure/applier`.

## Rules that don't change

- Dry run stays the default. Tests must never submit an application to a real company.
- Follow robots.txt and don't fake a browser User-Agent.
- Don't bypass CAPTCHAs, logins or bot blocks.
- Don't guess an answer. If the user hasn't given it, ask them.
- Never commit secrets, resumes or real personal data.

## Before you open a pull request

Set the project up with the [README](README.md), then run the checks for the part you changed:

```sh
# backend
cd backend && make fmt && make lint && make test

# web
cd web && npm run typecheck && npm run lint && npm run format:check && npm test

# extension
cd extension && npm run typecheck && npm run format:check && npm test
```

- If you change an API, run `make swagger` in `backend`, then `npm run gen:api` in `web`.
- If you add a setting, add it to `backend/.env.example` too.
- Code conventions are in `backend/CLAUDE.md` and `web/CLAUDE.md`.
- Keep each pull request to one change, and say how you tested it.

## Security problems

Please don't post security problems in a public issue. Contact the maintainer privately through
[their GitHub profile](https://github.com/sudarshanshetty2393).

## License

By contributing, you agree that your contribution is licensed under the project's
[AGPL-3.0 license](LICENSE).
