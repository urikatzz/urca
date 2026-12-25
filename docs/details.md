# Urca in detail

## Sessions and tabs

Tap a project, then pick an agent, or Terminal for a plain shell. The project you last
started something in comes first. Sessions are listed under their project. Write in the
box and tap Send. On a touch screen, the keys above the box go straight to the agent; on
a Mac, click the terminal and use the keyboard. Closing the app leaves the agent running, and opening
the session again shows it as it is now. **×** on the open tab ends the agent.

On a wide screen, drag a tab into the terminal area to split it. The highlight shows
where the session will go: left, right, top or bottom, up to two by two. Sessions in the
project list can be dragged too, also from another project. Each
session is a tab in one pane only. To close a pane, drag its tabs onto the tabs of
another pane; the sessions keep running.
Drag a border to resize the panes, the project list or the side
panel; double-click it to go back to the normal size. The buttons at the top of the list
and of the panel hide them. This is remembered on each device.
For Urca on the Mac itself, run `urca link --local` and open the link; in
Chrome it can be installed as an app.

The same session can be open on the phone and the Mac. It takes the size of the one you
used last. On a phone, tapping the terminal opens the keyboard for the message box.
Press and hold the terminal to select and copy its text.

Every session of a project is a tab above the terminal. A tab shows what the agent
says it is working on, or the first message you sent it. The spinner means that the
agent printed something in the last two seconds, which all of them do while they work.

## Files, changes and checks

The side panel shows the folder, or worktree, of the session in use. On a phone, open it
with the button at the end of the tabs.

- **Explorer** (⌘⇧E) lists, searches and shows files. It cannot change them.
- **Source Control** (⌘⇧G) shows the changed files and their differences, and can stage,
  commit, pull and push. It cannot throw changes away, pull when that needs a merge, or
  force a push. The numbers on Pull and Push count from the last time git contacted the
  remote. To have the agent fix something, open a changed file, point at a line and
  click **+**. **Send now** gives the comment to the agent at once; **Add** keeps it, so
  that comments on several lines and files can go together. They go to the session in
  use, as a message with the file, the line number and the code.
- **Checks** shows the branch's pull request and its checks, or those of the last commit
  when there is no pull request. It needs GitHub's own program: `brew install gh`, then
  `gh auth login`. Urca asks it every 30 seconds, only while this tab is on screen, and
  turns off its usage reports.

## Worktrees

Agents in the same folder can overwrite each other's work. Choose **Work in: New
worktree** to give one a copy of its own, in `~/urca/worktrees/<project>/<name>` on a
new branch `urca/<name>`.

- It starts at the last commit. Uncommitted changes and files that git ignores, such as
  `.env` or `node_modules`, are not in it.
- Bring the work back like any branch: ask an agent in the project folder to
  *"merge the branch urca/claude-1"*.
- Stopping an agent keeps its worktree. To delete one, choose it under **Work in**.
  Urca refuses while a session uses it or something is not committed, and keeps the
  branch if it has commits that are not merged.

## Project context

Tap a project, then **Project context**, to write down what every agent in it
should know: instructions, and reference files of up to 30 MB each. It works like the
projects of Claude. Each agent you start there gets it, also in a worktree and on a schedule.

- The instructions are saved while you type and are given to the agent in full, up to 20,000
  bytes. Of the files it only gets the names, and it opens those it needs.
- Agents that are already running keep what they started with.
- It is kept in `~/.config/urca/context`, not in the project, so it is not in git, and agents
  that you start without Urca do not get it. They still read the project's own `CLAUDE.md` or
  `AGENTS.md`, and so do those in Urca. A project that you rename or move starts without
  context.
- The agent sends it to its AI provider, like the rest of the conversation.
- Workers that an agent asks for help do not get it. The agent writes their task and can pass
  on what matters.
- It works with Claude, Codex, Pi, OMP, Hermes and OpenCode. OMP asks before it opens a file,
  as it does for every file.

## Schedules

Tap **Schedules** above the projects to let an agent start by itself: write what it should
do, then choose the agent, the project and the days and time, every hour, or a cron rule.
Each run opens a normal session, in the project folder or a new worktree. **Run now** starts
one at once, also while the schedule is paused. You can also choose the model and how hard
it thinks; without that, the agent's own settings hold.

