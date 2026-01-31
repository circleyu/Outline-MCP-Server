# Cursor MCP 設定指南（繁體中文）

本文件含**逐步設定**（建置、配置、驗證）與**設定檔參考**（欄位、環境變數）。  
設定範例：[cursor-mcp-config.json.example](cursor-mcp-config.json.example)

**English:** [CURSOR_SETUP.md](CURSOR_SETUP.md)

---

## 前置需求

- 已建置的 `outline-mcp-server` 可執行檔
- Outline API Token
- Cursor 編輯器

---

## 一、逐步設定

### 步驟 1：建置可執行檔

```bash
# 方法 1：使用 go build
go build -o outline-mcp-server ./cmd/server

# 方法 2：使用 Makefile
make build
```

建置完成後，可執行檔會位於專案根目錄或 `bin/` 目錄中。

### 步驟 2：取得絕對路徑

**macOS/Linux：**
```bash
pwd
# 例如：/Users/yourname/outline-mcp-server/outline-mcp-server
# 或移到系統 PATH（推薦）：sudo mv outline-mcp-server /usr/local/bin/
```

**Windows：**
```powershell
pwd
# 例如：C:\Users\yourname\outline-mcp-server\outline-mcp-server.exe
```

### 步驟 3：配置 Cursor

1. **開啟 Cursor 設定**：`Cmd/Ctrl + ,` 或選單 `Cursor` → `Settings`
2. **找到 MCP 設定**：搜尋 "MCP" 或 "Model Context Protocol"，或直接編輯 MCP 設定檔
3. **加入配置**：在 MCP 設定檔中加入下列內容（範本見 [cursor-mcp-config.json.example](cursor-mcp-config.json.example)）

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

**務必修改：**
- `command` → 改為本機可執行檔的**絕對路徑**
- `OUTLINE_API_KEY` → 改為您的 Outline API Token
- 自託管時 `OUTLINE_BASE_URL` → 改為您的實例 URL

**路徑範例：**
- macOS：`/Users/yourname/outline-mcp-server/outline-mcp-server` 或 `/usr/local/bin/outline-mcp-server`
- Linux：`/home/yourname/outline-mcp-server/outline-mcp-server` 或 `/usr/local/bin/outline-mcp-server`
- Windows：`C:\\Users\\yourname\\outline-mcp-server\\outline-mcp-server.exe`

### 步驟 4：重啟 Cursor

配置完成後**必須重啟 Cursor**，才能載入 MCP Server。

### 步驟 5：驗證配置

1. 在 Cursor 中查看 MCP 連線狀態，應能看到 "outline" 已連線
2. 在對話中請 AI 使用 Outline，例如：「幫我在 Outline 中搜尋包含 'API' 的文件」
3. 若有問題，可設 `LOG_LEVEL=debug` 查看日誌

---

## 二、設定檔參考

### 設定檔位置

| 平台 | 路徑（依 Cursor 版本可能不同） |
|------|-------------------------------|
| macOS | `~/Library/Application Support/Cursor/User/globalStorage/cursor-mcp/mcp.json` 或 設定 → MCP |
| Windows | `%APPDATA%\Cursor\User\globalStorage\cursor-mcp\mcp.json` |

### 設定檔結構

**頂層 `mcpServers`**：key 為伺服器名稱（可自訂，如 `"outline"`），value 為該伺服器的設定。

**單一伺服器設定：**

| 欄位 | 型別 | 必填 | 說明 |
|------|------|:----:|------|
| `command` | string | ✓ | 可執行檔的**絕對路徑**（不可用相對路徑） |
| `env` | object | | 環境變數，見下表 |

**環境變數 `env`：**

| 變數 | 必填 | 預設值 | 說明 |
|------|:----:|--------|------|
| `OUTLINE_BASE_URL` | 自託管時必填 | `https://app.getoutline.com` | Outline 實例 URL；雲端可省略 |
| `OUTLINE_API_KEY` | ✓ | — | Outline API 令牌（Outline 設定 → API Tokens） |
| `LOG_LEVEL` | | `info` | `debug` / `info` / `warn` / `error` |

**填寫要點：**

| 項目 | 作法 |
|------|------|
| command | 本機 `outline-mcp-server` 的絕對路徑 |
| OUTLINE_API_KEY | Outline 後台複製的 API Token（勿留範例值） |
| OUTLINE_BASE_URL | 雲端可省略；自託管改為您的實例 URL |

### 與其他 MCP 並存

同一份 `mcpServers` 可設定多台 MCP，以不同 key 區分：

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

## 三、常見問題

**MCP Server 無法啟動**
- 檢查是否使用**絕對路徑**、可執行檔是否有執行權限：`chmod +x outline-mcp-server`

**認證失敗**
- 檢查 `OUTLINE_API_KEY` 是否正確；自託管時確認 `OUTLINE_BASE_URL` 指向正確實例

**找不到可執行檔**
- 使用 `pwd` 取得絕對路徑，或將可執行檔移到固定位置（如 `/usr/local/bin/`）

**配置後沒有反應**
- 完全重啟 Cursor（關閉所有視窗後重新開啟）；檢查 JSON 格式是否正確

---

## 四、進階配置

**自訂日誌級別**：在 `env` 中設 `"LOG_LEVEL": "debug"` 可輸出詳細日誌。

**多個 Outline 實例**：以不同 key 設定多組 `outline-*`，例如：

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

## 相關資源

- [設定範例](cursor-mcp-config.json.example)
- [部署指南](../DEPLOYMENT.md)
- [專案總覽與 MCP 工具](../README.md)
