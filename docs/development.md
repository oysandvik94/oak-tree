# Development

## Prerequisites

- Go.
- tmux.
- git.
- GitHub CLI (`gh`) for PR cache refresh/open behavior.
- Pi CLI for end-to-end manual testing.

The app is Linux-oriented in v1 because tmux popup behavior and the default paths are Unix-specific.

## Common Commands

```sh
go test ./...
go run . --help
go run . popup
go run . new --root /path/to/repo
go run . new --root /path/to/repo --branch feature/example
```

Create a local config for dashboard testing:

```sh
mkdir -p ~/.config/oak-tree
cat > ~/.config/oak-tree/config.toml <<'EOF'
root_search_dirs = [
  "~/dev/general",
  "~/work",
]
roots = [
  "~/src/standalone-project",
]
EOF
```

Format Go files before finishing changes:

```sh
gofmt -w .
```

## Manual Pi Verification

Pi integration requires an installed `pi` binary and a durable `oak-tree` executable; do not launch long-lived Pi panes from `go run`.

1. Install oak-tree.
2. Create a session and confirm tmux opens Pi on the left at 60% width and `nvim` on the right at 40%.
3. Run a prompt and confirm the dashboard changes to `working`, then `done` when Pi settles.
4. Without `@juicesharp/rpiv-ask-user-question` or `@eko24ive/pi-ask`, ask Pi to make a choice that requires user input. Confirm oak-tree's fallback `question` tool opens, the dashboard shows `question`, and answering or cancelling restores `working`.
5. Install `@juicesharp/rpiv-ask-user-question`, start a new session, and confirm only `ask_user_question` is exposed and produces the same `question` → `working` transition. Repeat with `@eko24ive/pi-ask` and confirm only `ask_user` is exposed.
6. Exercise `/new`, `/resume`, and `/fork`; confirm the current Pi session id/file is recorded on the same oak-tree session JSON.
7. Exit Pi and confirm the dashboard changes to `idle`.

Confirm each linked session row shows its `ccusage@20.0.20` cost after the background usage refresh completes. The selected row should be highlighted, and rows should not repeat a `tmux` label. A row is matched only when its stored Pi session ID is the same UUID as `ccusage`'s `period`; a path is accepted only if it embeds exactly one UUID.

## Session Naming Verification

`TestPiSessionNaming` runs the embedded extension against a stub model registry, without model calls or live Pi sessions. It covers a scoped list with no small model, current-model fallback, inexpensive same-provider selection, first-input-only behavior, deliberate names, manual-rename/shutdown races, empty/error responses and timeout warnings. Metadata/card tests verify branch-first and project-plus-ID fallbacks, generated names and retained project/branch context. Existing conversations must not be backfilled.

## Manual Office Verification

