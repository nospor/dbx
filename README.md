# Dbx — TUI Database Client

A terminal-based database client written in Go with vim-mode editing, multi-database support, and a command palette.

## Features

- **Databases**: PostgreSQL, MySQL, SQLite, dBase/FoxPro (`.dbf`), MSSQL, MongoDB, OrientDB (via HTTP), Elasticsearch (via REST API)
- **Three-panel layout**: Explorer | Query Editor | Results — each pane shows **key hints** on the bottom border (long lines truncate if the pane is narrow)
- **AI assistant** (optional right column, **experimental** for now): chat with a configured CLI (e.g. `cursor-agent` or `claude`), per connection/database; transcript with **Normal** mode cursor (reverse-video cell like the query editor) and **Insert** for prompts; in Insert, `enter` sends the prompt and `alt+enter` inserts a newline; `enter` in Normal copies the latest AI SQL from a fenced `sql` code block to the query editor; `@` / `#` insert table/column names from schema; **`/results`** sends the prompt together with the results pane’s last successful query and its grid (see **AI Assistant** below)
- **Vim mode**: Normal and Insert mode with motions (h/j/k/l, w/b, gg/G, dd, etc.)
- **Multi-query support**: Separate queries by blank lines; execute the one under the cursor
- **SQL syntax highlighting** via chroma
- **Tab autocomplete** for table names, column names, and SQL keywords (columns are loaded automatically when you expand a database / refresh schema—no need to open each table first)
- **Query history** per connection/database — `ctrl+p` / `ctrl+n` replace the buffer with older/newer entries; `backspace` (normal mode) opens a **filterable** popup — stored in `history.json`
- **Per-database editor drafts** — the query pane is remembered per connection/database; drafts save when you leave Insert mode (`esc`) and when switching databases; stored in `query-contents.json` (separate from history)
- **Query tabs** — each connection/database opens as a tab in the query editor (`tab` / `shift+tab` to cycle; command palette `n` opens a new tab next to the current tab; command palette `r` renames the active tab; command palette `D` opens a **centered confirm popup** — `y` or `enter` to close, `n` / `esc` / `q` to cancel). Open tabs and custom tab labels are restored on startup (`open-tabs.json`)
- **External editor integration** — edit the current tab in your system's command-line editor (determined by `$EDITOR`, `$VISUAL`, or falling back to `nano`). Hit `ctrl+g` (Normal or Insert mode) or open the command palette (`space`) and press `g` to launch. When you exit the editor, the tab's contents are updated with the changes.
- **Folder-scoped tabs and drafts** (optional) — set **`folder_based`** to **`true`** in `config.json` so open tabs and query drafts are grouped by the **directory you start dbx from** (`cd` into project A vs project B). Data still lives under `~/.cache/dbx` (or `$XDG_CACHE_HOME/dbx`); nothing is written inside your project folders
- **Command palette** (**space**, then a letter) with context-aware commands per panel (`n` add connection in explorer; `a` toggles AI pane from explorer / editor / results / AI)
- **Fullscreen** any panel with space+f
- **Export** results to CSV or JSON; **bulk export** all table and view DDLs to a `.sql` file in the current folder
- **Copy** cell or row to clipboard
- **MongoDB Queries**: For MongoDB, write BSON/JSON commands directly in the editor (e.g. `{"find": "users", "filter": {"name": "alice"}}`). `dbx` runs them via `runCommand` and formats the results.
- **Elasticsearch Queries**: For Elasticsearch, write REST API shorthand commands (e.g. `GET /myindex/_search {"query":{"match_all":{}},"size":100}`) or bare JSON search bodies. Results are rendered as a table from `hits.hits`. Indices appear as "databases" and the index name as the "table".
- **OrientDB Queries**: For OrientDB, use standard SQL-like syntax. **Note**: You must use the HTTP port (default **2480**), as the binary port (2424) is not supported.
- **DBF (dBase / FoxPro)**: Connect with driver `dbf` and set **File Path** to a `.dbf` file or a directory of `.dbf` files. Each file is a table. Press `s` on a table to browse the first 100 rows (deleted records are skipped). Typed SQL is not supported yet.
- **Themes**: terminal (default), dark, light, catppuccin-mocha, catppuccin-latte, nord, gruvbox-dark — configurable in config file

