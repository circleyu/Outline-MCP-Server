# Outline MCP Server（繁體中文）

以 [Model Context Protocol](https://modelcontextprotocol.io/) (MCP) 實作的伺服器，讓 AI 助手能連接到 [Outline](https://www.getoutline.com/) 知識庫——在 Cursor、Claude Desktop 等 MCP 客戶端中搜尋、建立與管理文件。

**English:** [README.md](README.md)

---

## 功能特色

- **文件** — 搜尋、建立、讀取、更新 Outline 文件
- **集合** — 列出與瀏覽集合
- **資源** — 以 MCP 資源形式提供文件與集合（`outline://documents/{id}`、`outline://collections/{id}`）
- **工具** — 提供 MCP 工具，讓 AI 助手透過標準介面操作 Outline

## 前置需求

- **Go 1.21+**（用於建置）
- 具 API 存取權限的 **Outline 實例**
- 從 Outline → 設定 → API Tokens 取得的 **API 令牌**

## 快速開始

### 1. 取得 Outline API 令牌

登入您的 Outline 實例 → **設定** → **API Tokens** → 建立令牌並複製保存。

### 2. 建置

```bash
git clone https://github.com/circleyu/outline-mcp.git
cd outline-mcp

go build -o outline-mcp-server ./cmd/server
# 或
make build
```

### 3. 設定 MCP 客戶端

在您的 MCP 客戶端設定中填入可執行檔路徑與環境變數。

**Cursor** — 在 MCP 設定中加入（例如 Cursor 設定 → MCP）：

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

- 將 `command` 改為實際可執行檔的**絕對路徑**（例如 `/Users/您/outline-mcp/outline-mcp-server` 或 `bin/outline-mcp-server`）。
- 將 `OUTLINE_API_KEY` 改為您的 Outline API 令牌。
- 儲存設定後請重啟 Cursor。

**Claude Desktop** — 在 Claude Desktop 的設定檔中使用相同的 `mcpServers` 結構即可。

### 4. 驗證

重啟客戶端後，可請 AI 使用 Outline 功能（例如「在 Outline 裡搜尋…」或「建立一篇新的 Outline 文件…」）。

## 專案結構

```
outline-mcp/
├── cmd/server/          # 程式進入點
├── internal/
│   ├── mcp/             # MCP 協議、工具、資源
│   ├── outline/         # Outline API 客戶端
│   ├── config/          # 設定載入
│   └── logger/          # 日誌
├── test/                # 測試
├── docs/                # Cursor 設定指南與範例
│   ├── CURSOR_SETUP.md
│   └── cursor-mcp-config.json.example
├── Makefile
├── Dockerfile
└── README.md            # 本文件（英文）
```

## 文件導覽

| 需求 | 文件 |
|------|------|
| **設定 Cursor**（逐步設定、設定檔欄位、常見問題、進階配置） | [docs/CURSOR_SETUP.md](docs/CURSOR_SETUP.md) |
| **複製 Cursor MCP 設定範例** | [docs/cursor-mcp-config.json.example](docs/cursor-mcp-config.json.example) |
| **建置與部署**（systemd、Docker） | [DEPLOYMENT.md](DEPLOYMENT.md) |

**繁體中文 Cursor 設定指南：** [docs/CURSOR_SETUP.zh-TW.md](docs/CURSOR_SETUP.zh-TW.md)

## MCP 工具

### 文件
| 工具 | 說明 |
|------|------|
| `outline_search_documents` | 全文搜尋文件 |
| `outline_list_documents` | 列出文件（可依集合、排序、分頁） |
| `outline_create_document` | 建立文件 |
| `outline_update_document` | 更新文件 |
| `outline_get_document` | 依 ID 取得文件 |
| `outline_delete_document` | 刪除文件（可選永久刪除） |
| `outline_archive_document` | 封存文件 |
| `outline_restore_document` | 還原已封存/已刪除文件 |
| `outline_move_document` | 移動文件至新集合或父文件 |
| `outline_unpublish_document` | 取消發布（改為草稿） |
| `outline_export_document` | 匯出文件為 Markdown |
| `outline_list_drafts` | 列出當前使用者草稿 |
| `outline_list_viewed` | 列出最近檢視文件 |
| `outline_templatize_document` | 從文件建立範本 |

### 集合
| 工具 | 說明 |
|------|------|
| `outline_list_collections` | 列出集合 |
| `outline_get_collection` | 依 ID 取得單一集合詳情 |
| `outline_get_collection_documents` | 取得集合文件樹（NavigationNode 樹狀） |
| `outline_create_collection` | 建立集合 |
| `outline_update_collection` | 更新集合 |
| `outline_delete_collection` | 刪除集合 |
| `outline_export_collection` | 觸發集合匯出（非同步） |

### 分享
| 工具 | 說明 |
|------|------|
| `outline_get_share` | 取得分享資訊（依分享 ID 或文件 ID） |
| `outline_list_shares` | 列出分享連結 |
| `outline_create_share` | 建立分享連結 |
| `outline_update_share` | 更新分享（如發布狀態） |
| `outline_revoke_share` | 撤銷分享 |

### 認證與使用者／群組
| 工具 | 說明 |
|------|------|
| `outline_auth_info` | 取得當前認證資訊（使用者、團隊、群組） |
| `outline_get_user` | 取得單一使用者 |
| `outline_list_users` | 列出團隊使用者 |
| `outline_document_users` | 列出有權限存取某文件的使用者 |
| `outline_document_memberships` | 列出文件的直接成員 |
| `outline_get_group` | 取得單一群組 |
| `outline_list_groups` | 列出團隊群組 |

### 版本、留言、匯出任務
| 工具 | 說明 |
|------|------|
| `outline_get_revision` | 取得單一文件版本 |
| `outline_list_revisions` | 列出文件版本歷史 |
| `outline_create_comment` | 建立留言 |
| `outline_get_comment` | 取得單一留言 |
| `outline_list_comments` | 列出留言（可依文件/集合篩選） |
| `outline_get_file_operation` | 取得匯入/匯出任務狀態 |
| `outline_list_file_operations` | 列出匯入/匯出任務 |

## MCP 資源

- `outline://documents/{id}` — 文件內容（Markdown）
- `outline://collections/{id}` — 集合文件樹（NavigationNode 樹狀 JSON）

## 環境變數

| 變數 | 必填 | 預設值 | 說明 |
|------|------|--------|------|
| `OUTLINE_BASE_URL` | 否* | `https://app.getoutline.com` | Outline 實例網址 |
| `OUTLINE_API_KEY` | 是 | — | Outline API 令牌 |
| `LOG_LEVEL` | 否 | `info` | `debug`、`info`、`warn`、`error` |

\*若未使用預設網址則需設定。

## 開發

```bash
# 執行測試
go test ./...

# 建置
make build

# 多平台建置
make build-all
```

## 授權

MIT。

## 相關連結

- [Outline 官網](https://www.getoutline.com/)
- [Outline API 文檔](https://www.getoutline.com/developers#description/introduction)
- [Model Context Protocol](https://modelcontextprotocol.io/)