1. Run `oak-tree office`, or press `f` in the dashboard. Confirm a local browser page opens with separate paired-agent characters, live task text, and all sessions in the roster.
2. Change an agent's task/state through normal Pi activity. Confirm the page updates without reloading. With no agent selected or hovered, verify every onscreen agent has only a small A/J badge and status dot above its head, without leader lines. Hover a character or badge, keyboard-focus a badge, and select an agent: its full name and branch must wrap without truncation while other badges stay compact. Hold the pointer still at badge centers and edges: names must not flash, and showing the popup must not resize or relocate the badge. Selection must subtly highlight the partner too. Move away, blur, deselect, poll and resize to check details close correctly. Confirm a new role-attributed Campfire post appears above its author, even while that role has an in-progress task. Check two speakers at once, ten-second expiry, no replay on selection/reload, and full text retained in the sidebar. Badges/ribbons must avoid character hit targets and remain inside the scene; only ribbons use thin tethers.
3. Drag to orbit, right-drag to pan, and select a roster entry. Confirm no real agent state changes. Click empty space or press scene-focused Escape to deselect; polling must keep selection clear. Double-clicking or Open session should focus only the intended managed session.
4. Zoom, pan, press `f` with the canvas focused, and resize to a narrow browser window. Confirm hit-testing stays aligned and the roster and activity feed stack below the scene. Confirm no header or scene control panels remain.
5. Confirm the training wing has eight unique stations: squat, deadlift, pec deck, bench press, leg press, lat pulldown, seated row and leg extension. Observe bent-knee barbell squats, straight-arm deadlifts, seated flies, moving pec-deck handles and weight stacks, and staggered sets followed by floor rests and station rotation. Check that machine changes, floor rests and spotter travel stay inside training rather than detouring through the hallway, including when retargeted mid-walk. Raise a question during a set or in transit: the agent must visibly run to coaching at 2.5 times walking speed, then stop running on arrival. Review/blocked overrides and ordinary travel must still walk. With more than eight workers, verify waiting agents get turns, exercise choices vary without immediate repeats, and no station has unrelated users. Verify an idle partner spots the working architect or junior, follows station changes, and leaves when its own work or question starts. The session must remain busy while either partner works. In isolated fixtures, increment a role's failure counter and verify that exercise's failed lift and spotter assistance; raise a new question and complete the whole session to verify their distinct reactions. First load, unchanged polling, and bridge generation changes must not replay old failures. Change status or remove a worker during a set and during travel: reservations must release, routes must stay in clear lanes, and bars must return to their resting positions. Also observe individually timed curls, presses, squats, towel breaks, stretches, drinks, reading, hand raises and pacing. Confirm two ready agents sit on the recovery sofa with bent knees, two review agents use the table, and remaining agents keep separate floor stations. Check sofa arrivals/departures go around the sides and pacing stays within its zone. With reduced motion enabled, routines and the animation clock must stop while activity keeps updating and state changes snap to the correct station. Press Space with the scene focused and confirm it does not change the motion preference. Check disconnection as well.
   In isolated fixtures, vary each role's `todo.completed` independently from zero through four and above. Verify one extra plate pair per completion (capped at four extras), larger dumbbells and more selected/moving stack blocks, without transferring progress to the partner. Reopen/reset tasks and omit a summary: explicit lower counts reduce the load; missing data retains the last known load. Check these changes still render with reduced motion. Observe a plate pickup or partner handoff beside the next reserved squat rack, deadlift platform, bench press or leg press. Check a short, slower two-handed carry, alignment with the actual sleeve, a visible slide onto it and hand release before approaching the exercise position and chalking up. There must be one transferred plate, not a held copy plus an attached copy. Floor rests must not initiate plate carrying, and selector-stack machines must not mime loading plates. Interrupt the pickup/handoff/carry/loading with questions, task-load changes, partner removal and parking; props and reservations must reset. Complete a working pair and verify adjacent recovery places, a single fist bump with meeting hands, paired drinks, bench wiping and occasional flexing. Interrupt with work, questions, parking, unknown status or removal and confirm no stale interaction remains. Initial ready snapshots must not invent a completion. No cardio workout routines or sound should appear; only urgent question-room travel should run.
6. Reopen the office and confirm the server is reused. Close the dashboard and confirm the page remains live. Verify disconnection is visible if the office server stops.
7. In an isolated test state directory, verify wrong/missing tokens, foreign/null Origins, unexpected Hosts, unsupported methods, and unknown asset paths are rejected. Answer POSTs also require a same-origin header, JSON content, and a bounded body. Use synthetic text containing HTML to confirm it is displayed as text rather than interpreted.
8. Verify each role uses its own active status: training for working, coaching for questions, recovery for ready. Session/group review and blocked overrides use their own zones and take precedence over questions. Verify an idle architect or junior spots its working partner without claiming another machine, while questions and parked states retain their own zones. Check live transitions through the connecting aisle, growth beyond six agents per zone, unknown status, agent removal, and an empty gym. Check cached PR and task details in the inspector.
9. Use synthetic pi-ask flows to exercise single, multi, preview, custom-text, note, and explicit cancellation responses. Confirm normalized values/labels reach the original flow exactly once. Check terminal completion, stale/replayed IDs, invalid answers, missing acknowledgements, reload/shutdown, disconnected sockets, and draft preservation during polling. Do not answer real pending questions as a test.

