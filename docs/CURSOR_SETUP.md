# Cursor MCP setup guide

This doc covers **step-by-step setup** (build, configure, verify) and **config reference** (fields, environment variables).  
Config example: [cursor-mcp-config.json.example](cursor-mcp-config.json.example)

**Traditional Chinese:** [CURSOR_SETUP.zh-TW.md](CURSOR_SETUP.zh-TW.md)

---

## Prerequisites

- Built `outline-mcp-server` executable
- Outline API token
- Cursor editor

---

## 1. Step-by-step setup

### Step 1: Build the executable

```bash
# Option 1: go build
go build -o outline-mcp-server ./cmd/server

# Option 2: Makefile
make build
```

The executable will be in the project root or `bin/`.

### Step 2: Get the absolute path

**macOS/Linux:**
```bash
pwd
# e.g. /Users/yourname/outline-mcp-server/outline-mcp-server
# Or move to PATH (recommended): sudo mv outline-mcp-server /usr/local/bin/
```

**Windows:**
```powershell
pwd
# e.g. C:\Users\yourname\outline-mcp-server\outline-mcp-server.exe
```

### Step 3: Configure Cursor

1. **Open Cursor settings:** `Cmd/Ctrl + ,` or menu **Cursor** → **Settings**
2. **Find MCP settings:** Search for "MCP" or "Model Context Protocol", or edit the MCP config file directly
3. **Add config:** Add the following to your MCP config (template: [cursor-mcp-config.json.example](cursor-mcp-config.json.example))

```json
{
  "mcpServers": {
    "outline": {
      "command": "/absolute/path/to/outline-mcp-server",
      "env": {
        "OUTLINE_BASE_URL": "https://app.getoutline.com",
        "OUTLINE_API_KEY": "your-api-token-here",
        "LOG_LEVEL": "info"
      }
    }
  }
}
```

**You must change:**
- `command` → **Absolute path** to the executable on your machine
- `OUTLINE_API_KEY` → Your Outline API token
- For self-hosted: `OUTLINE_BASE_URL` → Your instance URL

**Path examples:**
- macOS: `/Users/yourname/outline-mcp-server/outline-mcp-server` or `/usr/local/bin/outline-mcp-server`
- Linux: `/home/yourname/outline-mcp-server/outline-mcp-server` or `/usr/local/bin/outline-mcp-server`
- Windows: `C:\\Users\\yourname\\outline-mcp-server\\outline-mcp-server.exe`

### Step 4: Restart Cursor

You **must restart Cursor** after changing the config for the MCP server to load.

### Step 5: Verify

1. In Cursor, check MCP connection status; you should see "outline" connected
2. Ask the AI to use Outline, e.g. “Search in Outline for 'API'”
3. If something fails, set `LOG_LEVEL=debug` and check logs

---

## 2. Config reference

### Config file location

| Platform | Path (may vary by Cursor version) |
|----------|-----------------------------------|
| macOS | `~/Library/Application Support/Cursor/User/globalStorage/cursor-mcp/mcp.json` or Settings → MCP |
| Windows | `%APPDATA%\Cursor\User\globalStorage\cursor-mcp\mcp.json` |

### Config structure

**Top-level `mcpServers`:** Keys are server names (e.g. `"outline"`), values are that server’s config.

**Per-server config:**

| Field | Type | Required | Description |
|-------|------|:--------:|-------------|
| `command` | string | ✓ | **Absolute path** to the executable (no relative paths) |
| `env` | object | | Environment variables; see table below |

**Environment variables `env`:**

| Variable | Required | Default | Description |
|----------|:--------:|--------|-------------|
| `OUTLINE_BASE_URL` | Yes if self-hosted | `https://app.getoutline.com` | Outline instance URL; omit for cloud |
| `OUTLINE_API_KEY` | ✓ | — | Outline API token (Outline → Settings → API Tokens) |
| `LOG_LEVEL` | | `info` | `debug` / `info` / `warn` / `error` |

**What to set:**

| Item | Action |
|------|--------|
| command | Absolute path to `outline-mcp-server` on your machine |
| OUTLINE_API_KEY | Your Outline API token (do not leave the example value) |
| OUTLINE_BASE_URL | Omit for cloud; for self-hosted, set your instance URL |

### Running with other MCP servers

You can define multiple MCP servers in the same `mcpServers` object with different keys:

```json
{
  "mcpServers": {
    "outline": {
      "command": "/path/to/outline-mcp-server",
      "env": { "OUTLINE_API_KEY": "…", "LOG_LEVEL": "info" }
    },
    "other": {
      "command": "/path/to/other-server",
      "env": {}
    }
  }
}
```

---

## 3. FAQ

**MCP server won’t start**
- Use an **absolute path** for `command`; ensure the executable is runnable: `chmod +x outline-mcp-server`

**Authentication failed**
- Check `OUTLINE_API_KEY`; for self-hosted, confirm `OUTLINE_BASE_URL` points to your instance

**Executable not found**
- Use `pwd` to get the absolute path, or put the binary in a fixed location (e.g. `/usr/local/bin/`)

**No effect after changing config**
- Fully restart Cursor (close all windows and reopen); check that the JSON is valid

---

## 4. Advanced

**Custom log level:** Set `"LOG_LEVEL": "debug"` in `env` for verbose logs.

**Multiple Outline instances:** Use different keys, e.g. `outline-production`, `outline-staging`:

```json
{
  "mcpServers": {
    "outline-production": {
      "command": "/path/to/outline-mcp-server",
      "env": {
        "OUTLINE_BASE_URL": "https://app.getoutline.com",
        "OUTLINE_API_KEY": "production-token"
      }
    },
    "outline-staging": {
      "command": "/path/to/outline-mcp-server",
      "env": {
        "OUTLINE_BASE_URL": "https://staging.getoutline.com",
        "OUTLINE_API_KEY": "staging-token"
      }
    }
  }
}
```

---

## See also

- [Config example](cursor-mcp-config.json.example)
- [Deployment](../DEPLOYMENT.md)
- [Project overview and MCP tools](../README.md)
