---
name: herdr
description: "Control Herdr when explicitly requested. Resolve the requested workspace, pane, or agent from live CLI state; missing caller environment does not prevent an explicitly targeted report or operation."
---

# Herdr

Herdr organizes terminals into workspaces, tabs, and panes, recognizes coding agents running inside panes, and exposes the current session through the `herdr` CLI.

Check whether the calling environment provides Herdr context:

```bash
test "${HERDR_ENV:-}" = 1
```

`HERDR_ENV` identifies caller context, not CLI connectivity. If it is absent, do not assume that the CLI is unavailable or stop an explicitly requested report or operation. Never set `HERDR_ENV=1` to pretend that caller context exists.

For an explicit existing target:

1. Confirm the CLI connection with `herdr status server`. If it returns a running, compatible server, use that connection. If the intended connection is unclear, inspect `herdr session list --json` and ask only when multiple running sessions remain plausible. Do not start a server merely to deliver a report.
2. Resolve the target through `herdr workspace list` and `herdr agent list`. A user reference such as `ws:1` or `workspace 1` is the number shown in the sidebar, which is the `display_number` field (not `number`, which is the position in the stored order (creation order until a workspace is moved) and differs from the screen when workspaces are reordered, for example handoff children placed under the daily workspace). Match it to the returned `workspace_id`, then select the intended pane or agent in that workspace. Ask before sending or creating anything if the recipient remains ambiguous: the workspace has several candidate panes or agents, or the number disagrees with the label the user gave. Never construct an opaque ID from a display number.
   If the `display_number` key is missing (older server), no entry matches, or two entries share it, do not fall back to `number` or list position: show the label and cwd candidates and ask. `display_number: null` means that row is hidden (for example in a collapsed worktree group); keep matching the other rows. The value is a snapshot of the server's current view and matches the sidebar only for the desktop layout with `dot_spaces` enabled; confirm with the user when a request has only a number and a client with another layout may be attached.
   Display numbers can change after a workspace closes: the previous `ws:3` may become `ws:2`. Resolve each new numbered request from live state, using the label and cwd to identify the task; continue an already-resolved operation with its returned workspace and pane IDs.
3. Without caller context, pass the resolved target ID explicitly. Do not use `--current`, omit the target, or infer it from UI focus. A sandbox connection failure is not proof that the server is stopped; use the environment's normal approval mechanism when appropriate.
4. For a requested report, use `herdr agent prompt <pane_id> "<message>"` and confirm delivery with a targeted `agent read`. Follow the recipient's subsequent work only when the user requested tracking.

For a new-workspace handoff, follow the `handoff` skill's external-entry procedure. Use the workspace and pane IDs returned by creation for starting the agent and confirming delivery. Creating a new workspace and reporting to an existing one are separate tasks.

## Learn the current CLI

The installed binary is the authority for command syntax. Start with:

```bash
herdr --help
```

Then print the relevant command group by running the group without a subcommand:

```bash
herdr agent
herdr pane
herdr workspace
herdr tab
herdr worktree
herdr terminal
herdr notification
herdr integration
herdr session
```

Do not run bare `herdr` for discovery; it launches or attaches the TUI. Do not probe a mutating nested command by omitting arguments. Commands such as `herdr workspace create` are valid with defaults and will execute.

Most control commands return JSON. Read identifiers and state from those responses instead of predicting them.

## Understand layout, panes, and agents

Choose the primitive that matches the job:

- Workspace, tab, and pane topology organize terminal locations.
- Pane commands control raw terminals, shells, tests, servers, input, and output.
- Agent commands control the recognized coding agent currently occupying a pane.

A pane exists whether or not it contains an agent. `agent start` requires an existing available shell pane and never creates, splits, or moves layout. Use pane commands for ordinary processes. Use agent commands when Herdr must validate agent identity or interpret `idle`, `working`, `blocked`, `done`, and `unknown` lifecycle states.

Agent commands accept either a unique live agent name or the pane ID currently hosting that agent. They do not accept terminal IDs or bare agent-kind labels. Names must match `[a-z][a-z0-9_-]{0,31}` and be unique among live agents. A name follows the current pane occupant and is cleared when that agent exits, is released, or is replaced.

`idle` means the agent is ready for input and its tab has been seen in the focused Herdr UI. `done` is the same underlying idle state after unseen background work finishes. Focusing the tab or targeting the pane or agent with a focus command marks it seen. CLI reads do not mark it seen. `blocked` means Herdr recognized an approval or question UI. `unknown` means an agent is present but Herdr cannot classify it confidently; it does not prove completion.

### Reload agent detection rules

Herdr 0.8.2 keeps the active agent manifests in the running server. On this version, `herdr server reload-config` reloads `config.toml`, and `herdr agent explain --file <path> --agent claude` can see the rule on disk while the server still uses the previous rule.