```sh
urca schedule                 # the list, with the next and the last run
urca schedule add --agent claude --when "weekdays 09:00" "Review yesterday's commits"
urca schedule help            # models, editing, pausing, worktrees and other times
```

Agents can use the command too, so you can ask one: *"do this every Monday at 9"*. What they
add shows up in the list.

- The agent keeps its own permission settings, so a run can stop to ask you something. In a
  folder it does not know yet, it first asks whether to trust it: open it there once by hand.
- Urca must be running and the Mac awake. A run that was missed starts once as soon as
  possible, unless it is more than 12 hours late.
- Sessions stay open until you close them. A run is skipped while an earlier one of the same
  schedule is working, or while five of them are open. The schedule says so.
- Times are in the Mac's time zone. After changing that, run `urca autostart on` again.
- The app lists the models that the agent itself reports, and the efforts of the chosen one.
  Urca asks at most every five minutes, in your home folder, and calls no model. For Hermes
  it reads the list that `hermes model` keeps, for the provider in use.
- With the command, write the model as the agent names it, such as `opus` for Claude. It is
  not checked: with a wrong name the agent says so in the session, or uses its default.
- Terminal, and agents that Urca does not know how to start on a message, cannot be
  scheduled.

## Command suggestions

Type `/` in the message box to see the agent's commands, then tap one. On a Mac, use the arrow keys and Tab or Enter; Esc closes the list. Commands with fixed values, such as `/effort`, go on to suggest those.

Urca asks Claude, Pi and OMP for their commands, so your own skills and commands are included. This calls no model. They are asked in your home folder, never in a project, because a project from somebody else could otherwise run code before you have said that you trust it. A project's own commands and skills come from reading its files, as do your Hermes skills and OpenCode commands. The agents' built-in commands also come from a list in `internal/commands/builtin.json`, which is the only source for Codex. An answer is kept for five minutes, and typing sends nothing to the Mac.

## Pictures and files

Tap **+** next to the message box, choose one or more pictures, PDFs, documents, sound recordings or other files, and send them with your message. On a Mac you can also paste files or drop them on the terminal. A file can have up to 100 MB.

An agent sees a picture directly, if its model can. For any other file, Urca adds its place on the Mac to your message, and the agent opens it with its own tools. So what works depends on the agent and on the programs you have: for a sound recording, for example, most need one that turns speech into text. An agent may first ask whether it can read the file.

Large pictures are made smaller first. Photos are also saved again without their details, such as where they were taken. Other files are sent as they are, and so is a picture that your browser cannot open, such as HEIC in Chrome.

Urca keeps the files in `~/.local/state/urca/pictures`. Whenever you add one, those older than seven days are deleted. What the agent reads goes to its AI provider, like the rest of your message.

## Plan limits

The panel above the projects shows how much of your Claude and Codex plans is used, and when each limit resets. Urca asks the installed `claude` and `codex` programs, at most every two minutes and only while the panel is on screen. They use their own login, which Urca does not read, and no model is called. Agents that you use with an API key have no such limits.

## Agents that work together

Ask any agent for help from another: *"Ask Codex to investigate the failing test
and Pi to review its coverage. Compare their findings and propose a fix."*

```sh
urca delegate                                   # which agents can be workers
urca delegate codex "Investigate the failing test"   # prints a job id
urca result --wait 90s codex-1a2b3c4d
```

| Agent | As a worker | What stops it from writing |
| --- | --- | --- |
| Claude Code, Codex, Pi, OMP | yes | its own read-only settings |
| OpenCode | yes | macOS sandbox around the project |
| Hermes | yes | **only the instruction not to** |
| Gemini, Cursor, Copilot, Amp, Grok, Goose, Droid, Qwen, Crush, Aider, Kimi | no, by hand only | |

Hermes passes file work to its own background server, so nothing Urca can set
holds it back. Agents in the last row appear once they are installed. Their
background modes have not been checked, so Urca does not use them as workers.