## Install

```bash
git clone ...
cd dbx

# to quickly build
go build -o dbx .

# or (builds slower, but binary is smaller)
go build -trimpath -ldflags="-s -w" -o dbx .

# then run
./dbx

# you may also want to copy the binary to your PATH (and run it from any place), e.g.:
sudo cp dbx /usr/local/bin/
```


## Configuration

Config is stored in `~/.config/dbx/config.json` (UI settings only):

```json
{
  "layout": {
    "explorer_width_pct": 25,
    "editor_height_pct": 50,
    "ai_pane_width_pct": 25
  },
  "theme": "catppuccin-mocha",
  "status_message_seconds": 5,
  "query_timeout_seconds": 30,
  "folder_based": false,
  "ai": {
    "selected_app": "cursor-agent",
    "max_history_size_kb": 1024,
    "max_results_context_kb": 0,
    "disable_agent_workdir": false,
    "agent_workdir": "",
    "apps": {
      "cursor-agent": {
        "models_command": "cursor-agent models",
        "models_response_format": "Available models\n\n{models}\n\nTip: use --model <id> (or /model <id> in interactive mode) to switch.",
        "create_session_command": "cursor-agent create-chat",
        "session_mode_flag": "--mode ask",
        "resume_session_flag": "--resume",
        "model_flag": "--model"
      },
      "claude": {
        "models_command": "",
        "models_response_format": "",
        "create_session_command": "",
        "session_mode_flag": "-p --tools Read,Grep,Glob --strict-mcp-config",
        "resume_session_flag": "--resume",
        "model_flag": "--model",
        "new_session_flag": "--session-id",
        "prompt_via_stdin": true
      }
    }
  }
}
```

Omit `ai` to keep defaults. The `apps` map defines named profiles; `selected_app` must match one key, which is also the executable dbx runs. Each profile supplies shell commands and flags dbx uses when spawning the CLI. Set **`"selected_app": "claude"`** to use Claude Code; an existing `config.json` that already has an `apps` map needs the `claude` profile above added by hand.

- **`session_mode_flag`** — arguments added to every call. The `claude` profile uses print mode with read-only tools and no MCP servers; add `--model <name>` here to choose a model.
- **`create_session_command`** — command that prints a new chat id. For CLIs without one, set **`new_session_flag`** instead: dbx generates a UUID, passes it with that flag on the first prompt, and uses **`resume_session_flag`** afterwards.
- **`prompt_via_stdin`** — when **`true`**, the prompt is piped to the CLI instead of being written to a temporary file (see **AI Assistant** below).

After switching `selected_app`, each chat keeps its visible transcript but starts a new CLI session, so the new app does not know the earlier messages.

- **`query_timeout_seconds`** — default **`30`**. The timeout in seconds for executing database queries. If a query takes longer than this limit, the execution is canceled and a timeout error is displayed in the results pane.
- **`folder_based`** — default **`false`**. When **`false`**, open query tabs and editor drafts use a single global set (see **Data files**). When **`true`**, tabs and drafts are stored **per startup working directory** (absolute path), so running `dbx` from `/path/to/project-a` restores a different tab set than from `/path/to/project-b`. On-disk files use a `global` entry plus a `by_folder` map of paths; legacy flat files are upgraded when saved. If the key is missing from an older `config.json`, dbx rewrites the file with **`"folder_based": false`**.

Within `ai`:

- **`max_history_size_kb`** — soft cap for transcript size warnings / history handling for the AI integration.
- **`max_results_context_kb`** — maximum size (in KB) of the **query + result rows** block appended to the outbound prompt when you use **`/results`** in the AI pane. Default is **0** (unlimited / no limit). If set to a positive value, long SQL is truncated and rows are cut off with a truncation note if the limit is reached.
- **`disable_agent_workdir`** — when **`false`** (default), dbx runs the AI CLI with **`cmd.Dir`** set to **`agent_workdir`** (or, if **`agent_workdir`** is empty, **`$XDG_CACHE_HOME/dbx/aiagentfolder`**, falling back to **`~/.cache/dbx/aiagentfolder`**). The directory is created if it does not exist. This avoids launching tools like `cursor-agent` from a large repo directory (fewer index/workspace reads). When **`true`**, the AI process inherits dbx’s working directory (same behavior as older dbx releases).
- **`agent_workdir`** — absolute or relative path for that isolated working directory. Leading **`~/`** is expanded to your home directory; **`$VAR`** environment expansion is applied. If empty and **`disable_agent_workdir`** is **`false`**, the default cache path above is used.

