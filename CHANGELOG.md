# Changelog

Notable, user-facing changes. Newest first.

## 0.4.0 — 2026-12-05

- **The desktop app lives in the notification area.** `ringmaster-gui.exe`
  now has a tray icon. Closing the window hides it there and your tasks keep
  running, where before it stopped them all. Click the icon to bring the
  window back; right-click for Start all, Stop all and "Quit and stop all
  tasks". The icon's tooltip says how many tasks run and how many failed.
  Start it with `-tray=false` for the old behaviour.
- **Laravel's scheduler is one click.** The Laravel template now adds a
  `schedule` task (`artisan schedule:work`), which runs your scheduled
  commands every minute with no cron entry or Task Scheduler job. For a
  project you already have, Settings has "+ Scheduler" and "+ Queue worker"
  under its tasks. Like the queue worker, the scheduler runs only when you
  start it.
- **One copy per config file.** Starting the desktop app again shows the
  window of the copy that is already running. It used to start a second copy
  that tried to run the same tasks on the same ports.

## 0.3.0 — 2026-11-24

- **New look and layout, built around the logo.** The home screen is now a
  board of project cards in Ringmaster's own colours and typeface, in light
  and dark. Each project has a ring with one node per task; when everything is
  up it draws the logo.
- **A failed task says why.** The card shows the exit code and the last line
  the task printed, or why it could not start (for example which program holds
  its port), with "Try again" next to it. Before, you had to open the log.
- **The port is a link.** Click it to open the running app in your browser.
- **It works on a phone.** The old page was wider than a phone screen and its
  panels overlapped. There is now a proper small-screen layout.
- **Settings moved out of the way.** The configuration editor no longer takes
  a quarter of the window; it opens from "Settings" on a card. "Remove project"
  moved in there too, away from the everyday buttons.
- **Pick folders instead of typing them.** The project folder and the PHP
  folder have a "Browse" button: the Windows folder dialog in the desktop app,
  and a folder list in the browser that also works from a phone. Picking a
  folder for a new project suggests its id.
- **Forms point at the problem.** A field that is missing or wrong turns red
  and says what it wants, under the field, once you leave it or try to save.
  Errors from saving appear in the form, not in a message that disappears.
- **Unsaved changes are safe.** Closing a form you changed (Esc, Close or
  Cancel) asks before throwing the changes away.
- **Error messages stay until you dismiss them.** Confirmations such as
  "Saved" still leave after a few seconds.
- **Works with the keyboard and with a screen reader.** Settings, Add project
  and the folder list are real dialogs: focus goes in when they open and back
  where it was when they close, and Esc closes them. Every button has its own
  name ("Stop serve in Blog", not seven buttons called "Stop"), and a task that
  fails is announced.
- **Follows your text size.** Larger text set in the browser makes the whole
  page larger without cutting anything off. On Android and ChromeOS the page
  also opts in to the system text size (Chrome 146 and later).
- The theme switch now flips what you see and goes back to following the system
  when you switch back, and it stays in step between tabs. Windows contrast
  themes and "reduce motion" are respected.
- The PHP screen shows which project uses which PHP version.
- `GET /api/status` reports each project's `port` and `url`, and for a task its
  `run` count and, when it failed, `exit_code` and `last_output`.
- The project editor has fields for a task's subfolder (`cwd`) and environment
  variables (`env`), under "folder and environment" on each task. Until now
  they could only be set in `ringmaster.yaml`.

## 0.2.0 — 2026-11-14

- **New: no YAML needed to get started.** `ringmaster serve` and the desktop
  app used to refuse to start without a `ringmaster.yaml` that already had a
  project in it. They now start empty; add your PHP folder and first project in
  the UI, and the file is created for you in `%APPDATA%\Ringmaster`. An
  existing `ringmaster.yaml` in the current folder still wins, so nothing
  changes for current setups, and one next to `ringmaster.exe` is now found
  too, whatever folder you start it from.
- **PHP from Herd, XAMPP, Scoop and Homebrew is found.** A PHP folder no
  longer has to be named `php-<version>`: any folder with a `php.exe` in it is
  asked for its version. With no `php_roots` configured, the default folders
  of Laragon, XAMPP, Herd and Scoop (Homebrew on macOS) are searched as well,
  so a fresh install usually finds PHP by itself. Setups that list `php_roots`
  resolve exactly as before.
- **Logs survive restarts.** Restarting a task used to clear its log, so the
  output that explained why you restarted it was gone. The log pane now keeps
  it and marks where each run starts. The log file next to the config is no
  longer emptied on every start either: it is appended to, and moved to
  `.log.1` once it passes 4 MB. `ringmaster logs` without a running daemon
  prints the last 2000 lines of it.
- Fixed: every task start left a background writer and an open file handle
  behind until Ringmaster exited.
- **Fixed: the add-project form forgot what you typed.** Choosing a template,
  or adding or removing a task, cleared the id, path, PHP version and port.
- **The project's PHP is now on `PATH` for every task.** `{php}` already ran
  the right `php.exe`, but anything a task started in turn (`composer`, an npm
  script calling `php artisan`) picked up whichever PHP was first on the
  machine's `PATH`. Every task of a project with a `php` version now runs with
  that version's folder first on `PATH`.
- **New: `ringmaster run <project> <command>`.** Runs a one-off command in the
  project folder on the project's PHP, without remembering which `php.exe`
  that is: `ringmaster run shop php artisan migrate`,
  `ringmaster run shop composer install`. It exits with the command's exit
  code.
