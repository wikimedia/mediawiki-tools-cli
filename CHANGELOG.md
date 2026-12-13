# Changelog

All notable changes to this project will be documented in this file.

Each tagged release MUST have a section 2 heading starting at the time of release `## TAG-NAME...` or Gitlab release
notes will be missed.

## v0.38.1

- Development environment (`mw dev`):
    - `bookworm-php83-fpm`: `1.0.0-s13` → `1.0.0-s14`
    - `quibble-bookworm-php83`: `1.22.0-s15` → `1.22.0-s16`
    - Redis: `8.6.8` → `8.6.10`
    - Traefik: `v3.8.0` → `v3.8.1`
    - Cloudflared: `2026.11.2` → `2026.12.0`
    - Wikimedia Thumbor image: `2026-12-01-100305-production` → `2026-12-07-074457-production`

## v0.38.0

- New services:
    - Added `mw liftwing models list`, `models info` and `predict` to discover public Wikimedia machine learning models, inspect their request schemas and submit predictions without credentials.
    - Added `mw tools sal recent` and `search` to read public Server Admin Log entries, with project, date and pagination filters.

- Gerrit:
    - Added `mw gerrit list`, `view` and `diff` to search and inspect reviews, votes, submit requirements and patchset differences.
    - Added `mw gerrit checkout` and `fetch` to download specific patchsets into an existing checkout.
    - Added `mw gerrit push` for review uploads over SSH or HTTPS, including dry runs and work-in-progress uploads using `--wip`.
    - Added `mw gerrit setup --check`, hook installation, push-protocol configuration and `ssh-key add`.
    - Added `mw gerrit ci status`, including `--watch`, and `ci logs` for public Jenkins and Zuul results.
    - Added `mw gerrit demo` to find Patch Demo wikis for a change or open the form for creating one.

- Service setup:
    - Added `mw gitlab setup --check` to diagnose saved profiles and repository access.
    - Added `mw toolforge setup --check` to check SSH access and access to a selected tool account.

- Development environment (`mw dev`):
    - Added support for rootless Docker and Podman, including local socket selection and container-user handling for bind-mounted source files.
    - Added the `wmf-wikifarm` recipe with multiple local Wikimedia-style wikis, shared login, a private wiki and supporting services.
    - Added optional Swift upload storage and Thumbor thumbnail rendering, including private-file access through MediaWiki.
    - Fixed Shellbox service configuration and remote execution.
    - Allowed recipes to initialize a fresh MediaWiki checkout.
    - Fixed SELinux compatibility for Traefik’s Docker socket proxy.
    - Validated gateway origins before sending authentication credentials.
    - Restricted remote recipe downloads to HTTPS, with loopback HTTP support, download-size limits and redirect validation.
    - Updated Traefik from v3.7.19 to v3.8.0, Cloudflared from 2026.11.1 to 2026.11.2, and OpenSearch from 2.19.7 to 2.19.8.
    - Updated the Wikimedia Thumbor image to `2026-12-01-100305-production`.

- Output and configuration:
    - Standardized logging and error handling, keeping diagnostics on stderr and command data on stdout.
    - Improved handling of failed output writes and reporting when wiki changes have already completed.
    - Allowed startup with an existing read-only configuration and improved configuration error recovery.

- Other improvements:
    - Expanded integration coverage for rootless engines, SELinux, Shellbox, recipes, storage and self-updates.
    - Updated the MCP SDK to 1.9.0, Docker CLI, MySQL libraries, terminal UI dependencies and other Go dependencies.

## v0.37.0

- MCP:
    - Added `mw mcp`, a local read-only MCP server for Phabricator tasks, Gerrit changes, GitLab merge requests and wiki pages. It uses public access by default and supports enabling selected services on demand.
    - Added a searchable command catalog to the manual with MCP availability and information about what each command reads or changes.
    - MCP index also appears on the docs site, along with tool attributes and hints.

- New services:
    - Added `mw dumps` to browse and download Wikimedia datasets, including MediaWiki Content File Exports, SQL dumps and Wikidata JSON and RDF.
    - Added `mw toolforge replicas sql` and `mw toolforge toolsdb sql` to run the MariaDB client over SSH using credentials on Toolforge, with support for interactive sessions and piped SQL.
    - Added `mw grafana` to search public Wikimedia dashboards, export dashboard JSON, list data sources, run PromQL and call the Grafana API. Also added panel inspection and queries by dashboard and panel title.

- Service changes:
    - Added `mw phab api` for authenticated Conduit calls with JSON or jq output.
    - Improved phab previews for task and paste changes, added dry runs for task moves, and made profile removal require confirmation.
    - Added anonymous reads for public Phabricator tasks, comments and projects. Use `--public-only` to force public access for supported Phabricator and wiki commands even when credentials are configured.

- Development environment (`mw dev`):
    - Added `mw dev dashboard --open` and `mw dev status`. MediaWiki creation and installation, recipe runs and environment startup now print the dashboard URL when it’s available.
    - Made `mw dev mediawiki get-code` the explicit step for fetching MediaWiki and Vector, and improved guidance when either is missing.
    - Fixed recipe dry runs so they leave the development environment untouched.
    - Updated MediaWiki and the job runner to `1.0.0-s13`, Quibble to `1.22.0-s15`, and all five Shellbox images to `2026-11-19-141815` for the PHP 8.3.37 security release.
    - Updated Adminer from 6.1.2 to 6.3.0, with PHP 8.4.28.
    - Updated MariaDB from 11.4 to 11.8 for the primary and replica.
    - Updated Cloudflared from 2026.11.0 to 2026.11.1.

## v0.36.0

- Toolforge database access:
    - Added `mw toolforge replicas tunnel` to forward local ports to Wiki Replicas over SSH, with analytics and web endpoints and a dry run.
    - Added `mw toolforge replicas username` and an experimental local authentication proxy for Wiki Replicas, including support for tool-account credentials.
    - Added `mw toolforge toolsdb list`, `tunnel` and `proxy` for tool databases, with an optional read-only endpoint.
    - The experimental proxies bind to loopback, use temporary local credentials by default and close idle sessions. They have protocol and response-size limitations; use a tunnel for unsupported operations or large exports.