Available `theme` values: `terminal`, `dark`, `light`, `catppuccin-mocha`, `catppuccin-latte`, `nord`, `gruvbox-dark`.

Connections are stored separately in `~/.cache/dbx/connections.json`.

**`database` field**: Leave empty to show all databases. Use a comma-separated list (e.g. `"db1,db2"`) to show specific databases.

## Data files

| File                                   | Purpose                                                                                                                                                                          |
| -------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `~/.config/dbx/config.json`            | UI preferences (theme, layout, status message duration, optional **`folder_based`**)                                                                                             |
| `~/.cache/dbx/connections.json`        | Saved connections                                                                                                                                                                |
| `~/.cache/dbx/history.json`            | Executed queries (filterable history popup, ctrl+p/n buffer browse)                                                                                                              |
| `~/.cache/dbx/query-contents.json`     | Full editor buffer text per `connection_id:database` (drafts; not the same as history). With **`folder_based`**, includes **`global`** and **`by_folder`** (path → per-tab text) |
| `~/.cache/dbx/open-tabs.json`          | Ordered open query tabs and active tab. With **`folder_based`**, includes **`global`** and **`by_folder`** (path → tab list); otherwise only **`global`** is used                |
| `~/.cache/dbx/ai_sessions.json`        | AI chat messages and session ids per `connection_id:database`                                                                                                                    |
| `~/.cache/dbx/aiagentfolder` (default) | AI CLI subprocess cwd when `ai.disable_agent_workdir` is false and `agent_workdir` is empty; configurable                                                                        |

## Layout

Each pane’s **top border** shows its name and focus key: `[e] Explorer`, `[q] Query Editor`, `[r] Results`, and **`[a] AI Assistant`** when the AI column is visible. The AI column is hidden by default; press **`a`** (global) to show it and focus, or open the palette (**space**) and press **`a`** to toggle visibility without changing focus first. The query editor border also shows the **active connection name** (or id) and **database**, e.g. `· Local PG / myapp`, or `—` when nothing is selected. Inside the query pane, the **top row** is a tab bar (when no tabs are open, it shows idle / no connection).

## Keybindings

### Global
| Key      | Action                                                                                                                                                                                               |
| -------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `e`      | Focus explorer                                                                                                                                                                                       |
| `q`      | Focus editor                                                                                                                                                                                         |
| `r`      | Focus results                                                                                                                                                                                        |
| `a`      | Show the AI pane if it was hidden, then focus it. If the AI pane already has focus, `a` does **not** hide it — open the palette (**space**) and press **`a`** to **toggle** the AI column on or off. |
| `space`  | Open command palette (then press a letter: e.g. **`n`** add connection with explorer focused, **`a`** toggle AI pane from explorer / editor / results / AI)                                          |
| `?`      | Toggle help (fixed-size popup; `j`/`k`, `g`/`G`, PgUp/PgDn scroll; `?`/`esc`/`q` close)                                                                                                              |
| `ctrl+c` | Quit                                                                                                                                                                                                 |

### Explorer
| Key           | Action                                                                                                                                                            |
| ------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `j` / `k`     | Navigate                                                                                                                                                          |
| `enter` / `l` | Expand/collapse (connections, databases, tables)                                                                                                                  |
| `h`           | Collapse current branch (from child -> parent)                                                                                                                    |
| `s`           | Append quick `SELECT * … LIMIT/TOP 100` at end of editor (blank line before it), run it; focus stays here (`r` for results). For **dbf**, browses the first 100 rows (typed SQL is not supported yet) |
| `v`           | Open popup with recreate DDL for the focused table or view (`y` copy, scroll keys, `esc` close; MySQL: `SHOW CREATE`, Postgres/SQLite/MSSQL: assembled DDL)       |
| `V`           | **Bulk export** all table and view DDLs for the selected database into a single `.sql` file in the current folder; runs in the background with progress indicator |
| `f`           | Set filter for tables. Set it empty to see all tables                                                                                                             |
| `g` / `G`     | First / last item                                                                                                                                                 |

