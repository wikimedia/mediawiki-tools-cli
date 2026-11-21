# a Wikimedia CLI

Explore Wikimedia data, work with services, and develop MediaWiki from your terminal. The default command is `wm`.

## Key Features

- **Wikimedia data:** Query analytics APIs, graph results, and follow event streams.
- **Wikis:** Read and edit pages on MediaWiki wikis.
- **Cloud VPS:** Find instances, connect over SSH, and manage compute and storage.
- **Code and collaboration:** Work with GitLab and Gerrit, and search Wikimedia code.
- **Development environments:** Run MediaWiki and supporting services with `wm dev` and Docker Compose, on your machine or a remote host.
- **Updates:** Update the CLI from releases or CI builds.

## Getting Started

### Usage

Read the [guides in this repository](docs/index.md), or visit the [published documentation](https://a-wikimedia-cli.toolforge.org/).

### Analytics and REST APIs

`wm analytics` queries the [Wikimedia Analytics API](https://doc.wikimedia.org/generated-data-platform/aqs/analytics-api/) for pageviews, edits, editors, new pages, unique devices, and media requests. Omit the article from `pageviews` or `edits` for project totals. Rankings support `--date YYYYMMDD`, `--month YYYYMM`, and `--limit`; `--offset` skips leading results before applying the limit. Without a date, they find the latest available day within the past week. Tables are the default in a terminal; pipes receive JSON. Use `--output json|table|jq|csv|graph` to choose explicitly. Graphs show time series as lines and rankings as horizontal bars; `--graph-width` overrides the detected terminal width. Page names in ranking tables and graphs are clickable in terminals that support hyperlinks.

```sh
wm analytics pageviews 'Albert Einstein' --agent user --output graph
wm analytics top-pages --project en.wikipedia.org --date 20250101 --offset 1 --limit 10 --output graph
wm analytics mediarequests top --month 202501
wm api 'metrics/pageviews/top/en.wikipedia.org/all-access/2025/01/01' --output jq --format '.items[0].articles[:5]'
```

`wm api` accepts REST endpoints relative to `https://wikimedia.org/api/rest_v1/`, an alternative `--base-url`, or an absolute URL. Use `--method` (`-X`), repeatable `--header` (`-H`) and `--field` (`-f`) flags, or `--input FILE` (`-` for stdin). Fields become a JSON POST body by default, or query parameters with `--method GET`. `--include` prints response headers; `--raw` preserves the response body.

`wm grafana` reads public Wikimedia Grafana dashboards, runs PromQL queries, and sends read requests to the Grafana API. See the [Grafana guide](docs/guides/grafana.md).

### Toolforge tools: Server Admin Log

`wm tools sal` reads public entries from [sal.toolforge.org](https://sal.toolforge.org/) without credentials. Recent entries use its Atom feed; search reads the public HTML archive. Search supports `--project`, `--all`, `--before YYYY-MM-DD` and `--page`.

```sh
wm tools sal recent --project production --limit 10
wm tools sal search CentralAuth --all
```

### Lift Wing machine learning

`wm liftwing` discovers prediction models and their request schemas from the public API specification, without credentials. Models have different inputs, availability and stability; anonymous API rate limits apply.

```sh
wm liftwing models list
wm liftwing models info article-country
echo '{"lang":"en","title":"Eiffel Tower"}' | wm liftwing predict article-country
wm liftwing predict outlink-topic-model --file request.json
```

For the topic model example, `request.json` can contain `{"page_title":"Douglas Adams","wiki_id":"enwiki"}`. Use `--file -` to read JSON from stdin. Inspect `models info MODEL` for request examples and model cards.

### Installation

Follow the [installation guide](https://a-wikimedia-cli.toolforge.org/guides/installation/).

## Contributing & Development

To contribute, see:

- **[CONTRIBUTING.md](CONTRIBUTING.md)**: Contribution workflow and review.
- **[DEVELOPMENT.md](DEVELOPMENT.md)**: Setup, builds, tests, and releases.

### Executable names

`make build` produces `bin/wm`. Existing `wm` installations can update in place and keep using `wm`. Both names use the same configuration and credentials. Help and shell completion follow the invoked name. See the [installation guide](docs/guides/installation.md#command-names-and-configuration) for using both names.

### Using a development build

The checkout can live anywhere. In Bash, build the CLI and select it for the current shell:

```sh
eval "$(make -s dev)"
command -v wm
```

From another directory, replace `/path/to/cli` with your checkout location:

```sh
eval "$(make -s -C "/path/to/cli" dev)"
```

For convenience, add an alias to your Bash configuration, using your checkout's absolute path:

```sh
alias wm-dev='eval "$(make -s -C "/path/to/cli" dev)"'
```

Run `wm-dev` to build and activate it. Repeating activation avoids duplicate PATH entries. This affects only the current shell; rerun after changing code or branches. You can also use `make build` and run `./bin/wm` directly.

Existing Bash completion follows the selected binary. To load it explicitly, run `source <(wm completion bash)`.

## Support

- **Phabricator**: [#mwcli](https://phabricator.wikimedia.org/project/view/5331/)
- **IRC**: `#mediawiki` on [Libera.Chat](https://libera.chat/)
- **Mailing List**: [wikitech-l](https://lists.wikimedia.org/postorius/lists/wikitech-l.lists.wikimedia.org/)

## CI & Integration tests

See [CI.md](CI.md) for GitLab checks, GitHub integration tests, and runner setup.

## License

This project is licensed under the Apache License 2.0. See the [LICENSE](LICENSE) file for details.
