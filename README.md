# beam

Make a remote machine feel local. Run `beam` on the local machine, and it works with any host you can reach over SSH.

- **Clipboard images**: paste a screenshot into a remote session.
- **Port forwarding**: open remote ports on `localhost`.
- **Auto forwarding**: forward remote ports as soon as they open.

```
beam clip myhost                 # send the clipboard image to the host
beam fwd myhost 5173 8080:3000   # forward ports until Ctrl+C
beam watch myhost                # forward remote ports as they open
```

`beam` calls the `ssh` binary, so it uses your `~/.ssh/config`, keys, and agent.

## Commands

### clip

Uploads the clipboard image to `/tmp/beam-<id>.png` on the host, puts that path in the local clipboard, and opens the image locally.

- `--no-open`: do not open the image locally.

### fwd

Forwards each port to `localhost` until Ctrl+C. Use `local:remote` to map a different local port.

### watch

Polls the host and forwards each new listening port to the same local port. It stops a forward when the port closes, and skips a port that is already in use locally.

- `--interval`: how often to poll (default `2s`).
- `--min-port`: ignore ports below this number (default `1024`).

## Install

```
make install    # to ~/.local/bin
```

Clipboard tools:

- macOS: `brew install pngpaste`
- Linux X11: `xclip`
- Linux Wayland: `wl-clipboard`

The remote host needs only `sshd` and `ss`.