Confirm that `herdr api schema --json` lists `server.reload_agent_manifests`. Use `herdr status server` for the intended session to resolve its socket. Set `socket` to the returned path and call the reload endpoint:

```sh
printf '%s\n' '{"id":"reload-agent-manifests","method":"server.reload_agent_manifests","params":{}}' |
  nc -U -w 3 "$socket"
```

Check for `result.type: agent_manifest_reload`. Exercise the changed state in a test pane, then run `herdr agent explain <pane_id> --json`. Check that the relevant rule in `evaluated_rules` matches while the marker is visible and stops matching when it disappears. A higher-priority rule may still be reported as `matched_rule`.

## Use IDs and caller context

Public IDs are opaque stable handles:

- workspace: `w1`
- tab: `w1:t1`
- pane: `w1:p1`

Closed tab and pane IDs are not reused. A pane moved into another workspace receives a new workspace-qualified pane ID. After `pane move`, continue with `.result.move_result.pane.pane_id` or the live agent name. The old value is reported as `.result.move_result.previous_pane_id`; only the moved process's inherited caller context keeps resolving that old ID, so do not use it as a general agent target.

Herdr injects the caller's context into each managed pane:

```bash
printf '%s\n' "$HERDR_WORKSPACE_ID" "$HERDR_TAB_ID" "$HERDR_PANE_ID"
```

Prefer `--current` when a pane command should target the calling pane. Omitting a target may use the UI-focused pane, which can belong to the user or another client.

Discover live state with:

```bash
herdr workspace list
herdr tab list --workspace "$HERDR_WORKSPACE_ID"
herdr pane current --current
herdr pane list --workspace "$HERDR_WORKSPACE_ID"
herdr agent list
```

Creation responses expose the IDs to use next. `workspace create` returns `.result.workspace`, `.result.tab`, and `.result.root_pane`. `tab create` returns `.result.tab` and `.result.root_pane`. `pane split` returns the new pane as `.result.pane`.

## Start and coordinate an agent

Default to a sibling pane in the current tab and the current working directory. Do not create a workspace, tab, worktree, or different cwd unless the user explicitly requests that topology or location.

Honor a direction requested by the user. Otherwise inspect the caller pane:

```bash
herdr pane layout --pane "$HERDR_PANE_ID"
```

Split a wide pane to the right and a narrow or tall pane down. Avoid repeated same-direction splits that create unusably narrow columns or short rows. Keep the user's focus in the calling pane and explicitly preserve the caller's working directory:

```bash
herdr pane split --current --direction right --cwd "$PWD" --no-focus
```

Replace `right` with `down` when appropriate. Read the new pane ID from `.result.pane.pane_id`.

An available shell pane must be at its interactive prompt, with the shell itself in the foreground and no foreground command, editor, or agent running. Start a supported agent in that pane with a useful unique name:

```bash
herdr agent start reviewer --kind codex --pane <returned-pane-id>
```

Use the kind requested by the user. Run `herdr agent` to inspect the installed kind list and options. Pass native agent arguments only after `--`:

```bash
herdr agent start reviewer --kind codex --pane <returned-pane-id> -- <agent-args...>
```

A successful `agent start` returns only after Herdr detects the expected agent in the same pane and considers it ready for interactive input. If the agent is blocked during startup, the command returns `agent_not_ready` immediately but keeps the name available for `agent read` and `agent send-keys`. Wait until the agent becomes idle before prompting it. Startup defaults to a 30-second timeout.

Submit work through the agent surface:

```bash
herdr agent prompt reviewer "Review the current diff and report only actionable findings." --wait --timeout 120000
```

`agent prompt` honors the pane's live bracketed-paste mode and sends text followed by encoded Enter after a short delay. It rejects an agent already waiting at an approval or question dialog with `agent_blocked` before sending any input. Inspect the blocked UI and ask the user before answering it. For normal agent work, `--wait` is enough: it waits for the first settled `idle`, `done`, or `blocked` state. Do not repeat those defaults with `--until`.

A prompt sent from a non-working state must produce an observed lifecycle change within five seconds. Otherwise Herdr returns `agent_prompt_stalled` instead of waiting indefinitely. This wait tracks lifecycle state, not an individual turn; if the agent is already working, completion of the active turn may satisfy it.

Use `--until` only for a state-specific workflow, such as waiting for an already-running agent to request input:

```bash
herdr agent wait reviewer --until blocked --timeout 120000
```

Without `--until`, standalone `agent wait` uses the same settled-state defaults as `agent prompt --wait`.

Use logical keys for interactive agent UI controls:

```bash
herdr agent send-keys reviewer esc
herdr agent send-keys reviewer ctrl+c
```