### Editor (Normal mode)
| Key                             | Action                                                                                                                                                                                                            |
| ------------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `tab`                           | Next query tab (explorer selection follows)                                                                                                                                                                       |
| `shift+tab`                     | Previous query tab                                                                                                                                                                                                |
| `i` / `o`                       | Enter insert mode                                                                                                                                                                                                 |
| `enter`                         | Execute query under cursor. If the block is **only** multiple `DELETE` and/or `UPDATE` statements separated by `;`, they run **one after another**; the results grid shows `#` and `rows_affected` per statement. |
| `u`                             | Undo last edit (per tab; up to 200 steps). One undo step covers a whole insert session (from `i`/`a`/… until `esc`), plus normal-mode edits                                                                       |
| `ctrl+r`                        | Redo (normal mode only; see insert mode for run-query)                                                                                                                                                            |
| `ctrl+g`                        | Edit the current tab in an external editor (uses `$EDITOR`, `$VISUAL`, or defaults to `nano`)                                                                                                                    |
| `ctrl+p` / `ctrl+n`             | Browse history (replace buffer)                                                                                                                                                                                   |
| `backspace`                     | Open **history popup** — filter and pick a query to append (see **History** below)                                                                                                                                |
| `dd`                            | Delete line                                                                                                                                                                                                       |
| `dq`                            | Delete query                                                                                                                                                                                                      |
| `dw`                            | Delete current word                                                                                                                                                                                               |
| `d$`                            | Delete to end of line                                                                                                                                                                                             |
| `d0`                            | Delete to start of line                                                                                                                                                                                           |
| `yy`                            | Yank/copy line                                                                                                                                                                                                    |
| `yq`                            | Yank/copy query                                                                                                                                                                                                   |
| `yw`                            | Yank/copy current word                                                                                                                                                                                            |
| `y$`                            | Yank/copy to end of line                                                                                                                                                                                          |
| `y0`                            | Yank/copy to start of line                                                                                                                                                                                        |
| `p` / `ctrl+v` / `ctrl+shift+v` | Paste clipboard contents after current query                                                                                                                                                                      |
| `cc`                            | Clean prefix (numbers,                                                                                                                                                                                            | ) from line  |
| `cq`                            | Clean prefix (numbers,                                                                                                                                                                                            | ) from query |
| `gg` / `G`                      | Go to top / bottom                                                                                                                                                                                                |
| `J` / `K`                       | Jump to next / previous query block (queries separated by blank lines)                                                                                                                                            |
| `h/j/k/l`                       | Move cursor                                                                                                                                                                                                       |
| `w` / `b`                       | Word forward / backward                                                                                                                                                                                           |

### Editor (Insert mode)
| Key                       | Action                                                                                                                                        |
| ------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------- |
| `esc`                     | Return to normal mode                                                                                                                         |
| `←` `→` `↑` `↓`           | Move cursor (arrows)                                                                                                                          |
| `tab`                     | Open autocomplete from context (no need to type first) / accept selected suggestion; suggestions also appear as you type an identifier prefix |
| `ctrl+n` / `ctrl+p`       | Next / previous suggestion (when autocomplete is open)                                                                                        |
| `ctrl+enter`              | Execute query                                                                                                                                 |
| `ctrl+r`                  | Execute query                                                                                                                                 |
| `ctrl+v` / `ctrl+shift+v` | Paste clipboard contents at cursor                                                                                                            |
| `ctrl+g`                  | Edit the current tab in an external editor (uses `$EDITOR`, `$VISUAL`, or defaults to `nano`)                                                 |