Focused checks do not require a model call:

```sh
go test ./internal/oaktree -run '^(TestOffice|TestPiOffice|TestPiCommand|TestEnsurePiExtension|TestPiSessionNaming|TestSessionNam|TestCampfirePersistsAgentRole)' -count=1
```

To also check the installed pi-ask normalizer, set `PI_ASK_REMOTE_SOURCE` to its `src/remote-ask.ts` file. That optional contract harness uses Node's TypeScript stripping (Node 24 or newer), copies only that source to a test directory, and never launches an agent or modifies the installed package. Socket and mock-event tests use isolated state directories. Use Node 24 or newer when running the bridge tests; the Go-only server tests do not require Node.

The exercise registry in `assets/gym/exercises.js` defines eight equipment exercises and three floor exercises. Every exercise provides a normal pose and handlers for every entry in `gymEventTypes`. Adding an exercise or event without the matching handlers fails registry validation and the focused gym checks. `events.js` converts real snapshot changes into visual events; do not infer conversation events from assistant prose.

Gym characters use `assets/gym/character-catalog.js` for asset metadata and seeded selection, and `characters.js` for the original voxel builders. The catalog combines six builds, 22 hairstyles, 14 tops, six bottoms, six footwear designs, six face shapes, five facial-hair designs, eight headwear designs, three eyewear designs, three ear accessories, four wrist accessories, nine graphics and five sock styles. Optional slots also include a `none` choice. Eight complexion palettes and eight natural hair palettes supply skin and hair colours. Sixteen colour-balanced jersey/trim palettes combine independently with eight trouser and eight shoe colours, rather than repeating complete muted kits. Builds have deliberately distinct shoulder, waist, limb and face widths; head/neck heights vary without moving arm or leg joints. Roomier outerwear has wider bodies and sleeves. Assets include varsity jackets, overshirts, knitwear, cargo trousers, high-tops, caps, bucket hats and modelled pixel graphics, not just texture recolours.

Each role's hashed ID independently seeds named selection channels. Weighted choices favour ordinary everyday and gym wear. Approximately 8% of looks get exactly one playful accent: a cat beanie or sprout band, a duck/planet/mushroom/cat graphic, or unusual socks. Compatibility metadata prevents fitted hats over tall hair, hoods through long back hair, hidden ear accessories and novelty socks concealed by trousers or high-tops. Appearance is automatic, cosmetic and unrelated to agent names, roles or work state. There is no reroll control or stored appearance state. The same ID and catalog produce the same look across polling, browser reloads, removal/re-addition and world rebuilds; catalog changes may change generated looks.

Characters share cube geometry and cached solid materials, keep one owned shirt texture each, and batch only rigid siblings. Removal disposes the actor's instance buffers and shirt resources, never the shared geometry or solid materials. A whole-world teardown disposes the remaining shared resources once. Headwear height metadata and each build's head position keep badges above the character. The scene uses neutral tone mapping, a near-neutral daytime key, restrained ambient fill and warmer night lamps; oak, clay brickwork, sage upholstery and clothing use restrained saturation against charcoal flooring and machinery. The training wing's wall lights use a softer warm white so its brickwork and equipment stay balanced with the side rooms. Preserve the `.49` upper-arm length, `.41` forearm/hand reach, `.44` hip-to-knee offset and existing hand/foot anchors when changing silhouettes: exercise grips, plates and paired gestures depend on them.

`TestOfficeGymCharacters` sweeps 8,192 seeds for catalog reachability, independent combinations, stable choices, compatibility and playful-accent frequency. It constructs examples covering every catalog entry to check geometry, head bounds, rig anchors and shirt ownership. For character-art changes, inspect a fixed-seed sample plus every new asset from front, side and rear. Check long hair, hats and hoods during head turns, knees and cuffs when seated, and hands during a lift, plate carry and paired gesture. Remove/re-add agents and expand the room to verify stable appearances and resource cleanup. Keep concept galleries and screenshots outside the checkout.

