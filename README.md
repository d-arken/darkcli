# ⚡ DarkCLI

An SSH-accessible terminal UI served at **cli.darkm.dev**.

## Stack

- **[Wish](https://github.com/charmbracelet/wish)** — SSH server
- **[Bubble Tea](https://github.com/charmbracelet/bubbletea)** — TUI framework (v2)
- **[Lip Gloss](https://github.com/charmbracelet/lipgloss)** — Styling

## Connect

```bash
ssh cli.darkm.dev
```

## Navigation

| Key       | Action          |
|-----------|-----------------|
| ↑ / k     | Move up         |
| ↓ / j     | Move down       |
| Enter     | Select item     |
| Esc       | Go back         |
| q         | Quit            |

## Development

```bash
# Run locally (uses port 22 by default)
PORT=2222 go run .

# Connect
ssh localhost -p 2222
```

## Deployment (Coolify)

1. Point DNS `cli.darkm.dev` → VPS IP (A record)
2. In Coolify, create a Docker resource with port mapping `22:22`
3. Expose port 22 as raw TCP (not through the HTTP proxy)

> **Tip:** Add this to `~/.ssh/config` to avoid known_hosts warnings during dev:
> ```
> Host localhost
>   UserKnownHostsFile /dev/null
>   StrictHostKeyChecking no
> ```

## Environment Variables

| Var    | Default   | Description        |
|--------|-----------|--------------------|
| `HOST` | `0.0.0.0` | Bind address       |
| `PORT` | `22`      | SSH listening port  |