- **New: `env` and `cwd` on tasks.** `env` sets environment variables for one
  task and may use `{php}`, `{host}` and `{port}`; `cwd` runs a task in a
  subfolder of the project.
- Changed: a project whose `php` version is not installed now shows an error
  even if none of its tasks uses `{php}`.
- **Fixed: a task that exited right away had an empty log.** Whatever a
  process printed just before exiting was thrown away, so a task that crashed
  on startup (a missing `artisan`, a syntax error) showed as `failed` with no
  reason. Every line is now kept, and the exit status is logged after it.

## 0.1.3 — 2026-11-14

- **Security: other web pages can no longer drive the API.** While
  `ringmaster serve` was running, any page open in your browser could send
  requests to `127.0.0.1:9090`, add a project with a command of its choice and
  start it. Requests that change anything are now accepted only from the
  Ringmaster page itself or from non-browser clients (the CLI, `curl`);
  requests with a foreign `Host` header are rejected, which closes the DNS
  rebinding route; JSON bodies must be sent as `application/json`. The desktop
  app was not affected: it does not open a port. If you ran `ringmaster serve`
  on 0.1.2 or earlier, check `ringmaster.yaml` for projects you did not add.
- **`-listen` on a non-loopback address now requires an access token.**
  `ringmaster serve -listen 0.0.0.0:9090` prints a URL ending in `?token=...`;
  open it once per browser. API clients send `Authorization: Bearer <token>`.
  The CLI picks the token up by itself. The token changes on every start.
- **New: `restart: always`.** Restarts a task after any exit you did not ask
  for, including a clean one. Use it for queue workers: `artisan queue:restart`,
  `--max-time` and `--max-jobs` make the worker exit with code 0, which
  `on-failure` leaves stopped. The Laravel template in the UI now uses it.
- **Fixed: `on-failure` stopped restarting after 5 crashes in total.** The
  limit was meant to be 5 in a row, but the count never went back to zero, so a
  worker that crashed now and then stayed down after the fifth time. A run of
  10 seconds or more now resets it.
- Restarts back off: 1 s, then doubling up to 30 s while the task keeps exiting
  right after it starts. Stopping a task during that wait takes effect at once.
- A task waiting to be restarted no longer shows the PID of its dead process.

## 0.1.2 — 2026-11-09

- **Fixed: one busy port no longer takes everything down.** If an autostart
  task could not start at launch (typically because another process held its
  port), `ringmaster serve` and the desktop app exited and no project started.
  Now the failure is shown on that task, e.g. "port 8101 on 127.0.0.1 is in use
  by PID 1234 (php.exe)", and every other project starts normally. The message
  clears on the next successful start.
- **Fixed: no half-started projects.** When a project's primary task fails to
  start, its other tasks (`vite`, `queue`) are no longer started on their own.
- `examples/demo` runs its three projects on PHP 8.4, 8.3 and 8.2, and each page
  shows the PHP version that served it.

## 0.1.1 — 2026-11-09

- `ringmaster.exe` and `ringmaster-gui.exe` carry the Ringmaster icon and
  Windows version info (product name, version, description); release builds
  stamp the tag's version into it.
- The web UI has a favicon.
- `examples/demo`: three invented projects (`shop`, `blog`, `crm`) with
  simulated Vite and queue processes, for trying Ringmaster without a real
  Laravel app.

## 0.1.0 — 2026-10-23

First public release.

- Renamed from byob to Ringmaster.
- `ringmaster -version` (or `ringmaster version`) prints the version.
- Pushing a `v*` tag builds both binaries on GitHub Actions and publishes
  `ringmaster_<tag>_windows_amd64.zip` with a SHA-256 checksum.
- **Fixed: duplicate default ports.** Projects that omit `port` are now each
  allocated a **unique** port from `defaults.port_range`. Previously every
  port-less project was handed the first bindable port (usually 8000) because
  allocation ran before earlier projects' tasks had started listening — so
  `ringmaster serve` started several Laravel apps on the same port and the later
  ones failed. Declared project ports and external task ports are also
  excluded from allocation.
- `ps` and the web UI no longer show the project port next to tasks that do
  not own it (e.g. `vite`, `queue`); only the primary task and tasks with a
  `ready: {type: port}` probe carry a port.
- Clearer errors: a config missing `version: 1` now says exactly that (and
  points at `ringmaster.example.yaml`); a missing `ringmaster.yaml` suggests
  `copy ringmaster.example.yaml ringmaster.yaml`.
- `ringmaster --help` exits cleanly (no `flag: help requested` noise) and
  `ringmaster help` prints usage.

## M3 — 2026-07-21

- Graceful stop on Windows (CTRL_BREAK before Job Object kill).
- Console codepage decoding for non-UTF-8 output.
- macOS/Linux support: POSIX process groups, identity-checked reaping,
  `lsof` port-holder lookup, Unix PHP discovery.
- `external: true` observed-only tasks with per-task probe `port`.
- `requires_docker: true` preflight with a clear failure message.
- State file writes retry on Windows sharing violations.

## M2 — 2026-07-20

- `ringmaster serve` daemon: web UI + REST + WebSocket log streaming.
- CLI routes through the daemon when it is running.
- Manage projects and `php_roots` from the web UI; atomic `ringmaster.yaml`
  write-back.

## M1 — 2026-07-20

- `ringmaster.yaml` registry, PHP discovery, version-prefix resolution.
- Supervision with Windows Job Objects (no orphan processes).
- Port precheck with holder PID/image lookup; readiness probes; log ring
  buffers mirrored to files; identity-checked state reaping.