- Wikimedia Enterprise:
    - Added `mw enterprise` account profiles and authentication, with automatic token refresh and optional access checks, and initial round of commands, only partially tested due to lack of access to some of the APIs.

- Development environment (`mw dev`):
    - EventGate from v1.36.0 to v1.39.0
    - Cloudflared from 2026.10.7 to 2026.11.0
    - Traefik from v3.7.17 to v3.7.19
    - Prometheus from v3.15.1 to v3.16.0
    - Shellbox images from 2026-10-22-141212 to 2026-11-10-141215
    - Quibble (Bookworm, PHP 8.3) from 1.22.0-s8 to 1.22.0-s9
    - CirrusSearch OpenSearch image from v2.19.5-3 to v2.19.5-4

- Documentation:
    - Added Markdown versions of documentation pages and `llms.txt` indexes for discovering them.
    - Changed documentation page URLs to omit trailing slashes.
    - Added a preview-first workflow for retiring generated MediaWiki.org reference pages once their replacements are published.

- Other improvements:
    - Fixed `wiki page delete` to return API errors and stop on the first failed deletion.
    - Added release or build versions to the CLI's HTTP and Git User-Agent identities.

## v0.35.0

- Authentication and credentials:
    - Added account profiles for Gerrit, Phabricator, GitLab, Cloud VPS and wikis, plus `mw config profiles` to list them.
    - Added KeePassXC, Linux keyring, macOS Keychain and Windows Credential Manager storage, including Windows access from WSL.
    - Added secret migration, verification, transfer and cleanup under `mw config secrets`. Existing plaintext credentials remain usable until explicitly migrated. (or should ;))
    - Redacted secrets from configuration output and command logs.
    - Existing service settings migrate into profiles automatically. Gerrit and Phabricator's `auth logout` is replaced by `auth remove`.
    - Added Cloud VPS credential project checks and rotation, and profile-backed GitLab HTTPS pushes.

- Wiki commands:
    - Added saved OAuth login for Wikimedia and wikibase.world, selectable permissions and token refresh, alongside password and bot-password profiles (the consumer is pending approval at this time).
    - Added page source, metadata, history and diffs; file metadata and usage; and richer page selection with recursive categories and combined filters.
    - Expanded Wikibase commands for items, properties, terms, statements, qualifiers, references, ranks and sitelinks.
    - Added authenticated Action/REST API requests and `wiki bulk apply` for JSONL edits with previews and per-record results.

- Phabricator commands:
    - Added task creation/editing, project search, column filters, pagination and JSON output. Task lists default to open tasks.
    - Added `phab browse` with coloured workboards and task details, plus grouped operations under `phab task`.
    - Added paste creation/editing and task/paste dispatch through `phab view`; fixed truncated comment histories.

- Toolforge and GitLab:
    - Moved Toolforge management from `mw tools` to `mw toolforge`.
    - Added Toolviews statistics, Toolcounter counts and Quip search under `mw tools`, and `mw toolforge create` for tool-account registration.
    - Added GitLab artifact storage summaries and size reporting after pruning.

- Development environment (`mw dev`):
    - Added Compose-style start progress with container names, colours and timings, preserving exact container selection.
    - Added Quibble Selenium recording shortcut and fixed environment overrides for browser tests and custom commands.
    - Updated OpenSearch from 1.3.20 to 2.19.5.
    - Refreshed MediaWiki/jobrunner, Quibble, OpenSearch Dashboards/log storage, EventGate, Grafana, Jaeger, Prometheus/StatsD, Redis, Traefik and Cloudflared images.

- Documentation:
    - Added https://a-wikimedia-cli.toolforge.org/ with searchable command references, guides, recordings and issue reporting.
    - Retired generated reference publishing to MediaWiki.org and updated online help links, but a landing page will remain.

- Updates and other improvements:
    - Added nightly updates and platform selection from CI ZIPs; prepared the updater for date-based tags (`vYYYY.MM.DD.REVISION`) without automatic downgrades.
    - Fixed WSL browser launching, startup/completion side effects and concurrent telemetry queue handling.
    - Expanded Ziki into a 16-assignment Wikimedia adventure.

## v0.34.0

A bumper release with significant updates across branding, Wikimedia data commands, Toolforge and Cloud VPS integration, GitLab commands, Wiki commands, and the development environment.

- Name and branding:
    - Renamed the project to **a Wikimedia CLI**, reflecting its wider Wikimedia scope.
    - `mw` is being kept as the default executable name, with support for invoking the same binary as `wm`.
    - Further migration will come with time (default binary name, GitLab repo etc)
    - See the new logo: https://commons.wikimedia.org/wiki/File:Logo_of_a-wikimedia-cli.svg

- Wikimedia data:
    - Added `analytics` commands for pageviews, most-viewed pages, edits, most-edited pages, editors, new pages,
      unique devices and media requests, with terminal graphs, CSV output.
    - Added `api` for direct Wikimedia REST requests, including custom headers, JSON fields and raw responses.
    - Added `events list`, `events info` and `events tail` for discovering and following Wikimedia EventStreams feeds.

- Toolforge and Cloud VPS:
    - Embedded the a version of the Toolforge CLI under `mw tools`, including jobs, builds, deployments, shells and Kubernetes commands, direct from your local machine.
    - Added Cloud VPS project and instance discovery, SSH sessions and remote command execution.
    - Added instance creation, image/flavor/network discovery, and volume creation and attachment.
    - Added interactive application-credential setup with hidden secret input.

- GitLab commands:
    - Added `gitlab ci artifacts list` and `gitlab ci artifacts prune`, with filters for age, size and ref prefix.
    - Added token-backed HTTPS pushes when creating merge requests.
    - Recognise Wikimedia GitLab's web, API and SSH hostnames as the same instance.

- Wiki commands:
    - Added `wiki file upload`, including descriptions, authentication through password files, and explicit support
      for uploading new versions.
    - Added `wiki file download` for original uploads or PNG/JPEG conversions of rendered previews.
      Conversion handles WebP responses, preserves PNG transparency and supports exact output widths.
    - Added `wiki page move` for individual pages and prefix renames, preserving histories and leaving redirects.
    - Added move previews, batch limits, pacing and bot-right checks. Repeated batches skip pages already redirecting
      to their intended destinations, while other destination conflicts remain protected.

