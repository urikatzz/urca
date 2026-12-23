# Urca

Run the coding agents on your Mac from your phone.

Urca opens Claude Code, Codex, Pi, OMP, Hermes, OpenCode or a plain terminal in any of
your projects. Switch between agents with tabs, give each one its own git worktree, and
close the app whenever you like: they keep working.

<img src="docs/diagram.svg" width="100%" alt="Your phone reaches Urca on your Mac through your own Tailscale network. Urca checks every request, and the agents keep running in tmux when you close the app.">

## No data collection

Urca collects nothing about you. It has no analytics, no crash reports, no account and no
update check, and it never contacts a server of ours, because there is none. Your phone
talks to your own Mac through your own [Tailscale](https://tailscale.com) network.

The agents are separate programs. They still send your prompts to their own AI providers,
under those providers' terms.

## Start

You need a Mac with [Homebrew](https://brew.sh), Tailscale on the Mac and the phone, and
at least one agent that you have already signed in to.

```sh
brew install go node tmux
git clone https://github.com/urikatzz/urca.git && cd urca
make install              # puts urca in ~/.local/bin, which must be on your PATH
urca init                 # only your own Tailscale login gets in
urca autostart on         # runs Urca now and at every login
tailscale serve --bg --https=443 http://127.0.0.1:8080
urca link                 # shows a code to scan with the phone
```

If `urca init` cannot tell your login, add it: `urca init --owner you@example.com`.

Scan the code, then choose **Add to Home screen** in the browser menu.

On the Mac itself, run `urca link --local` and open the link. Choose **Add project** there
and pick a folder. Then tap **+** next to it, on the Mac or the phone, to start an agent.

If macOS asks whether `urca` may open your Documents folder, allow it. Until then,
sessions in projects stored there stay blank. It asks again after each update,
unless you [sign your build](docs/details.md#signing).

**Keep the link private.** Whoever has it and your Tailscale login controls a terminal on
your Mac. Never use `tailscale funnel` for Urca: that would put it on the public internet.

**Lost your phone?** Remove it in Tailscale, then make a new key, which signs out every
device:

```sh
rm ~/.config/urca/key && urca link && urca autostart on
```

## Stop

```sh
urca autostart off
tailscale serve --https=443 off
```

## More

[Tabs, worktrees, agents that work together, settings and how it works](docs/details.md)

[MIT licence](LICENSE). The logos of the agents belong to their owners; Urca is not
affiliated with them.