### Results
| Key             | Action                                                                                                                                                                                                                                                                                                                                                                                                         |
| --------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `j` / `k`       | Navigate rows                                                                                                                                                                                                                                                                                                                                                                                                  |
| `h` / `l`       | Navigate columns                                                                                                                                                                                                                                                                                                                                                                                               |
| `g` / `G`       | First / last row                                                                                                                                                                                                                                                                                                                                                                                               |
| `PgDn` / `PgUp` | Page down / up                                                                                                                                                                                                                                                                                                                                                                                                 |
| `C-d` / `C-u`   | Scroll down / up by half page                                                                                                                                                                                                                                                                                                                                                                                  |
| `s`             | Toggle **mark** on the current row (highlighted); use for multi-row delete/insert drafts                                                                                                                                                                                                                                                                                                                       |
| `S`             | Start **band select**: current row is marked; move with `j`/`k`/`g`/`G` to extend/shrink the marked range (all rows from anchor through cursor, inclusive)                                                                                                                                                                                                                                                     |
| `d`             | Append **DELETE** draft(s) to the query editor for all marked rows, or for the cursor row if none marked. Requires the last result from a **simple** `SELECT` of **one** base table (no `WITH`, `JOIN`, subquery in `FROM`). The `WHERE` clause uses the table’s **primary key columns** when they appear in the result; otherwise it falls back to matching **all** visible columns. Review before executing. |
| `i`             | Append **INSERT** draft(s) for the same row selection as `d`: one `INSERT INTO … (columns…) VALUES (…)` per row, with literals quoted for the connection’s driver. Same **simple** single-table `SELECT` requirement as `d`. Review before executing.                                                                                                                                                          |
| `u`             | **Update cell** — opens an input popup pre-filled with the current cell value. Enter a new value and press `Enter` to append an `UPDATE` statement to the query editor (`Esc` to cancel). Uses PK columns in the `WHERE` clause when possible. Multiple updates are appended without blank line separation so batch execution treats them together.                                                            |
| `esc`           | Clear marks / exit band mode                                                                                                                                                                                                                                                                                                                                                                                   |
| `v`             | **Full cell** popup — `y` copy; `f` pretty-print valid JSON (press again for raw); while JSON mode is on, each cell you move to with `h`/`l`/`j`/`k` is pretty-printed when valid; `h`/`l` or `←`/`→` adjacent column; `j`/`k` or `↑`/`↓` adjacent row; long lines wrap to the popup width; `PgDn`/`PgUp`/`C-d`/`C-u`, `J`/`K`, and `g`/`G` scroll when content exceeds the viewport; `esc` close                      |

The **active cell** uses a stronger highlight than the rest of the cursor row.

### AI Assistant

This pane is **experimental**: behavior, CLI integration, and UX may change or break as it is tried out; it is not treated as a stable product surface yet.

Shown as a **right column** when visible; width is `layout.ai_pane_width_pct` in `config.json`. Chats are **per** `connection:database` (same key as query tabs). The bottom **status row** in the pane summarizes mode, scroll %, and optional history size warning.

By default, dbx sets the configured AI CLI’s **process working directory** to an isolated folder under the cache (see **`disable_agent_workdir`** / **`agent_workdir`** above), not the directory you launched dbx from. Many CLI AI apps keep on-disk session or index state relative to that directory. If you set **`disable_agent_workdir`** to **`true`**, the AI CLI inherits dbx’s cwd again; in that mode, to have the tool **resume** the same internal session that lines up with dbx’s persisted chat id in `~/.cache/dbx/ai_sessions.json`, run dbx from the **same working directory** whenever you use a given connection/database. If you switch launch folders with isolation disabled, the CLI may not honor the stored session id and can behave like a new session internally.

To prevent operating system "argument list too long" errors (which can easily occur when sending large database schemas or results), dbx writes the full outbound prompt to a temporary file (e.g. `dbx-ai-prompt-*.txt`) in the AI agent's working directory. It then passes an instruction to the AI CLI pointing to this file path (e.g., `"In file /path/to/dbx-ai-prompt-*.txt there are instructions to do with needed informations."`). These files are kept in the working directory for history and debugging purposes. Profiles with **`prompt_via_stdin`** (such as `claude`) pipe the prompt instead and create no file.