- Development environment (`mw dev`):
    - Made `mw dev` the canonical development command, keeping `mw docker` as an alias.
    - Made Traefik the default proxy while preserving compatibility with existing development contexts and mounts.
    - Added Cloudflare Quick Tunnel and Holesail providers with authenticated gateway access.
    - Preserve the set of running services across suspend and resume.
    - Added custom-service entries to the dashboard and refreshed the dashboard and gateway interfaces.
    - Added optional OpenSearch Dashboards log browsing for MediaWiki logs and container output.
    - Added `mediawiki update-code` with fast-forward, stash and mop modes, dry runs and recovery references.
    - Added parallel extension/skin cloning with `get-code --jobs`, clearer Git failure reporting and automatic
      Gerrit commit-msg hook installation.
    - Allow source checkout and Git-only update workflows without Docker.
    - Improved MediaWiki installation output with named stages, clearer Composer diagnostics and retries for transient
      network failures during automated setup.
    - Improved SQLite database permissions and concurrent access.
    - Added `mediawiki fresh record` shortcut for recording Selenium test runs.
    - Honour Docker contexts for SDK operations and preserve container command output.
    - Preserve recipe runtime state when synchronising embedded files, and accept paths and compound values in
      container environment arguments.
    - Updated MariaDB from 10.11 to 11.4 LTS, with automatic system-table upgrades on primary and replica.
    - Preserve the replica's saved replication position across service restarts.
    - Refreshed MediaWiki, jobrunner, Shellbox, Quibble, Adminer, phpMyAdmin and supporting service images,
      including PHP security updates (also in previous minor releases).

- Updates and HTTP requests:
    - Use the standard a-wikimedia-cli User-Agent across HTTP clients, embedded tools and Git requests.
    - Reject unsuccessful HTTP responses when downloading self-updates.
    - Avoid changing user configuration ownership when updating through sudo.
    - Send update notices to stderr so they do not corrupt redirected command output.
    - Fixed missing command telemetry.

This testing for this CLI now also runs on Windows, Mac and ARM architectures.
If you want more coverage of specific areas or configurations, let us know on Phabricator.

If you have issues with any of the long list of changes in this release, please report them on Phabricator.
And if you want a downgrade, v0.33.1 would be the version to revert to.

## v0.33.2

Fix UA used for update requests to Wikimedia GitLab API.
(And accidentally merge in main so basically 0.34.0...)

## v0.33.1