The app lists only agents whose command is on your `PATH`, and looks again at every
refresh. The login service reads the `PATH` of a new login shell each time it starts. If an
installer added a new folder to it, run `urca autostart on` or log in again. With a changed
`PATH` that command ends the server's process, which affects open sessions as described
under [Updating](#updating).

## Projects

**Add project** opens the Mac's own window to choose a folder or make a new one. It is
only there when you use Urca on the Mac, not on the phone. In a terminal:

```sh
cd ~/some/project && urca add     # or: urca add ~/some/project
urca remove ~/some/project        # only takes it off the list
```

The app shows the change within a few seconds.

## Config

`~/.config/urca/config.json`. Run `urca autostart on` again after changing anything other
than `projects`. An entry in `projects` ending in `/*` means every folder inside. Add an agent like this; the
`worker`, `firstMessage`, `model`, `models`, `effort` and `context` parts are optional, and using a built-in id replaces that agent:

```json
{
  "owner": "you@example.com",
  "publicOrigin": "https://your-mac.your-tailnet.ts.net",
  "projects": ["~/Documents/GitHub/*"],
  "harnesses": [
    {
      "id": "mytool",
      "name": "My Tool",
      "command": "mytool",
      "args": [],
      "firstMessage": ["--", "{}"],
      "model": ["--model", "{}"],
      "models": ["small", "large"],
      "effort": { "args": ["--effort", "{}"], "levels": ["low", "high"] },
      "context": { "args": ["--system", "{}"] },
      "worker": { "args": ["run", "-"], "prompt": "stdin", "readOnly": "sandbox" }
    }
  ]
}
```

`prompt` is `stdin` or `argument`. `readOnly` is `native` (the arguments already
make it read-only), `sandbox` or `instruction`. `firstMessage` holds the arguments that start
the agent on a message, with `{}` in its place; without it the agent cannot be scheduled.
`model` and `effort` do the same for what a schedule can choose, and `models` are the names to
choose from in the app. `context` is how the agent
is given the project context: `args`, or variables as `"env": ["NAME={}"]`. `{}` is the text,
`{json}` the text as a JSON string, `{file}` a file with the text and `{folder}` the folder with
the reference files. Arguments in `files` can let the agent read that folder without asking.

## Signing

macOS ties a permission, such as access to Documents, to the exact program, so each new
build has to ask again. If you have an Apple Development certificate, put its name or
hash from `security find-identity -v -p codesigning` in a file `local.mk`. Then `make
install` signs urca and macOS recognises later builds:

```make
SIGN_IDENTITY = Apple Development: you@example.com (ABCDE12345)
```

## Updating

```sh
git pull && make install && urca autostart on
```

`urca autostart on` switches the running server to the new version without ending its
process. That matters: macOS lets sessions into folders such as Documents because of the
process that started them. If you end it, with `urca autostart off` for example, sessions
that are still open lose that access. Close them all and start new ones to get it back.

## How it works

```
phone ── Tailscale ── urca serve (127.0.0.1) ── tmux ── claude, codex, pi …
                                                          └─ urca delegate ── worker
```

- **Sessions** live in a private tmux server, so they survive the phone, the
  browser and a restart of `urca serve`. They do not survive a restart of the Mac.
- **Speed.** The message box is an ordinary phone text field, so typing sends
  nothing. Agents are started in their inline mode, so the phone holds the history
  and scrolls by itself. OpenCode has no such mode: there each scroll goes to the
  Mac. The phone keyboard covers the terminal without resizing it, because a
  resize makes the agent redraw everything.
- **Access.** Whoever gets in controls a terminal, so three checks apply to every
  request: a known address, the owner's Tailscale login (set by Tailscale Serve,
  which removes forged copies), and a cookie that needs the access key. Requests
  that change something must also come from Urca's own page.
- **Workers** run for at most 30 minutes and cannot start workers. Their prompt,
  output and exit code are kept in `~/.local/state/urca/jobs/`, readable only by you.
- **Schedules** are kept in `~/.local/state/urca/schedules.json`. `urca serve` looks every
  five seconds whether one is due.
- The access key is in `~/.config/urca/key`. Delete it and restart to sign out
  every device.

| Folder | Holds |
| --- | --- |
| `cmd/urca` | the commands |
| `internal/session`, `internal/job`, `internal/schedule`, `internal/harness` | the rules |
| `internal/tmux`, `internal/git`, `internal/worktree`, `internal/source`, `internal/files`, `internal/checks`, `internal/server`, `internal/autostart`, `internal/config`, `internal/folders`, `internal/env` | tmux, git, worktrees, changes, files, GitHub checks, HTTP, login service, settings, choosing folders, environment |
| `web` | the phone and desktop page |
| `skills/orchestration` | what the agents are told |

`make test` runs the tests. The tmux tests use a tmux server of their own.