| Mode / keys          | Action                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                           |
| -------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| **Normal** (default) | Transcript area: **block cursor** (reversed cell) on the current line/column — move with `h`/`j`/`k`/`l` or arrows; page keys (`f`/`b`, PgUp/PgDn, `d`/`u`, space) and the **mouse wheel** scroll the view and keep the cursor oriented. Long lines scroll horizontally with the cursor.                                                                                                                                                                                                                                                                                                                         |
| `J` / `K`            | Jump to the **next** / **previous** fenced `sql` block (same idea as **J**/**K** between query blocks in the editor).                                                                                                                                                                                                                                                                                                                                                                                                                                                                                            |
| `i`                  | **Insert** — type in the prompt area; `enter` sends (when not loading); `alt+enter` inserts a newline in the prompt.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                             |
| `esc`                | Insert → Normal (blur prompt).                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                   |
| `enter` (Normal)     | Copy the fenced `sql` block **on the cursor line** (or the nearest block) to the **query editor**.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                               |
| `@` (Insert)         | Open table picker (schema tables; filter by typing).                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                             |
| `#` (Insert)         | Open column picker for the current database.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                     |
| `/clear` (Insert)    | **Whole prompt line only** (case-insensitive): clear the transcript and start a new CLI chat session.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                            |
| `/results` (Insert)  | **Line must start with** `/results` (case-insensitive), then optional text. Sends your question with the **results pane** context: the last **successful** query’s SQL plus the current grid as tab-separated rows (after any `@` DDL blocks). If you send **`/results` alone**, the default question is *Summarize this result set.* Requires a finished, successful query with stored SQL — if not (loading, error, or empty), dbx shows a status message and **does not** call the AI; your prompt text is restored. Size of the query+rows block is capped by **`max_results_context_kb`** in `config.json` (defaults to unlimited). |

While the prompt field is active (Insert or an `@`/`#` menu), global `e`/`q`/`r`/`a` shortcuts are suppressed until you `esc` the overlay or leave Insert.

### Command Palette (space)

Press **space** to open the palette, then the **second** key (e.g. **space** then **a** toggles the AI pane from explorer, editor, results, or AI). **Add connection** is **`n`** (explorer palette only), not `a`.

| Panel    | Commands                                                                                                              |
| -------- | --------------------------------------------------------------------------------------------------------------------- |
| Explorer | `n` add connection, `e` edit, `d` delete, `v` show DDL, `V` export all DDLs, `R` refresh, `t` toggle explorer, `a` toggle AI pane, `f` fullscreen        |
| Editor   | `x` execute, `e` explain, `c` clear, `n` new tab, `r` rename tab, `D` close tab (confirm), `g` edit in external editor, `t` toggle explorer, `a` toggle AI pane, `f` fullscreen |
| Results  | `y` copy cell, `Y` copy row, `c` copy all rows (headers), `e` export CSV, `j` export JSON, `t` toggle explorer, `a` toggle AI pane, `f` fullscreen |
| AI       | `t` toggle explorer, `a` toggle AI pane, `f` fullscreen                                                               |

## History

Query history is saved per connection/database to `~/.cache/dbx/history.json`. To use it:

1. **Select a database** in the explorer (expand a connection, then select a database). History is loaded when you select a database.
2. **Execute a query** — it is saved to history for that connection/database.
3. **Browse history** with `ctrl+p` (older) and `ctrl+n` (newer) in the editor — works in both Normal and Insert mode (replaces the buffer).
4. **History popup** (normal mode only): `backspace` opens a centered list of past queries.
   - **Filter**: type to narrow the list — substring match, case-insensitive. 
   - **Move**: `↑` / `↓` .
   - **Insert**: `enter` appends the selected query at the end of the editor buffer.
   - **Close**: `esc`, or `backspace` when the filter is empty (otherwise `backspace` deletes the last filter character).
   - **Delete from history**: `ctrl+d` opens a confirmation for the highlighted entry. 

## License

Dbx is licensed under the MIT License. See [LICENSE](LICENSE) for details.

## Thanks For Visiting

Hope you liked it. Wanna **[buy Me a coffee](https://www.buymeacoffee.com/nospor)**?