The browser sources, original voxel builders and vendored Three.js r170 modules are embedded from `internal/oaktree/officeweb/`. There is no npm build or runtime Python requirement. Assets under `assets/gym/` use relative module imports and the existing self-only CSP. Three.js's MIT license is beside its vendored modules. The former PNG artwork generator remains in `tools/office-art/` but is not used by the gym.

`departures.js` renders local orbital exits when all roles of a previously visible session disappear from a successful snapshot. Each session's roles start together. It captures visible cube transforms and colours into independent instance buffers, so the original actors and shirt resources can be freed immediately, and an exit survives a simultaneous capacity rebuild. The effect owns its temporary materials, uses no character textures, and releases its buffers and materials after 2.15 animation seconds, on reappearance, or on view teardown. Shared effect geometry is released on view teardown. Departures neither participate in picking/reservations nor enter camera-fit bounds. Reduced motion bypasses them; disconnects freeze their clock. No backend event, persistent history or model call is added.

`overlays.js` coordinates overhead badges, on-demand names and notifications, accounting for onscreen character bounds. `partners.js` coordinates local paired gestures and recovery ordering; `state.js` maps each role's current completed-todo count to a bounded visual load. These features use existing snapshots and never create task history or make model calls. `TestOfficeGymRoutes` checks internal machine/floor/spotter routes, obstacle clearance, room changes and mid-walk retargeting at normal and expanded capacities; `TestOfficeGymMotion` checks question running without changing ordinary walking or reduced-motion poses.

`tests/gym-characters-browser.cjs <tempdir>` uses the same external Playwright/Chromium setup described below. It loads the production character modules in a standalone preview without calling application APIs. It selects fixed seeds covering every catalog entry, checks geometry and fabric fingerprints across rebuilds and a browser reload, applies all exercise and representative interaction poses, and checks instance/shirt disposal without freeing shared resources or growing texture memory. Front/side/rear galleries, pose frames and a synthetic fixture manifest are written under `<tempdir>/characters/`.

`tests/gym-browser.cjs` exercises the embedded page with synthetic API responses. It intercepts **all** API requests, including mutations, so it never sends a real agent a message, answer, note or focus request. It covers placement, unique equipment and exclusive reservations, partner spotting, role-specific live load changes and resets under reduced motion, permanent compact badges, stable stationary-pointer center/edge hovers across all badges, full names/branches on hover, focus or selection, paired highlighting, automatic per-role Campfire ribbons and expiry, measured question-running speed and arrival, mouse/keyboard interaction, forms, offline recovery, capacity changes, paired orbital departures, reduced-motion and role-change suppression, final-agent exit/empty-state ordering, repeated-snapshot deduplication, full-height desktop and stacked mobile layouts, Bergen seasonal lighting with reduced motion, and a WebGL failure fallback. To run it, install Playwright in an external tooling directory, build oak-tree to a temporary binary, create a private temporary state directory, and start that binary with `office --serve --state-dir <tempdir>`. Then run `node tests/gym-browser.cjs <tempdir>` with `NODE_PATH` pointing to the tooling directory's `node_modules`. If needed, set `PLAYWRIGHT_CHROMIUM_EXECUTABLE` to an installed Chromium executable. `OAK_GYM_SCREENSHOT` selects an overview screenshot outside the checkout (default `/tmp/oak-gym-integrated.png`); `OAK_GYM_BUBBLES_SCREENSHOT` selects the simultaneous-notification screenshot (default `/tmp/oak-gym-notifications.png`). `OAK_GYM_HOVER_SCREENSHOT` selects the expanded-name screenshot (default `/tmp/oak-gym-hover.png`). Stop only that isolated preview process afterward. `tests/gym-loading-browser.cjs <tempdir>` uses the same isolated setup for the normal-motion handoff → short carry → sleeve insertion → exercise sequence and interruption; it writes `loading-*.png` frames inside the temporary state directory. Run software-WebGL checks separately from CPU-bounded Go route tests to avoid competing for their short timeout. A software-rendered browser check is not a hardware performance benchmark.

