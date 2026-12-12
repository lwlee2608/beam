# beam

Send clipboard images and forward ports to a remote host over SSH. Run it on the local machine.

```
beam clip myhost             # send clipboard image, put remote path in clipboard, open it locally (--no-open to skip)
beam fwd myhost 5173 8080:3000   # forward ports until Ctrl+C
beam watch myhost            # forward every remote port >= 1024 as it opens
```

`beam` calls the `ssh` binary, so it uses your `~/.ssh/config`, keys, and agent.

## Install

```
make install    # to ~/.local/bin
```

Clipboard tools:

- macOS: `brew install pngpaste`
- Linux X11: `xclip`
- Linux Wayland: `wl-clipboard`

The remote host needs only `sshd` and `ss`.