Herdr validates all keys before writing any bytes. Read the result through the resolved agent:

```bash
herdr agent get reviewer
herdr agent read reviewer --source recent-unwrapped --lines 120
```

If a wait fails or returns `blocked`, inspect `agent get` and `agent read` before deciding what input to send. Use the pane surface only when raw terminal control is intentional.

## Run an ordinary command in another pane

Create a sibling pane with the same geometry rule, preserve the caller's working directory, and keep user focus unchanged:

```bash
herdr pane split --current --direction right --cwd "$PWD" --no-focus
```

Read the new pane ID from `.result.pane.pane_id`, then run and inspect the command:

```bash
herdr pane run <returned-pane-id> "just test"
herdr pane wait-output <returned-pane-id> --match "test result" --timeout 120000
herdr pane read <returned-pane-id> --source recent-unwrapped --lines 120
```

`pane run` atomically sends command text and Enter. `pane wait-output` searches the selected snapshot immediately, so output that already exists can match. Use `--match <text>` for a literal substring or `--regex <pattern>` for a Rust regular expression. Omitting `--timeout` allows an indefinite wait.

Use the read source that matches the task:

- `visible`: the currently rendered viewport.
- `recent`: recent rendered output, including soft wraps.
- `recent-unwrapped`: recent output with soft wraps joined; prefer it for logs and transcripts.
- `detection`: the plain-text bottom-buffer snapshot used for agent detection.

Use `--format ansi` when colors and terminal styling are evidence. Otherwise use text.

`--lines` asks Herdr for more rows from the pane's available screen and host scrollback. If increasing it does not reveal more of a completed response, the pane is probably running the agent on the terminal's alternate screen. Rows that leave the alternate screen do not enter Herdr's host scrollback, so a larger line count cannot recover them.

After that failed read, ask the agent to write its complete response as Markdown in a temporary directory and reply only with the file path, then read the file directly. Use this only as a fallback; do not request file output in the initial prompt.

## Stage text without submitting

Inspect the target prompt and preserve any existing draft. In Claude Code with Vim bindings, confirm INSERT mode before using `pane send-text`; text sent in NORMAL mode is interpreted as commands and can lose its leading characters. Enter insert mode first when needed. Use `pane send-text` without Enter, then read the prompt again to verify the complete text remains unsent.

## Safety and coordination rules

- Distinguish prompt suggestions from actual unsent user input. A suggestion is not an execution request. When the user identifies it as a suggestion, follow an explicit closure request without treating it as a draft that blocks closure; preserve actual unsent input.
- Use `--no-focus` for background work unless the user asked to switch context.
- Use `--current`, an explicit pane ID, or a unique agent name. Do not rely on another client's focused pane.
- Parse IDs from JSON responses. Do not derive them from sidebar order or examples.
- Do not close workspaces, tabs, panes, or sessions you did not create unless the user explicitly asked.
- Never run `herdr server stop` from an active session unless the user explicitly intends to stop the server and its pane processes.
- Never kill the main Herdr process. Use named test sessions for experiments that need an isolated server.
- CLI server errors are JSON on stderr with exit status 1. CLI syntax errors exit with status 2.

## 作業完了時の worktree 削除

- 担当タスクの作成元が、成果の受け入れ後に自分が管理する一時 worktree を片付ける。`idle` や `done` の表示だけでタスクの完了を判断しない。
- 成果が採用先に取り込まれたか、再取得できる参照に保存されたかを確認する。未追跡ファイルを含む差分を確認し、必要な証跡やローカル設定を退避する。保留中・再開予定のタスクは worktree を保持する。
- 既存の worktree を整理するときは、差分が残っていても修正の目的を調べ、後続PRや現在の実装が同じ問題を解決しているか確認する。置き換え済みの差分や検証ファイルは、必要に応じて元のコミットと一緒に復元できる形で退避する。
- Herdr 管理下の worktree は、workspace が開いているうちに `herdr worktree remove --workspace <workspace_id>` を実行する。通常の `herdr workspace close` ではチェックアウトが残る。
- `git worktree add` で作った一時 worktree は、対応する Herdr workspace があれば `herdr workspace close <workspace_id>` で閉じる。利用中のプロセスの終了を確認してから `git -C <repo> worktree remove <path>` を実行する。
- Herdr または Git が削除を拒否した場合は `--force` を使わず、残った差分と理由を記録する。
- workspace 一覧と `git worktree list` を再取得し、対象の消滅を確認する。最終報告に削除結果か保留理由を記載する。

## トラブルシューティング

ワークスペースの自動命名、エージェント起動後の入力や完了検知、ステータス表示の切り分けは [`references/troubleshooting.md`](references/troubleshooting.md) を参照する。
