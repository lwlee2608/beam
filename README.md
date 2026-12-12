# beam

Make a remote machine feel local. Run `beam` on your local machine (macOS or Linux) and point it at any SSH host.

- **Clipboard images**: paste a screenshot into a remote session.
- **Port forwarding**: open remote ports on `localhost`.
- **Auto forwarding**: forward remote ports as soon as they open.

```
beam clip <host>                 # send the clipboard image to the host
beam fwd <host> 5173 8080:3000   # forward ports until Ctrl+C
beam watch <host>                # forward remote ports as they open
```

`<host>` is anything `ssh` accepts, such as `devbox` or `user@10.0.0.5`. `beam` calls the `ssh` binary, so it uses your `~/.ssh/config`. It does not prompt for passwords, so set up key or agent login first.

## Why

When you code on a remote machine over SSH, two things break:

- **Screenshots do not reach the terminal.** A coding agent in a remote terminal cannot read your local clipboard. `beam clip` uploads the screenshot and puts its remote path in your clipboard, so you paste it straight into the agent.
- **Remote dev servers are not on `localhost`.** Your local browser cannot reach them. `beam fwd` and `beam watch` fix that.

## Commands

### clip

Uploads the clipboard image to `/tmp/beam-<timestamp>.png` on the host, puts that path in the local clipboard, and opens the image locally so you can check what you sent.

- `--no-open`: do not open the image locally.

### fwd

`beam fwd <host> <port|local:remote>...` forwards each port to `localhost`. Use `local:remote` to map a different local port.

### watch

Polls the host and forwards each new TCP port to the same local port. It skips ports that listen on a specific IP instead of loopback or all interfaces, and ports already in use locally, and stops a forward when the port closes.

- `--interval`: how often to poll (default `2s`).
- `--min-port`: ignore ports below this number (default `1024`).

`fwd` and `watch` exit if the SSH connection drops. They do not reconnect.

## Install

Needs Go and `make`. Make sure `~/.local/bin` is on your `PATH`.

```
make install    # to ~/.local/bin
```

`clip` needs a clipboard tool on the local machine:

- macOS: `brew install pngpaste`
- Linux X11: `sudo apt install xclip`
- Linux Wayland: `sudo apt install wl-clipboard`

The remote host needs `sshd`, a POSIX shell, and a writable `/tmp`. `watch` also needs `ss` (iproute2) on Linux, or `netstat` on macOS.
