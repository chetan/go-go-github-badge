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
which profiles the service renders. Recent stars come from the public GitHub
API.

```html
<iframe src="https://badge.example.com/badge/USERNAME"
        title="GitHub profile and activity" width="200" height="410"
        style="border:0"></iframe>
```

## License

`*.go`: [MIT](./LICENSE), (c) 2021 Chetan Sarva

`*.html (including css, images)`: [MPL 2.0](http://mozilla.org/MPL/2.0/)