Keep browser screenshots, test state, and authentication records outside the checkout. Because assets are embedded, an already-running office server keeps its original frontend until it is restarted with the rebuilt binary; refreshing the browser alone cannot update it.

## Dashboard Snapshot Setup and Checks

Snapshot export has no Go/npm build dependency, but needs an optional Node.js runtime, Playwright and its matching Chromium at execution time. Install these deliberately in a tooling directory **outside the checkout**, for example:

```sh
npm install --prefix "$HOME/.local/share/oak-tree-capture" playwright
"$HOME/.local/share/oak-tree-capture/node_modules/.bin/playwright" install chromium
export NODE_PATH="$HOME/.local/share/oak-tree-capture/node_modules"
```

If Chromium is managed separately, `PLAYWRIGHT_CHROMIUM_EXECUTABLE` selects its installed executable; keep it compatible with Playwright. The host must support Chromium's sandbox, its required OS libraries (WebGL is not needed for text export). Missing dependencies or unsupported rendering are reported without installing packages, changing system settings or retrying with unsafe flags. The legacy gym browser script's sandbox/SwiftShader overrides are **not** capture defaults.

Go snapshot checks use synthetic state and temporary files. They compare the complete exported text with production DashboardModel.View(), cover all five columns, folded groups, selected cached PR/CI, frozen ages, ANSI colors/escaping/wide and combining graphemes, byte/mode/mtime preservation, no bridge/command contact, atomic publication, blank/invalid PNGs, cleanup, missing Node/Playwright and cancellation:

```sh
go test ./internal/oaktree ./cmd -run 'TestDashboardSnapshot' -count=1
```

Opt into real browser checks only after the optional dependencies exist:

```sh
OAK_TREE_SNAPSHOT_BROWSER=1 go test ./internal/oaktree ./cmd -run 'TestDashboardSnapshot' -count=1 -v
```

These checks require successful sandboxed nonblank captures at reference (2048×803), desktop (1440×1100) and narrow (390×844) dimensions, with all network traffic denied, profile cleanup and blank-terminal failure checks. They fail, rather than silently weakening the sandbox, on unsupported hosts. `OAK_TREE_SNAPSHOT_PREVIEW_DIR` can point to an existing private directory outside the checkout to retain synthetic desktop/mobile images for visual review. No real state or authentication record is used. For the command and JSON contract, see [exporting the dashboard as PNG](session-lifecycle.md#exporting-the-dashboard-as-png).

## Usage Accounting

The dashboard deliberately parses the pinned `ccusage@20.0.20 session --json` Pi row schema and fails its refresh on a schema change rather than guessing field aliases. Its cost is scoped to the Pi session IDs stored on that oak-tree session; it is not the global Waybar amount.

For global Pi reconciliation and fork fixtures, use the dotfiles helper from the dotfiles checkout:

```sh
python3 scripts/test_pi_usage.py
python3 scripts/pi_usage.py --timezone Europe/Oslo report --since 2026-08-01 --until 2026-08-31
```

The report is local-only: do not commit its output because it contains local session paths. It records the scanned root, excluded copied entry identities, and the pinned ccusage comparison.

## Testing Guidance

Prefer unit tests for command construction, parsing, state storage, and git path decisions. Avoid requiring a live tmux server in ordinary `go test ./...` runs. If live tmux tests are added later, guard them behind an environment variable.

## Debug Logs

External command diagnostics are written to:

```text
~/.local/state/oak-tree/logs/oak-tree.log
```

Use this when debugging create failures:

```sh
tail -50 ~/.local/state/oak-tree/logs/oak-tree.log
```

## Design Notes

- Keep external commands behind small adapters.
- Keep the dashboard responsive by loading session status, Git state, PR metadata, and usage through Bubble Tea commands instead of blocking rendering.
- Keep PR metadata refreshes behind the service layer. Dashboard startup may queue background refreshes only for missing or stale branch-backed session caches; selected-session force refresh remains explicit through `p`.
- Keep documentation in sync with lifecycle and state changes.
