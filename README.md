# go go github badge

A golang port of [github-badge](https://github.com/berkerpeksag/github-badge).
That version is written in python2 and targets Google App Engine.

In order to remove the dependency on GAE and run it in cleanly in a container,
I made this port. It's functionality is almost identical with a few operational
changes and the removal of the activity sparkline graph.

<img src="./docs/screenshot.png" alt="Screenshot" width="200" />

## Embedding

Run the badge service with `GITHUB_TOKEN` set to load profile stats and the
contribution calendar. Set `ALLOWED_USERS` to a comma-separated list to limit
which profiles the HTTP server renders; without an allowlist it denies all
badge requests. Recent stars come from the public GitHub API.

```html
<iframe src="https://badge.example.com/badge/USERNAME"
        title="GitHub profile and activity" width="200" height="410"
        style="border:0"></iframe>
```

## JSON API

`GET /badge/USERNAME/data.json` returns the same snapshot the widget renders,
with `username`, `profile_url`, `generated_at`, `profile`, and `activity`.
`activity.contribution_weeks` contains up to twelve weeks, oldest first, with
seven entries per week (Sunday through Saturday). Future days are `null`; available
days include the date, count, and level. `activity.recent_stars` includes the
three most recently starred public repositories, with full descriptions,
star counts, and the time each repository was starred.

The HTML and JSON endpoints share a per-user cache and the same allowlist.
Complete snapshots are cached for an hour; partial results retry after a minute.
Unavailable sections are `null`, distinct from available empty lists. The JSON
endpoint supports cross-origin browser requests.

For build jobs, `go-go-github-badge snapshot USERNAME` writes a JSON bundle
containing `html` and `data` from the same model without running an HTTP
server.

## License

`*.go`: [MIT](./LICENSE), (c) 2021 Chetan Sarva

`*.html (including css, images)`: [MPL 2.0](http://mozilla.org/MPL/2.0/)
