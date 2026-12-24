---
name: urca-orchestration
description: >-
  Work together with other coding agents installed on this Mac (Claude, Codex,
  Pi, OMP, Hermes, OpenCode) through the `urca` command. Use when the user asks
  another agent to investigate, review, compare or give a second opinion, for
  example "ask Codex to investigate and Pi to review", or when the user wants an
  agent to run by itself at set times, such as every morning. Inside an Urca session
  (URCA_SESSION is set) use this instead of Orca's `orchestration` skill.
---

# Working with other agents through Urca

You are the coordinator. Other agents are workers: each gets one task, reads the
project, and sends back a written answer.

```sh
urca delegate                                  # list the agents you can use
urca delegate codex "Investigate the failing test"   # prints a job id at once
urca result --wait 90s codex-1a2b3c4d          # running, completed or failed, plus output
```

## Steps

1. Split the request into clear, separate tasks. Say in one line that you are the
   coordinator and who does what.
2. Start every independent task with `urca delegate` before you wait for any
   result. Run it from the project folder.
3. Write each task so that it stands alone. The worker cannot see this
   conversation: name the files, the question and the form of answer you want.
4. Collect every job with `urca result --wait 90s <job-id>`. If it still says
   `running`, call it again.
5. Report failures as failures, with the reason. Never fill in an answer for a
   worker that did not give one.
6. Where workers disagree, check the code yourself and say which is right.
7. Reply in this conversation.

## Running an agent at set times

`urca schedule help` shows how to add, list, change and remove schedules. Each run
opens a normal session that starts on the message, so write the message like a task:
it has to stand alone. Add or change a schedule only when the user asks for it, and
tell them when it runs, which agent it starts and in which project.

## Rules

- Workers inspect and report. Only you edit files in this checkout, and you
  verify your changes yourself.
- Workers must not delegate. If `URCA_WORKER` is set, you are a worker: do the
  task yourself and answer.
- Workers cannot run commands that need approval, so run tests yourself and put
  the output in the task if a worker needs it.
- Claude, Codex, Pi and OMP workers are read-only through their own settings.
  OpenCode workers run in a sandbox that blocks writes to the project. Hermes
  workers are only *asked* not to write, so run `git status` after a Hermes job
  and tell the user that its read-only mode is not enforced.
- Keep normal permission prompts. Never add flags that skip them.
- If your own shell is sandboxed (Codex is), ask to run `urca` outside the
  sandbox, because workers need the network and their own login.