- Development environment (`mw docker`):
    - Updated Shellbox service images to builds containing PHP 8.3.36.
    - Updated MediaWiki and jobrunner to `dev/bookworm-php83-fpm:1.0.0-s7` (PHP 8.3.36).
    - Updated Adminer to `adminer:6.1.2` (PHP 8.4.27).
    - Switched phpMyAdmin from `phpmyadmin/phpmyadmin:5` to `phpmyadmin:5` (PHP 8.3.36), as the legacy image did not
      provide a patched PHP build.
    - Updated Quibble to `releng/quibble-bookworm-php83:1.22.0-s3` (PHP 8.3.36).
    - Fixed Quibble's Memcached startup when running as root, including in CI, while preserving the selected execution
      user.
    - These PHP updates
      address [GHSA-w8hw-w9fx-j79w](https://github.com/php/php-src/security/advisories/GHSA-w8hw-w9fx-j79w)
      and [GHSA-6wmf-4rv5-p3rp](https://github.com/php/php-src/security/advisories/GHSA-6wmf-4rv5-p3rp).

## v0.33.0

- `update` command:
    - Fixed Linux self-updates when the temporary directory and executable are on different filesystems.
    - Fixed Windows self-updates involving Windows paths and replacement of the running executable.
    - Fixed panics when retrieving release notes for downgrade updates.
    - Improved update output to clearly describe upgrades, downgrades and the release-note transition, including when no
      notes are available.
    - Fixed formatting when adjacent release-note sections are displayed.
- Development environment (`mw docker`):
    - Improved dashboard service detection by adding a timeout to DNS lookups, configurable with
      `DASHBOARD_DNS_TIMEOUT_MS` and defaulting to 500 ms.
    - Reserved the upper portion of the Docker network address range to prevent automatically assigned service IPs from
      conflicting with DPS.
    - Fixed Linux ARM/ARM64 detection so `DOCKER_DEFAULT_PLATFORM=linux/amd64` is applied reliably when needed.

## v0.32.0

- Improved startup performance:
    - Run update checks concurrently with command execution.
    - Query terminal background color once instead of per command.
- Fixed composer prompt handling in CI/non-interactive flows.
- Updated various Go packages.
- Development environment (`mw docker`)
    - Image updates:
        - `redis:6.2` -> `redis:8.6.4`
        - `shellbox` -> `shellbox:2026-07-03-212105`
        - `releng/node20-test-browser` -> `20.20.2`
        - `eventgate-wikimedia` -> `v1.31.0`
- DPS:
    - Bumped image and allowed overriding bootstrap options.

## v0.31.0

- Exposed/Added `gerrit` command
- Added `gerrit apply-patches` command support (currently marked alpha).
- Added and expanded custom Dockerfile image workflow for `mw docker custom image dockerfile`.
- Added and iterated on `phabricator` (`phab`) command support.
- Added `names` output format to `docker mediawiki sites` command.
- Improved output formatting and template handling.
- Development environment (`mw docker`)
    - Default `XDEBUG_CONFIG` to `client_host=xdebug://gateway`, which should allow using Xdebug without further
      configuration.
    - Recipe work: initial iteration, mount layout changes, test additions/fixes, and support for port env substitution
      in recipe files.
    - Fix composer update/install flow during mw install by always prompting when needed.

## v0.30.1

- Development environment (`mw docker`)
    - Removed faulty `develop` from default `XDEBUG_MODE` (T366986, T420913)

## v0.30.0

- Development environment (`mw docker`)
    - Added `mw docker prometheus` service
    - Added `mw docker grafana` service with automatic Prometheus, Jaeger and Graphite integration
- `update` command
    - Added `--force` option to force force and reinstall even if already on the latest version
    - Fixed cross-device update failures by attempting `os.Rename()` first with fallback to copy if needed (T414004)

## v0.29.2

- Development environment (`mw docker`)
    - Adds support for shellbox-score with httpd service (Thanks @audreypenven)

## v0.29.1

Minor fix removing logging library that was incorrectly imported in the dashboard embed code (resulting in non
operation).

## v0.29.0

If you use the docker based development environment, this release contains a large change to how you access your sites.
Due to upgrading curl in the mediawiki images, *.localhost domains can no longer resolve to the correct services.
As a result all domains have been switched to use the `*.local.wmftest.net` domain instead, which resolves to 127.0.0.1.
This means if you do offline development, you will need to add hosts file entries, see `mw docker hosts` for more
information.

- Added URL to the `docker mediawiki sites` command output
- Improved error page when trying to access a non installed site to show the `mediawiki sites` command.
- Improved `update` changelog output, adding a newline between the different versions if many are upgraded through.
- Improved global command validation when using `--help`
- Fixed telemetry event submission user agent and success check.
- Development environment (`mw docker`)
    - Domains switched to using `*.local.wmftest.net` for better modern curl support. (T388411)
    - Added a dashboard at dash.local.wmftest.net that shows service and site status.
    - MediaWiki service discovery is now done via cached dashboard API data, rather than individual DNS lookups at
      runtime, increasing speed in some situations.
    - Deprecate `elasticsearch` service in favour of `opensearch`
    - Image updates:
        - postgres 13.18 -> 13.23
        - node20-test-browser 20.18.1 -> 20.19.5
        - shellbox 2025-01-12-210619 -> 2025-11-26-175023
        - eventgate -> docker-registry.wikimedia.org/repos/data-engineering/eventgate-wikimedia:v1.26.0
        - search-platform/cirrussearch-elasticsearch-image:v7.10.2-12 -> search-platform/cirrussearch-opensearch-image:
          v1.3.20-6
        - mediawiki buster-php81-fpm:1.0.1-s2 -> bookworm-php83-fpm:1.0.0
- Improved README.

## v0.28.0

- Added `mw wiki page list` command
- Added `--dry-run` option to all `mw wiki page` commands
- Added ability to pass a list of title to `mw wiki page delete`
- Fixed issue with global command flags being parsed and used in the `docker` command.

## v0.27.2

- Revert to using the `buster-php81-fpm:1.0.1-s2` image by default for the `mediawiki` services as
  `bookworm-php83-fpm:1.0.0` contains a version of `libcurl` that breaks mwcli (T388411)

## v0.27.1

- Fixed bug if elasticsearch service created and `ELASTICSEARCH_PORT` env var is not set (T387729)

## v0.27.0

- Added the idea of a `--output web` type, which will open the output in a web browser.
    - Used in `mw version`
    - Used in `mw codesearch search`
- Added an option to `docker mediawiki get-code` to save the Gerrit username and interaction type to the config file.
- Improved `update` command output, including new real progress bar (related to T369835 & T368018)
- Improved configuration handling, including less disk reads and writes.
    - Configuration can now have defaults, and be overridden by environment variables with the `MWCLI_` prefix.
- Improved `gerrit` command config by merging with main config file, and command supports `--username` and `--password`
  flags.
- Improved many error cases, returning errors, rather than panics.
- Fixed exit codes in the case non-existent commands are run, where help text used to be displayed (T293062)
- Fixed command `completion` when no config file exists (T330310)
- Fixed panics when receiving 401 responses from `gerrit` API commands, now correctly errors.
- Development environment (`mw docker`)
    - Added exposure `mysql`, `redis`, `elasticsearch` and `postgres` services by default to ephemeral ports.
    - Added `*_PORT` environment variables to `mysql`, `redis`, `elasticsearch` and `postgres` services, allowing local
      mapping.
    - Fixed order of custom yml files (not positioned last) to enabled overriding of default services and values.
    - Fixed issue with `docker compose` commands and images on linux arm systems, by adding
      `DOCKER_DEFAULT_PLATFORM=linux/amd64` in those situations (T355341)
    - Fixed use of deprecated `${var}` format in `MwddSettings.php` in favour of `{$var}` format. Thanks @dcausse!
    - Image updates:
        - buster-php81-fpm -> bookworm-php83-fpm (Including composer 2.8.3)
        - buster-apache2 -> bookworm-apache2

You might also be interested in this blog post looking at
the [usage of this tool](https://addshore.com/2025/01/mwcli-a-mediawiki-focused-command-line-tool-targeting-developers-over-the-years/).

## v0.26.1

- Improved and fixed `update` output when updating to versions where the changelog can't be shown

## v0.26.0

- Updated `gitlab` command to [1.52.0](https://gitlab.com/gitlab-org/cli/-/releases/v1.52.0)
- Development environment (`mw docker`):
    - Fixed podman issue, `mw docker mediawiki install` now creates a cache dir. By @hoo
    - Fixed parsing of --option=arg as env variable. By @migr
    - Fixed docs in `mw update --version` example. By @migr
    - Image updates:
        - quibble-buster-php83:1.8.0 -> 1.9.1
        - node20-test-browser:20.16.0 -> 20.18.1
        - shellbox images 2024-06-13-133425 -> 2025-01-12-210619...81

## v0.25.1

- Development environment (`mw docker`):
    - Image updates: repos/search-platform/cirrussearch-elasticsearch-image:v7.10.2-5 ->
      repos/search-platform/cirrussearch-elasticsearch-image:v7.10.2-5 (T369811)
    - Image updates: docker-registry.wikimedia.org/wikimedia/mediawiki-libs-shellbox:2024-06-10-140015 ->
      2024-06-13-133425

## v0.25.0

- Development environment (`mw docker`):
    - Fixed extension git remotes in `get-code` command, which were being set incorrectly
    - Added `mw docker jaeger` service
    - Added PHP `memory_limit` setting to default mediawiki settings (2 GiB, mirroring WMF production)
    - Added a limit of 1 second to the main `destroy` command, so things get killed faster
    - Improved handling of git code fetches when no gerrit username is provided
    - Updated some documentation
    - Image updates:
        - postgres:13.14 -> 13.15
        - docker-registry.wikimedia.org/releng/quibble-buster-php83:1.7.0-s2 -> 1.8.0
        - docker-registry.wikimedia.org/wikimedia/eventgate-wikimedia:2023-10-25-155509-production ->
          2024-06-11-192310-production
        - docker-registry.wikimedia.org/wikimedia/mediawiki-libs-shellbox:2024-05-04-233133-* -> 2024-06-10-140015-*
- Added `--dry-run` option to `mw update` command to show what would be updated without actually updating.

Thanks additionally to @hoo, @lucaswerkmeister-wmde, @audreypenven for patches this release.

## v0.24.3

- Fixed updating, which would ommit the `v` while fetching files for auto update (since v0.24.0).

If you ended up on `v0.24.0` and are unable to udpate, you can still update using `mw update --version v0.24.3`.

## v0.24.2

- Fixed `slice out of bounds` on retrieving changelog after a successful `mw update` command.

## v0.24.1

- Added default `HOME` value to `/` for `mw docker mediawiki composer` command. Required in some podman situations with
  `composer` and `podman`.
- Improved error message for `docker <service> expose` commands when container is not running
- Improved layout of grouped sub commands
- Minor internal package adjustments

## v0.24.0

- Added the ability to update to development builds if specifically requested.
- Development environment (`mw docker`):
    - Use `docker compose` by default, rather than `docker-compose` (T283484)
    - Disable SELinux labels for all containers with volumes.
    - `podman` should now work as a drop in replacement for `docker` (T291348)
    - Added `mw docker mediawiki npm` and `npx` commands as shortcuts
    - Added `mw docker mediawiki foreachwiki` command
    - Added `mw docker hosts show` command
    - Added `mw docker citoid` service
    - Added `LocalSettings.d` support for MediaWiki settings
    - Improved `get-code` to also fetch submodules (T353780)
    - Improved `get-code` to not be confusing if there is nothing to clone (T342080)
    - Remove `versions` from docker-compose files to avoid warnings
    - Default image updates: eventgate, node, shellbox, postgres, quibble, fresh

## v0.23.0

- Development environment (`mw docker`):
    - Added `wdqs` and `wdqs-ui` services (T292900)
    - Added a require of `PlatformSettings.php` within the development environment settings file
        - You no longer need to have a commented out `PlatformSettings.php` require line in your LocalSettings.php
    - Improved `get-code` command to exit early if there is nothing to do (T342393)
    - Fix automatic setting of `PORT` and `NETWORK_SUBNET_PREFIX` on `docker mediawiki *` commands (T338235)
    - Fix shellbox-media access from mediawiki (T333183)
    - Image updates:
        - mariadb from 10.9 to 10.11
        - postgres from 13.10 to 13.11
        - releng/node16-test-browser from 0.1.0 to 0.2.0
        - releng/quibble-buster-php81 from 1.5.3 to 1.5.5
        - dev/buster-php81-fpm from 1.0.0 to 1.0.1
        - dev/buster-apache2 from 2.0.0-s1 to 2.0.1
        - wikimedia/eventgate-wikimedia from 2023-02-14-162241-production to 2023-06-22-124213-production
        - wikimedia/mediawiki-libs-shellbox from 2023-03-12-165531 to 2023-05-01-213815

## v0.22.1

- Fixed `mw docker update` which was panicking (T332336)

## v0.22.0

- Added various boolean flags to `wiki page put` command (T331215)
- Added many `gerrit` command. See `mw gerrit --help` for more information.
    - Old gerrit commands based on ssh no longer exist, please use these new API based commands
    - `mw gerrit project current` is now `mw gerrit dotgitreview project`
- Removed spam about "choose a development environment mode" as there is only currently 1 mode.
- Development environment (`mw docker`):
    - Added a continuous job runner, see `mediawiki jobrunner`
    - Added ability to use multiple `custom` service sets (T327069)
    - Added `mediawiki mwscript` command, as a shortcut to the new `maintenance/run.php` script in MediaWiki (T332209)
    - Added `<service> image` commands for getting, setting and resetting an services image override (T330954 & T330955)
    - Added `env has` command to check if an environment variable is set
    - Updated `fresh` to use node 16 image. (T331993)
    - Fixed a verbose error in `mediawiki doctor` when a site was inaccessible
    - Image updates:
        - postgres from 13.9 to 13.10
        - docker-registry.wikimedia.org/releng/quibble-buster-php81 from 1.5.1 to 1.5.3
        - docker-registry.wikimedia.org/wikimedia/mediawiki-libs-shellbox image group to 2023-03-12-165531

## v0.21.0

- Fixed `--no-interaction` not working in some situations (T330307)
- Development environment (`mw docker`):
    - Added check to see if docker is running before commands execute (T329920)
    - Fixed slow DNS lookups when disconnected from the internet, which caused slow MediaWiki requests (T326735)
    - Added `mediawiki doctor` checks:
        - Check if `vendor` directory exists (T330926)
        - Check if a site has been installed (T330928)
        - Check if a site is accessible (T330929)
        - Check if container image overrides are set (T331136)
    - Image updates:
        - docker-registry.wikimedia.org/releng/quibble-buster-php81:1.4.7-s3 to 1.5.1
        - docker-registry.wikimedia.org/wikimedia/mediawiki-libs-shellbox images to 2023-02-24-002648

## v0.20.0

- Added XDG standards usage for config directory location (T305150)
- Added persistent Gerrit HTTP authentication for cli commands
- Added `--files`, `--repos` and `--exclude-files` flags to `codesearch search` command
- Added helpful information for the user when service are created, such as `mailhog`, `graphite`, `adminer` and
  `phpmyadmin`
- Added long documentation text for the `graphite`, `adminer` and `phpmyadmin` commands
- Updated `gitlab` command to [1.25.3](https://gitlab.com/gitlab-org/cli/-/releases/v1.25.3)
- Fixed `mw gerrit` command output for commands that used ssh
- Removed any suggestions to `sudo` using the CLI, instead providing alternative options
- Development environment (`mw docker`):
    - Added tab completion when `MEDIAWIKI_VOLUMES_CODE` is entered via wizard
    - Added `docker update` command to pull and update all created containers
    - Added `docker hosts where` command to show you where the hosts file is
    - Added `docker <service> expose` command for most services, exposing an internal port locally (T299514)
    - Added the ability to run multiple separate development environments via the `--context` flag (T301002)
    - Added the `--force-recreate` command to service `create` commands (T313411)
    - Added `docker mediawiki get-code` command for fetching MediaWiki, skins and extensions from Gerrit
    - Added notes about Windows hosts files when using WSL and the `docker hosts` commands
    - Added `docker mediawiki doctor` command to help find common issues
    - Removed code clone wizard from `docker mediawiki` command startup, instead prompting users to use
      `docker mediawiki get-code`
    - Image updates:
        - postgres `postgres:13.6` -> `postgres:13.9`

## v0.19.1

- Development environment (`mw docker`):
    - Fixed `MW_DB` handling for `mediawiki exec` commands

## v0.19.0

- Added `config get` and `config set` commands
- Updated `gitlab` command to [1.23.0](https://gitlab.com/gitlab-org/cli/-/releases/v1.23.0)
- Development environment (`mw docker`):
    - Image updates:
        - mysql `mariadb:10.8` -> `mariadb:10.9.4`
        - mediawiki `d-r.wm.o/dev/buster-php74` -> `d-r.wm.o/dev/buster-php81`
        - quibble `d-r.wm.o/dev/quibble-buster-php74` -> `d-r.wm.o/dev/quibble-buster-php81`

## v0.18.0

- Added more command examples
- Improved top level short command descriptions
- Development environment (`mw docker`):
    - Added long form `docker-compose` command description
    - Fix incorrect grouping of `keycloak` command
    - Image updates:
        - `eventgate-wikimedia`: `2022-06-07-105344-production` -> `2022-11-28-190331-production`
        - `graphite-statsd`: `1.1.10-3` -> `1.1.10-4`
        - `releng/quibble-buster-php74`: `1.4.4` -> `1.4.7-s1`
        - `dev/buster-php74-fpm`: `1.0.0-s1` -> `1.0.0-s3`
        - shellbox* `2022-03-10-142520` -> `2022-12-05-111819`

## v0.17.0

- Added grouping of commands in help command output
- Added support for advanced outputs in `version` command
- Added `output` help command explaining how to use `--output`, `--filter` and `--format`
- Added integer support to `--filter`
- Added support for `*string` and `string*` string filters with `--filter`
- Improved `ziki` location selection, command description and some invalid input handling
- Fix document indentation during markdown rendering

- Development environment (`mw docker`):
    - Add `mediawiki sites` commands to list recently installed sites
    - Add ability to pass an `--ip` to `hosts` commands
    - Improved speed of `restart` commands by internally using `docker-compose restart` (T314894)

## v0.16.0

- Development environment:
    - Fix `docker exec` commands always have a 0 exit code (T307583)
    - Image updates:
        - `eventgate-wikimedia`: `2022-05-10-150602-production` -> `2022-06-07-105344-production`
        - `graphite-statsd`: `1.1.10-1` -> `1.1.10-3`

## v0.15.0

- Fix `no binary release found` when running `mw update` on Windows (T309450)
- Update mediawiki image to `buster-php74-fpm:1.0.0-s1` which includes `composer` version `2.1.8` (T311821)

## v0.14.0

- Add `config where` command to show where the config is located
- Add `tools exec` and `tools cp` commands for interacting with WMF Tools (T308928)
- Fix verbose output when updating (T302216)
- Fix `toolhub` commands error (T308929)
- Fix various typos in inline documentation
- Development environment:
    - Add a `keycloak` service (T309053)
    - Fix settings of wgStatsdServer for graphite service (T307365)
    - Image updates
        - `graphiteapp/graphite-statsd:1.1.8-8` -> `graphiteapp/graphite-statsd:1.1.10-1`
        - `eventgate-wikimedia:2022-02-01-141357-production` -> `eventgate-wikimedia:2022-05-10-150602-production`

Thanks to @ollieshotton, @cicalese, @samtar, @addshore for patches this release.

## v0.13.1

- Fix files being created as owned by root when using `sudo` as part of the suggested update path (T306981)
    - These files will now be created as the user running root where possible
    - The `~/.mwcli/.events` file will also not be recreated repeatedly, to avoid ownership changes

## v0.13.0

- Added `restart: unless-stopped` for most containers so that previously running containers are auto started after
  reboot (T305839)
- Added the ability to override images used for all services using environment variables (T306023)
- Added the ability to run multiple fresh (and quibble) commands simultaneously (T305683)
- Added the `restart` command to `stop` and then `start` the current running containers (T305943)
- Added `mysql mysql` and `mysql-replica mysql` commands that run the `mysql` cli in the mysql containers (T306864)
- Changed `resume` to `start` with a backward compatible alias (T305823)
- Changed `suspend` to `stop` with a backward compatible alias (T305823)
- Improved HTML error message when MediaWiki database can not be found, including commands that might help (T305099)
- Fix duplicated sub commands of `mw docker custom`
- Fix duplicated and broken sub commands of `mw docker shellbox`

## v0.12.1

- Fixed `glab` commands that make use of a `-v` flag
- Updated various docker dev environment images:
    - mediawiki-web `buster-apache2:1.0.0-s1` -> `buster-apache2:2.0.0`

## v0.12.0

- Added `cs` alias for `codesearch` command
- Added `gl` alias for `gitlab` command
- Improved syncing of file permissions for dev environment files
- Updated various docker dev environment images:
    - eventgate `2021-10-21-192154-production` -> `2022-02-01-141357-production`
    - graphite `1.1.8-2` -> `1.1.8-8`
    - quibble `quibble-buster-php74:1.3.0-s1` -> `quibble-buster-php74:1.4.4`
    - mediawiki `stretch-php73-fpm:3.0.0` -> `stretch-php74-fpm:3.0.0`
    - mediawiki-web `stretch-apache2:2.0.0` -> `buster-apache2:1.0.0-s1`
    - mariadb `10.7` -> `10.8`
    - postgres `13.5` -> `13.6`
    - shellbox* `2022-01-06-073153` -> `2022-03-10-142520`

## v0.11.0

- Added `gerrit ssh` command
- Added `gerrit api `command
- Added `--project` option to `gerrit changes` command
- Improved verbose output flag to enable use of `-v` and `-vv` (T301691)
- Improved output formats of some commands, including `--output`, `--format`, `--filter` including new `json` output
    - `gerrit changes`
    - `codesearch`
- Improved output when binaries are needed on disk (such as docker) that do not exist (T301557)
- Fix display of help when search term is missed in `codesearch search` command
- Fix display of help when search term is missing in `toolhub tools search` command
- Fix indenting of help and usage text across commands
- Fix `codesearch search` commands usage when spaces appear in the search text (needed urlencoding) (T301973)
- Fix color usage in output when not in a TTY across commands
- Fix mistaken INFO log of periodical version check output
- Fix tab completion for `docker` command (T301693)
- Updated docker dev environment fresh image to `node14-test-browser:0.0.2-s4`
- Added easter eggs ;)

Thanks to @bpirkle & @ollieshotton for patch submissions
Thanks to @itamar, @ollieshotton for bug reports & requests

## v0.10.2

- Fixed handling for relative paths not starting with `./` during initial MediaWiki setup wizard (T300867)
- Fixed handling for windows absolute paths that look like `D:\` etc during initial MediaWiki setup wizard (T300867)
- Logging now uses the `logrus` library, so verbose output has changed slightly (T301005)

## v0.10.1

- Fixed wizards prompting on `destroy` commands (T292331)
- Fixed telemetry question being asked again if being run with sudo (T300412)
- Fixed telemetry on `docker env` commands

## v0.10.0

- Added a progress bar while the `update` command is downloading an update (T293586)
- Improved formatting of release notes once `update` command has completed
- Updated `gitlab` command to [1.22.0](https://github.com/profclems/glab/releases/tag/v1.22.0)

Docker development environment:

- Added `where` command for the working directory of the development environment
- Added `mediawiki where` command for the MediaWiki directory
- Added `custom where` command for the `custom.yml` location
- Added 5 `shellbox <type>` service commands for commonly used shellbox services
- Improved `docker resume` output to not show "failed" services, that have never even been started (T299631)
- Improved formatting of long command descriptions
- Updated `nginx-proxy` image from `jwilder/nginx-proxy:0.9` to `jwilder/nginx-proxy:0.10`
- Updated `mediawiki-fresh` image from `wm.o/releng/node14-test-browser:0.0.2` to
  `wm.o/releng/node14-test-browser:0.0.2-s3`
- Updated `mediawiki-quibble` image from `wm.o/releng//quibble-buster-php74:1.1.1` to
  `wm.o/releng//quibble-buster-php74:1.3.0-s1`
- Updated `mysql` images from `mariadb:10.6` to `mariadb:10.7`
- Updated `postgres` images from `postgres:13.2` to `postgres:13.5`
- Fixed handling for relative paths starting in `./` during initial MediaWiki setup wizard (T294177)
- Fixed Windows issue to do with file embedding `Failed to open file: embed\files.txt` (T295473)
- Fixed issue where MediaWiki would create an unreadable `mw-GlobalIdGenerator-UID-88` file and error (T293682)

## v0.9.0

- Added `wiki page push` command for updating a single MediaWiki page.
- Added help text when `exec` commands are run without arguments (T294851).
- Added optional telemetry submission via Wikimedia Event intake (T293583).
- Improved error message when `exec` commands are run without running containers.
- Improved on wiki documentation with auto generated command reference https://www.mediawiki.org/wiki/Cli/ref.

## v0.8.1

- Fixed development environment `exec` and internal command running with `docker-compose` version 2

## v0.8.0

Development environment specific:

- Added `custom` service set, usable by creating a `custom.yml` (see the help output for details)
- Updated `eventlogging`, `graphite`, `mediawiki-web` & `mariadb` image versions

## v0.7.0

- Added `codesearch` command
- Added the ability to `update` to a specific `--version` (including rollback)
- Fixed "dirty" state in verbose version output

Development environment specific:

- Fixed the chown of some directories on `mediawiki install`
- Fixed running `fresh` or `quibble` after a previous failed command
- Fixed default `fresh` and `quibble` environment variables
- Fixed typos in setup wizard

## v0.6.0

- Added `toolhub search` command.
- Added `--type` filter to `toolhub list` command.

Development environment specific:

- Added `eventlogging` service.
- Fixed removal of nonexistent volumes through some commands.
- Fixed regression in 0.5.0 with passing env vars into exec commands such as
  `mw docker mediawiki exec -- XDEBUG_SESSION=1 php test.php`

## v0.5.0

- Added `toolhub` command for `list`ing and `get`ing tools.
- Added `gerrit change list` command.
- Added `gerrit group members` command.
- Improved all prompt questions.
- Now also built targeting `darwin/arm64`.

Development environment specific:

- Added `elasticsearch` service.
- Added a `mailhog` service https://github.com/mailhog/MailHog.
- Fixed issues cloning MediaWiki and Vector with a non shallow clone during setup.
- Fixed SQLite permission issues.
- Fixed issue with using `maintenance/shell.php`.
- Fixed some `quibble` commands.
- Fixed trying to save `/etc/hosts` file even when nothing had changed.

This release was made on 17th October 2021.

## v0.4.0

- Added `gerrit` command with `project` subcommand.
- Added `docker fresh` command.
- Added `docker memcached` command and service.
- Added `docker env clear` command to clear all environment variables.
- Added work in progress `docker quibble` command.
- Improved help output for the `docker redis` command.
- Fixed exit codes for various `docker hosts` commands.
- Fixed aborting of initial setup prompts for `docker mediawiki` (thanks Lens0021).
- Fixed typos throughout (thanks Lens0021).
- `$wgTmpDirectory` is no longer set by `docker mediawiki`, allowing the MediaWiki default to prevail.

This release was made on 15th October 2021.

## v0.3.0

- Added `gitlab` command for interacting with the Wikimedia Gitlab instance.
- Added `--no-interaction` option to all commands with user prompts.
- Changed update check period from 1 day to 3 hours.
- Fixed long wait when checking for update with no internet.
- Fixed fatals on regular update check failures.

This release was made on 4th October 2021.

## v0.2.1

- `mw docker mediawiki install`
    - Added long help message, explaining what the command does.
    - Fixed composer lockfile check & prompt for composer update.
    - Fixed moving and restoration of LocalSetting.php during install.
    - Fixed leaving .bak LocalSettings files around if we correctly move the file back.
- `mw docker mediawiki exec`
    - Added mediawiki log tail example.

## v0.2.0

This is the second release built by CI on Gitlab, but the first that will be served to users.
From this point forward users will automatically update from Gitlab releases.

- Added verbose flags to the `version` and `update` commands.
- Changed default output of the `version` command.
- Changed default output of the `update` command when no update is available, making the output more useful.
- Removed `update_channel` from the configuration, the only update channel is now Gitlab.

## v0.1.0-dev.20210920.1

There are no functionality changes in this release compared to `v0.1.0-dev-addshore.20210916.1`.

This is the first release built by CI on Gitlab.

## v0.1.0-dev-addshore: [addshore/mwcli development on github](https://github.com/addshore/mwcli)

### [v0.1.0-dev-addshore.20210916.1](https://github.com/addshore/mwcli/releases/tag/v0.1.0-dev-addshore.20210916.1)

* `mw dev hosts`: command added to interact with your `/etc/hosts` file if needed
* `mw dev * exec`: commands can now have environment variables passed to them. e.g.
  `mw dev mediawiki exec -- FOO=bar env`
* `mw dev`: ports are now checked for availability before listening begins
* `mw dev adminer`: Updated from `adminer:4.8.0` to `adminer:4` (enabling minor update)
* Fix typos

### [v0.1.0-dev-addshore.20210910.1](https://github.com/addshore/mwcli/releases/tag/v0.1.0-dev-addshore.20210910.1)

* `mw dev mediawiki phpunit`: Command has been removed, please use `mw dev mediawiki exec`
* `mw dev`: Use correct terminal size in all `exec` commands
* `mw dev destroy`: Fix command description

### [v0.1.0-dev-addshore.20210909.1](https://github.com/addshore/mwcli/releases/tag/v0.1.0-dev-addshore.20210909.1)

* `mw update`: Stop printing update success release notes twice
* `mw dev docker-compose` no longer breaks if passed no arguments
* `mw dev mediawiki`: Switch default MediaWiki PHP version to 7.3
* `mw dev mediawiki`: Include `php-ast` in MediaWiki container
* `mw dev mediawiki`: Output details of username, password and domain of MediaWiki site after install
* `mw dev mediawiki`: Nicer error from MediaWiki if no DB exists when loading a site
* `mw dev mediawiki install`: now requires that you specify a `--dbtype`
* DEV: `make`: Fix generation of staticfiles using make

### [v0.1.0-dev-addshore.20210907.1](https://github.com/addshore/mwcli/releases/tag/v0.1.0-dev-addshore.20210907.1)

* Enable updates from releases.wikimedia.org
* Fix segfaults caused by xdebug and `xdebug.var_display_max_` -1 values.
  ([phabricator](https://phabricator.wikimedia.org/T288363))
    * MediaWiki no longer has `ini_set( 'xdebug.var_display_max_depth', -1 );` set
    * MediaWiki no longer has `ini_set( 'xdebug.var_display_max_children', -1 );` set
    * MediaWiki no longer has `ini_set( 'xdebug.var_display_max_data', -1 );` set

### [v0.1.0-dev-addshore.20210806.1](https://github.com/addshore/mwcli/releases/tag/v0.1.0-dev-addshore.20210806.1)

* Fix mysql server db check complaining about Countable ([phabricator](https://phabricator.wikimedia.org/T287695))
* Prepare for releases from releases.wikimedia.org
* Take backups of LocalSettings incase they get lost
* Create a user .composer directory if it doesn't exist ([phabricator](https://phabricator.wikimedia.org/T288309))

### [v0.1.0-dev-addshore.20210714.1](https://github.com/addshore/mwcli/releases/tag/v0.1.0-dev-addshore.20210714.1)

* Replace docker command with mwdd functionality
* Introduce a dev alias for use with your main development environment command
* Introduced basic cli configuration and config command

### [v0.1.0-dev-addshore.20210703.1](https://github.com/addshore/mwcli/releases/tag/v0.1.0-dev-addshore.20210703.1)

* Improve updater output
* mwdd
  ** Removed the confusing mwdd create command
  ** Implemented mwdd suspend and mwdd resume
  ** Fix most --user options for most exec commands
  ** Remove duplicate phpunit command

### [v0.1.0-dev-addshore.20210627.1](https://github.com/addshore/mwcli/releases/tag/v0.1.0-dev-addshore.20210627.1)

[https://github.com/addshore/mwcli/compare/v0.1.0-dev-addshore.20210524.1...v0.1.0-dev-addshore.20210627.1 Commits]

* mwdd: Use docker-compose 3.7 file versions
* mwdd: Use stretch-php72-fpm:3.0.0 image for MediaWiki, which fixed XDebug issues

### [v0.1.0-dev-addshore.20210524.1](https://github.com/addshore/mwcli/releases/tag/v0.1.0-dev-addshore.20210524.1)

[https://github.com/addshore/mwcli/compare/v0.1.0-dev-addshore.20210523.2...v0.1.0-dev-addshore.20210524.1 Commits]

* Allow users to choose if they update or not
* Check for new updates daily
* mwdd: Make use of a composer cache
* mwdd: Fix permissions of data and log mounts
* mwdd: Internally use maintenance/checkComposerLockUpToDate.php
* mwdd: Add exec commands for all services

### [v0.1.0-dev-addshore.20210523.2](https://github.com/addshore/mwcli/releases/tag/v0.1.0-dev-addshore.20210523.2)

[https://github.com/addshore/mwcli/compare/v0.1.0-dev-addshore.20210523.1...v0.1.0-dev-addshore.20210523.2 Commits]

Initial addshore dev build of most mwdd functionality.
