package mcp

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/circleyu/outline-mcp/internal/outline"
)

// SetOutlineClient sets the Outline API client
func (s *Server) SetOutlineClient(client *outline.Client) {
	s.outlineClient = client
}

// defineSearchDocumentsTool defines the search documents tool
func defineSearchDocumentsTool() Tool {
	return Tool{
		Name:        "outline_search_documents",
		Description: "在 Outline 知識庫中搜尋文件。支援全文搜尋，返回包含搜尋關鍵字的文件列表。",
		InputSchema: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"query": map[string]interface{}{
					"type":        "string",
					"description": "搜尋關鍵字",
				},
				"collectionId": map[string]interface{}{
					"type":        "string",
					"description": "限制搜尋範圍到特定集合 ID（選填）",
				},
				"limit": map[string]interface{}{
					"type":        "integer",
					"description": "返回結果的最大數量（選填，預設 25）",
					"default":     25,
				},
				"offset": map[string]interface{}{
					"type":        "integer",
					"description": "分頁偏移量（選填，預設 0）",
					"default":     0,
				},
			},
			"required": []string{"query"},
		},
	}
}

// handleSearchDocuments handles the search documents tool call
func (s *Server) handleSearchDocuments(ctx context.Context, params json.RawMessage) (interface{}, error) {
	var args struct {
		Query        string `json:"query"`
		CollectionID string `json:"collectionId,omitempty"`
		Limit        int    `json:"limit,omitempty"`
		Offset       int    `json:"offset,omitempty"`
	}

	if err := json.Unmarshal(params, &args); err != nil {
		return nil, fmt.Errorf("invalid parameters: %w", err)
	}

	if args.Query == "" {
		return nil, fmt.Errorf("query parameter is required")
	}

	if args.Limit == 0 {
		args.Limit = 25
	}

	req := &outline.SearchDocumentsRequest{
		Query:        args.Query,
		CollectionID: args.CollectionID,
		Limit:        args.Limit,
		Offset:       args.Offset,
	}

	client := s.outlineClient
	if client == nil {
		return nil, fmt.Errorf("outline client not initialized")
	}
	resp, err := client.SearchDocuments(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("failed to search documents: %w", err)
	}

	return map[string]interface{}{
		"documents": resp.Data,
		"pagination": resp.Pagination,
	}, nil
}

// defineCreateDocumentTool defines the create document tool
func defineCreateDocumentTool() Tool {
	return Tool{
		Name:        "outline_create_document",
		Description: "在 Outline 知識庫中建立新文件。可以指定標題、內容、所屬集合等。",
		InputSchema: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"title": map[string]interface{}{
					"type":        "string",
					"description": "文件標題",
				},
				"text": map[string]interface{}{
					"type":        "string",
					"description": "文件內容（Markdown 格式）",
				},
				"collectionId": map[string]interface{}{
					"type":        "string",
					"description": "所屬集合 ID（選填）",
				},
				"publish": map[string]interface{}{
					"type":        "boolean",
					"description": "是否立即發布（選填，預設 false）",
					"default":     false,
				},
				"parentDocumentId": map[string]interface{}{
					"type":        "string",
					"description": "父文件 ID，用於建立子文件（選填）",
				},
			},
			"required": []string{"title", "text"},
		},
	}
}

// handleCreateDocument handles the create document tool call
func (s *Server) handleCreateDocument(ctx context.Context, params json.RawMessage) (interface{}, error) {
	var args struct {
		Title            string `json:"title"`
		Text             string `json:"text"`
		CollectionID     string `json:"collectionId,omitempty"`
		Publish          bool   `json:"publish,omitempty"`
		ParentDocumentID string `json:"parentDocumentId,omitempty"`
	}

	if err := json.Unmarshal(params, &args); err != nil {
		return nil, fmt.Errorf("invalid parameters: %w", err)
	}

	if args.Title == "" {
		return nil, fmt.Errorf("title parameter is required")
	}

	if args.Text == "" {
		return nil, fmt.Errorf("text parameter is required")
	}

	req := &outline.CreateDocumentRequest{
		Title:            args.Title,
		Text:             args.Text,
		CollectionID:     args.CollectionID,
		Publish:          args.Publish,
		ParentDocumentID: args.ParentDocumentID,
	}

	client := s.outlineClient
	if client == nil {
		return nil, fmt.Errorf("outline client not initialized")
	}
	resp, err := client.CreateDocument(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("failed to create document: %w", err)
	}

	return map[string]interface{}{
		"document": resp.Data,
	}, nil
}

// defineUpdateDocumentTool defines the update document tool
func defineUpdateDocumentTool() Tool {
	return Tool{
		Name:        "outline_update_document",
		Description: "更新 Outline 知識庫中的現有文件。可以更新標題、內容，或發布草稿。",
		InputSchema: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"id": map[string]interface{}{
					"type":        "string",
					"description": "文件 ID",
				},
				"title": map[string]interface{}{
					"type":        "string",
					"description": "新的文件標題（選填）",
				},
				"text": map[string]interface{}{
					"type":        "string",
					"description": "新的文件內容（選填）",
				},
				"publish": map[string]interface{}{
					"type":        "boolean",
					"description": "是否發布文件（如果目前是草稿）（選填）",
				},
			},
			"required": []string{"id"},
		},
	}
}

// handleUpdateDocument handles the update document tool call
func (s *Server) handleUpdateDocument(ctx context.Context, params json.RawMessage) (interface{}, error) {
	var args struct {
		ID      string `json:"id"`
		Title   string `json:"title,omitempty"`
		Text    string `json:"text,omitempty"`
		Publish bool   `json:"publish,omitempty"`
	}

	if err := json.Unmarshal(params, &args); err != nil {
		return nil, fmt.Errorf("invalid parameters: %w", err)
	}

	if args.ID == "" {
		return nil, fmt.Errorf("id parameter is required")
	}

	req := &outline.UpdateDocumentRequest{
		ID:      args.ID,
		Title:   args.Title,
		Text:    args.Text,
		Publish: args.Publish,
	}

	client := s.outlineClient
	if client == nil {
		return nil, fmt.Errorf("outline client not initialized")
	}
	resp, err := client.UpdateDocument(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("failed to update document: %w", err)
	}

	return map[string]interface{}{
		"document": resp.Data,
	}, nil
}

// defineGetDocumentTool defines the get document tool
func defineGetDocumentTool() Tool {
	return Tool{
		Name:        "outline_get_document",
		Description: "取得 Outline 知識庫中指定文件的詳細資訊，包含標題、內容、建立時間等。",
		InputSchema: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"id": map[string]interface{}{
					"type":        "string",
					"description": "文件 ID",
				},
			},
			"required": []string{"id"},
		},
	}
}

// handleGetDocument handles the get document tool call
func (s *Server) handleGetDocument(ctx context.Context, params json.RawMessage) (interface{}, error) {
	var args struct {
		ID string `json:"id"`
	}

	if err := json.Unmarshal(params, &args); err != nil {
		return nil, fmt.Errorf("invalid parameters: %w", err)
	}

	if args.ID == "" {
		return nil, fmt.Errorf("id parameter is required")
	}

	req := &outline.GetDocumentRequest{
		ID: args.ID,
	}

	client := s.outlineClient
	if client == nil {
		return nil, fmt.Errorf("outline client not initialized")
	}
	resp, err := client.GetDocument(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("failed to get document: %w", err)
	}

	return map[string]interface{}{
		"document": resp.Data,
	}, nil
}

// defineListCollectionsTool defines the list collections tool
func defineListCollectionsTool() Tool {
	return Tool{
		Name:        "outline_list_collections",
		Description: "列出 Outline 知識庫中所有可存取的集合。可以依名稱篩選，或只列出已歸檔的集合。",
		InputSchema: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"query": map[string]interface{}{
					"type":        "string",
					"description": "依名稱篩選集合（選填）",
				},
				"archived": map[string]interface{}{
					"type":        "boolean",
					"description": "是否只列出已歸檔的集合（選填，預設 false）",
					"default":     false,
				},
				"limit": map[string]interface{}{
					"type":        "integer",
					"description": "返回結果的最大數量（選填，預設 25）",
					"default":     25,
				},
				"offset": map[string]interface{}{
					"type":        "integer",
					"description": "分頁偏移量（選填，預設 0）",
					"default":     0,
				},
			},
		},
	}
}

// handleListCollections handles the list collections tool call
func (s *Server) handleListCollections(ctx context.Context, params json.RawMessage) (interface{}, error) {
	var args struct {
		Query    string `json:"query,omitempty"`
		Archived bool   `json:"archived,omitempty"`
		Limit    int    `json:"limit,omitempty"`
		Offset   int    `json:"offset,omitempty"`
	}

	if err := json.Unmarshal(params, &args); err != nil {
		return nil, fmt.Errorf("invalid parameters: %w", err)
	}

	if args.Limit == 0 {
		args.Limit = 25
	}

	req := &outline.ListCollectionsRequest{
		Query:    args.Query,
		Archived: args.Archived,
		Limit:    args.Limit,
		Offset:   args.Offset,
	}

	client := s.outlineClient
	if client == nil {
		return nil, fmt.Errorf("outline client not initialized")
	}
	resp, err := client.ListCollections(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("failed to list collections: %w", err)
	}

	return map[string]interface{}{
		"collections": resp.Data,
		"pagination":  resp.Pagination,
	}, nil
}

// defineListDocumentsTool defines the list documents tool
func defineListDocumentsTool() Tool {
	return Tool{
		Name:        "outline_list_documents",
		Description: "列出 Outline 知識庫中的文件。可依集合、排序與分頁篩選。",
		InputSchema: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"collectionId": map[string]interface{}{
					"type":        "string",
					"description": "限制到特定集合 ID（選填）",
				},
				"sort": map[string]interface{}{
					"type":        "string",
					"description": "排序欄位（選填，例如 updatedAt）",
				},
				"direction": map[string]interface{}{
					"type":        "string",
					"description": "排序方向 ASC 或 DESC（選填）",
				},
				"limit": map[string]interface{}{
					"type":        "integer",
					"description": "返回結果的最大數量（選填，預設 25）",
					"default":     25,
				},
				"offset": map[string]interface{}{
					"type":        "integer",
					"description": "分頁偏移量（選填，預設 0）",
					"default":     0,
				},
			},
		},
	}
}

// handleListDocuments handles the list documents tool call
func (s *Server) handleListDocuments(ctx context.Context, params json.RawMessage) (interface{}, error) {
	var args struct {
		CollectionID string `json:"collectionId,omitempty"`
		Sort         string `json:"sort,omitempty"`
		Direction    string `json:"direction,omitempty"`
		Limit        int    `json:"limit,omitempty"`
		Offset       int    `json:"offset,omitempty"`
	}

	if err := json.Unmarshal(params, &args); err != nil {
		return nil, fmt.Errorf("invalid parameters: %w", err)
	}

	if args.Limit == 0 {
		args.Limit = 25
	}

	req := &outline.ListDocumentsRequest{
		CollectionID: args.CollectionID,
		Sort:         args.Sort,
		Direction:    args.Direction,
		Limit:        args.Limit,
		Offset:       args.Offset,
	}

	client := s.outlineClient
	if client == nil {
		return nil, fmt.Errorf("outline client not initialized")
	}
	resp, err := client.ListDocuments(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("failed to list documents: %w", err)
	}

	return map[string]interface{}{
		"documents":  resp.Data,
		"pagination": resp.Pagination,
		"policies":   resp.Policies,
	}, nil
}

// defineGetCollectionDocumentsTool defines the get collection documents (tree) tool
func defineGetCollectionDocumentsTool() Tool {
	return Tool{
		Name:        "outline_get_collection_documents",
		Description: "取得指定集合的文件樹（NavigationNode 結構），包含子文件階層。",
		InputSchema: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"id": map[string]interface{}{
					"type":        "string",
					"description": "集合 ID",
				},
			},
			"required": []string{"id"},
		},
	}
}

// handleGetCollectionDocuments handles the get collection documents tool call
func (s *Server) handleGetCollectionDocuments(ctx context.Context, params json.RawMessage) (interface{}, error) {
	var args struct {
		ID string `json:"id"`
	}

	if err := json.Unmarshal(params, &args); err != nil {
		return nil, fmt.Errorf("invalid parameters: %w", err)
	}

	if args.ID == "" {
		return nil, fmt.Errorf("id parameter is required")
	}

	req := &outline.GetCollectionDocumentsRequest{ID: args.ID}

	client := s.outlineClient
	if client == nil {
		return nil, fmt.Errorf("outline client not initialized")
	}
	resp, err := client.GetCollectionDocuments(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("failed to get collection documents: %w", err)
	}

	return map[string]interface{}{
		"data": resp.Data,
	}, nil
}

// defineAuthInfoTool defines the auth info tool
func defineAuthInfoTool() Tool {
	return Tool{
		Name:        "outline_auth_info",
		Description: "取得當前認證資訊：使用者、團隊、群組等。用於驗證 Token 或取得當前使用者/團隊。",
		InputSchema: map[string]interface{}{
			"type":       "object",
			"properties": map[string]interface{}{},
		},
	}
}

// handleAuthInfo handles the auth info tool call
func (s *Server) handleAuthInfo(ctx context.Context, params json.RawMessage) (interface{}, error) {
	client := s.outlineClient
	if client == nil {
		return nil, fmt.Errorf("outline client not initialized")
	}
	resp, err := client.AuthInfo(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get auth info: %w", err)
	}

	return map[string]interface{}{
		"user":               resp.Data.User,
		"team":               resp.Data.Team,
		"collaborationToken": resp.Data.CollaborationToken,
		"groups":             resp.Data.Groups,
	}, nil
}

// defineGetCollectionTool defines the get collection (single) tool
func defineGetCollectionTool() Tool {
	return Tool{
		Name:        "outline_get_collection",
		Description: "取得 Outline 知識庫中指定集合的詳細資訊。",
		InputSchema: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"id": map[string]interface{}{
					"type":        "string",
					"description": "集合 ID",
				},
			},
			"required": []string{"id"},
		},
	}
}

// handleGetCollection handles the get collection tool call
func (s *Server) handleGetCollection(ctx context.Context, params json.RawMessage) (interface{}, error) {
	var args struct {
		ID string `json:"id"`
	}

	if err := json.Unmarshal(params, &args); err != nil {
		return nil, fmt.Errorf("invalid parameters: %w", err)
	}

	if args.ID == "" {
		return nil, fmt.Errorf("id parameter is required")
	}

	req := &outline.GetCollectionRequest{ID: args.ID}

	client := s.outlineClient
	if client == nil {
		return nil, fmt.Errorf("outline client not initialized")
	}
	resp, err := client.GetCollection(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("failed to get collection: %w", err)
	}

	return map[string]interface{}{
		"collection": resp.Data,
		"policies":   resp.Policies,
	}, nil
}

// --- Phase 2: Document lifecycle tools ---

func defineDeleteDocumentTool() Tool {
	return Tool{
		Name:        "outline_delete_document",
		Description: "刪除 Outline 文件（預設移至垃圾桶；可選永久刪除）。",
		InputSchema: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"id": map[string]interface{}{"type": "string", "description": "文件 ID"},
				"permanent": map[string]interface{}{"type": "boolean", "description": "若為 true 則永久刪除，無法還原", "default": false},
			},
			"required": []string{"id"},
		},
	}
}

func (s *Server) handleDeleteDocument(ctx context.Context, params json.RawMessage) (interface{}, error) {
	var args struct {
		ID        string `json:"id"`
		Permanent bool   `json:"permanent,omitempty"`
	}
	if err := json.Unmarshal(params, &args); err != nil {
		return nil, fmt.Errorf("invalid parameters: %w", err)
	}
	if args.ID == "" {
		return nil, fmt.Errorf("id parameter is required")
	}
	client := s.outlineClient
	if client == nil {
		return nil, fmt.Errorf("outline client not initialized")
	}
	resp, err := client.DeleteDocument(ctx, &outline.DeleteDocumentRequest{ID: args.ID, Permanent: args.Permanent})
	if err != nil {
		return nil, fmt.Errorf("failed to delete document: %w", err)
	}
	return map[string]interface{}{"success": resp.Success}, nil
}

func defineArchiveDocumentTool() Tool {
	return Tool{
		Name:        "outline_archive_document",
		Description: "封存 Outline 文件。",
		InputSchema: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"id": map[string]interface{}{"type": "string", "description": "文件 ID"},
			},
			"required": []string{"id"},
		},
	}
}

func (s *Server) handleArchiveDocument(ctx context.Context, params json.RawMessage) (interface{}, error) {
	var args struct{ ID string `json:"id"` }
	if err := json.Unmarshal(params, &args); err != nil {
		return nil, fmt.Errorf("invalid parameters: %w", err)
	}
	if args.ID == "" {
		return nil, fmt.Errorf("id parameter is required")
	}
	client := s.outlineClient
	if client == nil {
		return nil, fmt.Errorf("outline client not initialized")
	}
	resp, err := client.ArchiveDocument(ctx, &outline.ArchiveDocumentRequest{ID: args.ID})
	if err != nil {
		return nil, fmt.Errorf("failed to archive document: %w", err)
	}
	return map[string]interface{}{"document": resp.Data, "policies": resp.Policies}, nil
}

func defineRestoreDocumentTool() Tool {
	return Tool{
		Name:        "outline_restore_document",
		Description: "還原已封存或已刪除的 Outline 文件；可選還原至指定版本。",
		InputSchema: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"id":         map[string]interface{}{"type": "string", "description": "文件 ID"},
				"revisionId": map[string]interface{}{"type": "string", "description": "要還原到的版本 ID（選填）"},
			},
			"required": []string{"id"},
		},
	}
}

func (s *Server) handleRestoreDocument(ctx context.Context, params json.RawMessage) (interface{}, error) {
	var args struct {
		ID         string `json:"id"`
		RevisionID string `json:"revisionId,omitempty"`
	}
	if err := json.Unmarshal(params, &args); err != nil {
		return nil, fmt.Errorf("invalid parameters: %w", err)
	}
	if args.ID == "" {
		return nil, fmt.Errorf("id parameter is required")
	}
	client := s.outlineClient
	if client == nil {
		return nil, fmt.Errorf("outline client not initialized")
	}
	resp, err := client.RestoreDocument(ctx, &outline.RestoreDocumentRequest{ID: args.ID, RevisionID: args.RevisionID})
	if err != nil {
		return nil, fmt.Errorf("failed to restore document: %w", err)
	}
	return map[string]interface{}{"document": resp.Data, "policies": resp.Policies}, nil
}

func defineMoveDocumentTool() Tool {
	return Tool{
		Name:        "outline_move_document",
		Description: "移動 Outline 文件至新集合或新父文件。",
		InputSchema: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"id":               map[string]interface{}{"type": "string", "description": "文件 ID"},
				"collectionId":     map[string]interface{}{"type": "string", "description": "目標集合 ID（選填）"},
				"parentDocumentId": map[string]interface{}{"type": "string", "description": "目標父文件 ID（選填）"},
			},
			"required": []string{"id"},
		},
	}
}

func (s *Server) handleMoveDocument(ctx context.Context, params json.RawMessage) (interface{}, error) {
	var args struct {
		ID               string `json:"id"`
		CollectionID     string `json:"collectionId,omitempty"`
		ParentDocumentID string `json:"parentDocumentId,omitempty"`
	}
	if err := json.Unmarshal(params, &args); err != nil {
		return nil, fmt.Errorf("invalid parameters: %w", err)
	}
	if args.ID == "" {
		return nil, fmt.Errorf("id parameter is required")
	}
	client := s.outlineClient
	if client == nil {
		return nil, fmt.Errorf("outline client not initialized")
	}
	resp, err := client.MoveDocument(ctx, &outline.MoveDocumentRequest{
		ID: args.ID, CollectionID: args.CollectionID, ParentDocumentID: args.ParentDocumentID,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to move document: %w", err)
	}
	return map[string]interface{}{
		"documents": resp.Data.Documents, "collections": resp.Data.Collections, "policies": resp.Policies,
	}, nil
}

func defineUnpublishDocumentTool() Tool {
	return Tool{
		Name:        "outline_unpublish_document",
		Description: "取消發布 Outline 文件（改為草稿狀態）。",
		InputSchema: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"id": map[string]interface{}{"type": "string", "description": "文件 ID"},
			},
			"required": []string{"id"},
		},
	}
}

func (s *Server) handleUnpublishDocument(ctx context.Context, params json.RawMessage) (interface{}, error) {
	var args struct{ ID string `json:"id"` }
	if err := json.Unmarshal(params, &args); err != nil {
		return nil, fmt.Errorf("invalid parameters: %w", err)
	}
	if args.ID == "" {
		return nil, fmt.Errorf("id parameter is required")
	}
	client := s.outlineClient
	if client == nil {
		return nil, fmt.Errorf("outline client not initialized")
	}
	resp, err := client.UnpublishDocument(ctx, &outline.UnpublishDocumentRequest{ID: args.ID})
	if err != nil {
		return nil, fmt.Errorf("failed to unpublish document: %w", err)
	}
	return map[string]interface{}{"document": resp.Data, "policies": resp.Policies}, nil
}

func defineExportDocumentTool() Tool {
	return Tool{
		Name:        "outline_export_document",
		Description: "將 Outline 文件匯出為 Markdown 內容。",
		InputSchema: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"id": map[string]interface{}{"type": "string", "description": "文件 ID"},
			},
			"required": []string{"id"},
		},
	}
}

func (s *Server) handleExportDocument(ctx context.Context, params json.RawMessage) (interface{}, error) {
	var args struct{ ID string `json:"id"` }
	if err := json.Unmarshal(params, &args); err != nil {
		return nil, fmt.Errorf("invalid parameters: %w", err)
	}
	if args.ID == "" {
		return nil, fmt.Errorf("id parameter is required")
	}
	client := s.outlineClient
	if client == nil {
		return nil, fmt.Errorf("outline client not initialized")
	}
	resp, err := client.ExportDocument(ctx, &outline.ExportDocumentRequest{ID: args.ID})
	if err != nil {
		return nil, fmt.Errorf("failed to export document: %w", err)
	}
	return map[string]interface{}{"content": resp.Data}, nil
}

// --- Phase 3: Collection CRUD & Share tools ---

func defineCreateCollectionTool() Tool {
	return Tool{
		Name:        "outline_create_collection",
		Description: "建立新的 Outline 集合。",
		InputSchema: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"name":        map[string]interface{}{"type": "string", "description": "集合名稱"},
				"description": map[string]interface{}{"type": "string", "description": "集合描述（選填）"},
				"permission":  map[string]interface{}{"type": "string", "description": "權限 read 或 read_write（選填）"},
				"sharing":     map[string]interface{}{"type": "boolean", "description": "是否允許公開分享（選填）"},
			},
			"required": []string{"name"},
		},
	}
}

func (s *Server) handleCreateCollection(ctx context.Context, params json.RawMessage) (interface{}, error) {
	var args struct {
		Name        string `json:"name"`
		Description string `json:"description,omitempty"`
		Permission  string `json:"permission,omitempty"`
		Sharing     bool   `json:"sharing,omitempty"`
	}
	if err := json.Unmarshal(params, &args); err != nil {
		return nil, fmt.Errorf("invalid parameters: %w", err)
	}
	if args.Name == "" {
		return nil, fmt.Errorf("name parameter is required")
	}
	client := s.outlineClient
	if client == nil {
		return nil, fmt.Errorf("outline client not initialized")
	}
	resp, err := client.CreateCollection(ctx, &outline.CreateCollectionRequest{
		Name: args.Name, Description: args.Description, Permission: args.Permission, Sharing: args.Sharing,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create collection: %w", err)
	}
	return map[string]interface{}{"collection": resp.Data, "policies": resp.Policies}, nil
}

func defineUpdateCollectionTool() Tool {
	return Tool{
		Name:        "outline_update_collection",
		Description: "更新 Outline 集合。",
		InputSchema: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"id":          map[string]interface{}{"type": "string", "description": "集合 ID"},
				"name":        map[string]interface{}{"type": "string", "description": "新名稱（選填）"},
				"description": map[string]interface{}{"type": "string", "description": "新描述（選填）"},
				"permission":  map[string]interface{}{"type": "string", "description": "權限（選填）"},
				"sharing":     map[string]interface{}{"type": "boolean", "description": "是否允許公開分享（選填）"},
			},
			"required": []string{"id"},
		},
	}
}

func (s *Server) handleUpdateCollection(ctx context.Context, params json.RawMessage) (interface{}, error) {
	var args struct {
		ID          string `json:"id"`
		Name        string `json:"name,omitempty"`
		Description string `json:"description,omitempty"`
		Permission  string `json:"permission,omitempty"`
		Sharing     bool   `json:"sharing,omitempty"`
	}
	if err := json.Unmarshal(params, &args); err != nil {
		return nil, fmt.Errorf("invalid parameters: %w", err)
	}
	if args.ID == "" {
		return nil, fmt.Errorf("id parameter is required")
	}
	client := s.outlineClient
	if client == nil {
		return nil, fmt.Errorf("outline client not initialized")
	}
	resp, err := client.UpdateCollection(ctx, &outline.UpdateCollectionRequest{
		ID: args.ID, Name: args.Name, Description: args.Description, Permission: args.Permission, Sharing: args.Sharing,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to update collection: %w", err)
	}
	return map[string]interface{}{"collection": resp.Data, "policies": resp.Policies}, nil
}

func defineDeleteCollectionTool() Tool {
	return Tool{
		Name:        "outline_delete_collection",
		Description: "刪除 Outline 集合及其內所有文件（無法復原）。",
		InputSchema: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"id": map[string]interface{}{"type": "string", "description": "集合 ID"},
			},
			"required": []string{"id"},
		},
	}
}

func (s *Server) handleDeleteCollection(ctx context.Context, params json.RawMessage) (interface{}, error) {
	var args struct{ ID string `json:"id"` }
	if err := json.Unmarshal(params, &args); err != nil {
		return nil, fmt.Errorf("invalid parameters: %w", err)
	}
	if args.ID == "" {
		return nil, fmt.Errorf("id parameter is required")
	}
	client := s.outlineClient
	if client == nil {
		return nil, fmt.Errorf("outline client not initialized")
	}
	resp, err := client.DeleteCollection(ctx, &outline.DeleteCollectionRequest{ID: args.ID})
	if err != nil {
		return nil, fmt.Errorf("failed to delete collection: %w", err)
	}
	return map[string]interface{}{"success": resp.Success}, nil
}

func defineShareInfoTool() Tool {
	return Tool{
		Name:        "outline_get_share",
		Description: "取得文件分享資訊（依分享 ID 或文件 ID）。",
		InputSchema: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"id":         map[string]interface{}{"type": "string", "description": "分享 ID（與 documentId 二選一）"},
				"documentId": map[string]interface{}{"type": "string", "description": "文件 ID（與 id 二選一）"},
			},
		},
	}
}

func (s *Server) handleShareInfo(ctx context.Context, params json.RawMessage) (interface{}, error) {
	var args struct {
		ID         string `json:"id,omitempty"`
		DocumentID string `json:"documentId,omitempty"`
	}
	if err := json.Unmarshal(params, &args); err != nil {
		return nil, fmt.Errorf("invalid parameters: %w", err)
	}
	if args.ID == "" && args.DocumentID == "" {
		return nil, fmt.Errorf("id or documentId is required")
	}
	client := s.outlineClient
	if client == nil {
		return nil, fmt.Errorf("outline client not initialized")
	}
	resp, err := client.ShareInfo(ctx, &outline.ShareInfoRequest{ID: args.ID, DocumentID: args.DocumentID})
	if err != nil {
		return nil, fmt.Errorf("failed to get share: %w", err)
	}
	return map[string]interface{}{"share": resp.Data, "policies": resp.Policies}, nil
}

func defineShareListTool() Tool {
	return Tool{
		Name:        "outline_list_shares",
		Description: "列出 Outline 分享連結。",
		InputSchema: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"query": map[string]interface{}{"type": "string", "description": "搜尋篩選（選填）"},
				"limit": map[string]interface{}{"type": "integer", "description": "筆數（選填）"},
				"offset": map[string]interface{}{"type": "integer", "description": "偏移（選填）"},
			},
		},
	}
}

func (s *Server) handleShareList(ctx context.Context, params json.RawMessage) (interface{}, error) {
	var args struct {
		Query  string `json:"query,omitempty"`
		Limit  int    `json:"limit,omitempty"`
		Offset int    `json:"offset,omitempty"`
	}
	if err := json.Unmarshal(params, &args); err != nil {
		return nil, fmt.Errorf("invalid parameters: %w", err)
	}
	if args.Limit == 0 {
		args.Limit = 25
	}
	client := s.outlineClient
	if client == nil {
		return nil, fmt.Errorf("outline client not initialized")
	}
	resp, err := client.ShareList(ctx, &outline.ShareListRequest{Query: args.Query, Limit: args.Limit, Offset: args.Offset})
	if err != nil {
		return nil, fmt.Errorf("failed to list shares: %w", err)
	}
	return map[string]interface{}{"shares": resp.Data, "pagination": resp.Pagination}, nil
}

func defineShareCreateTool() Tool {
	return Tool{
		Name:        "outline_create_share",
		Description: "為文件建立分享連結。",
		InputSchema: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"documentId": map[string]interface{}{"type": "string", "description": "文件 ID"},
			},
			"required": []string{"documentId"},
		},
	}
}

func (s *Server) handleShareCreate(ctx context.Context, params json.RawMessage) (interface{}, error) {
	var args struct{ DocumentID string `json:"documentId"` }
	if err := json.Unmarshal(params, &args); err != nil {
		return nil, fmt.Errorf("invalid parameters: %w", err)
	}
	if args.DocumentID == "" {
		return nil, fmt.Errorf("documentId parameter is required")
	}
	client := s.outlineClient
	if client == nil {
		return nil, fmt.Errorf("outline client not initialized")
	}
	resp, err := client.ShareCreate(ctx, &outline.ShareCreateRequest{DocumentID: args.DocumentID})
	if err != nil {
		return nil, fmt.Errorf("failed to create share: %w", err)
	}
	return map[string]interface{}{"share": resp.Data, "policies": resp.Policies}, nil
}

func defineShareUpdateTool() Tool {
	return Tool{
		Name:        "outline_update_share",
		Description: "更新分享（例如設為已發布，使連結可公開存取）。",
		InputSchema: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"id":        map[string]interface{}{"type": "string", "description": "分享 ID"},
				"published": map[string]interface{}{"type": "boolean", "description": "是否發布"},
			},
			"required": []string{"id", "published"},
		},
	}
}

func (s *Server) handleShareUpdate(ctx context.Context, params json.RawMessage) (interface{}, error) {
	var args struct {
		ID        string `json:"id"`
		Published bool   `json:"published"`
	}
	if err := json.Unmarshal(params, &args); err != nil {
		return nil, fmt.Errorf("invalid parameters: %w", err)
	}
	if args.ID == "" {
		return nil, fmt.Errorf("id parameter is required")
	}
	client := s.outlineClient
	if client == nil {
		return nil, fmt.Errorf("outline client not initialized")
	}
	resp, err := client.ShareUpdate(ctx, &outline.ShareUpdateRequest{ID: args.ID, Published: args.Published})
	if err != nil {
		return nil, fmt.Errorf("failed to update share: %w", err)
	}
	return map[string]interface{}{"share": resp.Data, "policies": resp.Policies}, nil
}

func defineShareRevokeTool() Tool {
	return Tool{
		Name:        "outline_revoke_share",
		Description: "撤銷分享連結，使連結無法再存取文件。",
		InputSchema: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"id": map[string]interface{}{"type": "string", "description": "分享 ID"},
			},
			"required": []string{"id"},
		},
	}
}

func (s *Server) handleShareRevoke(ctx context.Context, params json.RawMessage) (interface{}, error) {
	var args struct{ ID string `json:"id"` }
	if err := json.Unmarshal(params, &args); err != nil {
		return nil, fmt.Errorf("invalid parameters: %w", err)
	}
	if args.ID == "" {
		return nil, fmt.Errorf("id parameter is required")
	}
	client := s.outlineClient
	if client == nil {
		return nil, fmt.Errorf("outline client not initialized")
	}
	resp, err := client.ShareRevoke(ctx, &outline.ShareRevokeRequest{ID: args.ID})
	if err != nil {
		return nil, fmt.Errorf("failed to revoke share: %w", err)
	}
	return map[string]interface{}{"success": resp.Success}, nil
}

// --- Phase 4: Drafts, Viewed, Templatize, Revisions, Comments, Users, Groups, FileOp ---

func defineListDraftsTool() Tool {
	return Tool{
		Name:        "outline_list_drafts",
		Description: "列出當前使用者的草稿文件。",
		InputSchema: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"collectionId": map[string]interface{}{"type": "string", "description": "集合 ID（選填）"},
				"dateFilter":   map[string]interface{}{"type": "string", "description": "day/week/month/year（選填）"},
				"limit":       map[string]interface{}{"type": "integer", "description": "筆數（選填）"},
				"offset":      map[string]interface{}{"type": "integer", "description": "偏移（選填）"},
			},
		},
	}
}

func (s *Server) handleListDrafts(ctx context.Context, params json.RawMessage) (interface{}, error) {
	var args struct {
		CollectionID string `json:"collectionId,omitempty"`
		DateFilter   string `json:"dateFilter,omitempty"`
		Limit        int    `json:"limit,omitempty"`
		Offset       int    `json:"offset,omitempty"`
	}
	if err := json.Unmarshal(params, &args); err != nil {
		return nil, fmt.Errorf("invalid parameters: %w", err)
	}
	if args.Limit == 0 {
		args.Limit = 25
	}
	client := s.outlineClient
	if client == nil {
		return nil, fmt.Errorf("outline client not initialized")
	}
	resp, err := client.ListDrafts(ctx, &outline.ListDraftsRequest{
		CollectionID: args.CollectionID, DateFilter: args.DateFilter, Limit: args.Limit, Offset: args.Offset,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to list drafts: %w", err)
	}
	return map[string]interface{}{"documents": resp.Data, "pagination": resp.Pagination}, nil
}

func defineListViewedTool() Tool {
	return Tool{
		Name:        "outline_list_viewed",
		Description: "列出當前使用者最近檢視的文件。",
		InputSchema: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"limit":  map[string]interface{}{"type": "integer", "description": "筆數（選填）"},
				"offset": map[string]interface{}{"type": "integer", "description": "偏移（選填）"},
			},
		},
	}
}

func (s *Server) handleListViewed(ctx context.Context, params json.RawMessage) (interface{}, error) {
	var args struct {
		Limit  int `json:"limit,omitempty"`
		Offset int `json:"offset,omitempty"`
	}
	if err := json.Unmarshal(params, &args); err != nil {
		return nil, fmt.Errorf("invalid parameters: %w", err)
	}
	if args.Limit == 0 {
		args.Limit = 25
	}
	client := s.outlineClient
	if client == nil {
		return nil, fmt.Errorf("outline client not initialized")
	}
	resp, err := client.ListViewed(ctx, &outline.ListViewedRequest{Limit: args.Limit, Offset: args.Offset})
	if err != nil {
		return nil, fmt.Errorf("failed to list viewed: %w", err)
	}
	return map[string]interface{}{"documents": resp.Data, "pagination": resp.Pagination}, nil
}

func defineTemplatizeDocumentTool() Tool {
	return Tool{
		Name:        "outline_templatize_document",
		Description: "從現有文件建立範本。",
		InputSchema: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"id": map[string]interface{}{"type": "string", "description": "文件 ID"},
			},
			"required": []string{"id"},
		},
	}
}

func (s *Server) handleTemplatizeDocument(ctx context.Context, params json.RawMessage) (interface{}, error) {
	var args struct{ ID string `json:"id"` }
	if err := json.Unmarshal(params, &args); err != nil || args.ID == "" {
		return nil, fmt.Errorf("id parameter is required")
	}
	client := s.outlineClient
	if client == nil {
		return nil, fmt.Errorf("outline client not initialized")
	}
	resp, err := client.TemplatizeDocument(ctx, &outline.TemplatizeDocumentRequest{ID: args.ID})
	if err != nil {
		return nil, fmt.Errorf("failed to templatize: %w", err)
	}
	return map[string]interface{}{"document": resp.Data}, nil
}

func defineGetRevisionTool() Tool {
	return Tool{
		Name:        "outline_get_revision",
		Description: "取得單一文件版本。",
		InputSchema: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"id": map[string]interface{}{"type": "string", "description": "版本 ID"},
			},
			"required": []string{"id"},
		},
	}
}

func (s *Server) handleGetRevision(ctx context.Context, params json.RawMessage) (interface{}, error) {
	var args struct{ ID string `json:"id"` }
	if err := json.Unmarshal(params, &args); err != nil || args.ID == "" {
		return nil, fmt.Errorf("id parameter is required")
	}
	client := s.outlineClient
	if client == nil {
		return nil, fmt.Errorf("outline client not initialized")
	}
	resp, err := client.GetRevision(ctx, &outline.GetRevisionRequest{ID: args.ID})
	if err != nil {
		return nil, fmt.Errorf("failed to get revision: %w", err)
	}
	return map[string]interface{}{"revision": resp.Data}, nil
}

func defineListRevisionsTool() Tool {
	return Tool{
		Name:        "outline_list_revisions",
		Description: "列出文件的版本歷史。",
		InputSchema: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"documentId": map[string]interface{}{"type": "string", "description": "文件 ID"},
				"limit":      map[string]interface{}{"type": "integer", "description": "筆數（選填）"},
				"offset":     map[string]interface{}{"type": "integer", "description": "偏移（選填）"},
			},
			"required": []string{"documentId"},
		},
	}
}

func (s *Server) handleListRevisions(ctx context.Context, params json.RawMessage) (interface{}, error) {
	var args struct {
		DocumentID string `json:"documentId"`
		Limit      int    `json:"limit,omitempty"`
		Offset     int    `json:"offset,omitempty"`
	}
	if err := json.Unmarshal(params, &args); err != nil {
		return nil, fmt.Errorf("invalid parameters: %w", err)
	}
	if args.DocumentID == "" {
		return nil, fmt.Errorf("documentId is required")
	}
	if args.Limit == 0 {
		args.Limit = 25
	}
	client := s.outlineClient
	if client == nil {
		return nil, fmt.Errorf("outline client not initialized")
	}
	resp, err := client.ListRevisions(ctx, &outline.ListRevisionsRequest{DocumentID: args.DocumentID, Limit: args.Limit, Offset: args.Offset})
	if err != nil {
		return nil, fmt.Errorf("failed to list revisions: %w", err)
	}
	return map[string]interface{}{"revisions": resp.Data, "pagination": resp.Pagination}, nil
}

func defineCreateCommentTool() Tool {
	return Tool{
		Name:        "outline_create_comment",
		Description: "在文件上建立留言。",
		InputSchema: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"documentId":      map[string]interface{}{"type": "string", "description": "文件 ID"},
				"parentCommentId": map[string]interface{}{"type": "string", "description": "父留言 ID（選填，用於回覆）"},
				"text":            map[string]interface{}{"type": "string", "description": "留言內容（Markdown）"},
			},
			"required": []string{"documentId", "text"},
		},
	}
}

func (s *Server) handleCreateComment(ctx context.Context, params json.RawMessage) (interface{}, error) {
	var args struct {
		DocumentID      string `json:"documentId"`
		ParentCommentID string `json:"parentCommentId,omitempty"`
		Text            string `json:"text"`
	}
	if err := json.Unmarshal(params, &args); err != nil {
		return nil, fmt.Errorf("invalid parameters: %w", err)
	}
	if args.DocumentID == "" || args.Text == "" {
		return nil, fmt.Errorf("documentId and text are required")
	}
	client := s.outlineClient
	if client == nil {
		return nil, fmt.Errorf("outline client not initialized")
	}
	resp, err := client.CreateComment(ctx, &outline.CreateCommentRequest{
		DocumentID: args.DocumentID, ParentCommentID: args.ParentCommentID, Text: args.Text,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create comment: %w", err)
	}
	return map[string]interface{}{"comment": resp.Data}, nil
}

func defineGetCommentTool() Tool {
	return Tool{
		Name:        "outline_get_comment",
		Description: "取得單一留言。",
		InputSchema: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"id": map[string]interface{}{"type": "string", "description": "留言 ID"},
			},
			"required": []string{"id"},
		},
	}
}

func (s *Server) handleGetComment(ctx context.Context, params json.RawMessage) (interface{}, error) {
	var args struct{ ID string `json:"id"` }
	if err := json.Unmarshal(params, &args); err != nil || args.ID == "" {
		return nil, fmt.Errorf("id parameter is required")
	}
	client := s.outlineClient
	if client == nil {
		return nil, fmt.Errorf("outline client not initialized")
	}
	resp, err := client.GetComment(ctx, &outline.GetCommentRequest{ID: args.ID})
	if err != nil {
		return nil, fmt.Errorf("failed to get comment: %w", err)
	}
	return map[string]interface{}{"comment": resp.Data}, nil
}

func defineListCommentsTool() Tool {
	return Tool{
		Name:        "outline_list_comments",
		Description: "列出留言（可依文件或集合篩選）。",
		InputSchema: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"documentId":   map[string]interface{}{"type": "string", "description": "文件 ID（選填）"},
				"collectionId": map[string]interface{}{"type": "string", "description": "集合 ID（選填）"},
				"limit":        map[string]interface{}{"type": "integer", "description": "筆數（選填）"},
				"offset":       map[string]interface{}{"type": "integer", "description": "偏移（選填）"},
			},
		},
	}
}

func (s *Server) handleListComments(ctx context.Context, params json.RawMessage) (interface{}, error) {
	var args struct {
		DocumentID   string `json:"documentId,omitempty"`
		CollectionID string `json:"collectionId,omitempty"`
		Limit        int    `json:"limit,omitempty"`
		Offset       int    `json:"offset,omitempty"`
	}
	if err := json.Unmarshal(params, &args); err != nil {
		return nil, fmt.Errorf("invalid parameters: %w", err)
	}
	if args.Limit == 0 {
		args.Limit = 25
	}
	client := s.outlineClient
	if client == nil {
		return nil, fmt.Errorf("outline client not initialized")
	}
	resp, err := client.ListComments(ctx, &outline.ListCommentsRequest{
		DocumentID: args.DocumentID, CollectionID: args.CollectionID, Limit: args.Limit, Offset: args.Offset,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to list comments: %w", err)
	}
	return map[string]interface{}{"comments": resp.Data, "pagination": resp.Pagination}, nil
}

func defineGetUserTool() Tool {
	return Tool{
		Name:        "outline_get_user",
		Description: "取得單一使用者資訊。",
		InputSchema: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"id": map[string]interface{}{"type": "string", "description": "使用者 ID"},
			},
			"required": []string{"id"},
		},
	}
}

func (s *Server) handleGetUser(ctx context.Context, params json.RawMessage) (interface{}, error) {
	var args struct{ ID string `json:"id"` }
	if err := json.Unmarshal(params, &args); err != nil || args.ID == "" {
		return nil, fmt.Errorf("id parameter is required")
	}
	client := s.outlineClient
	if client == nil {
		return nil, fmt.Errorf("outline client not initialized")
	}
	resp, err := client.GetUser(ctx, &outline.GetUserRequest{ID: args.ID})
	if err != nil {
		return nil, fmt.Errorf("failed to get user: %w", err)
	}
	return map[string]interface{}{"user": resp.Data}, nil
}

func defineListUsersTool() Tool {
	return Tool{
		Name:        "outline_list_users",
		Description: "列出團隊使用者。",
		InputSchema: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"query":  map[string]interface{}{"type": "string", "description": "搜尋（選填）"},
				"filter": map[string]interface{}{"type": "string", "description": "all/invited/active/suspended（選填）"},
				"limit":  map[string]interface{}{"type": "integer", "description": "筆數（選填）"},
				"offset": map[string]interface{}{"type": "integer", "description": "偏移（選填）"},
			},
		},
	}
}

func (s *Server) handleListUsers(ctx context.Context, params json.RawMessage) (interface{}, error) {
	var args struct {
		Query  string `json:"query,omitempty"`
		Filter string `json:"filter,omitempty"`
		Limit  int    `json:"limit,omitempty"`
		Offset int    `json:"offset,omitempty"`
	}
	if err := json.Unmarshal(params, &args); err != nil {
		return nil, fmt.Errorf("invalid parameters: %w", err)
	}
	if args.Limit == 0 {
		args.Limit = 25
	}
	client := s.outlineClient
	if client == nil {
		return nil, fmt.Errorf("outline client not initialized")
	}
	resp, err := client.ListUsers(ctx, &outline.ListUsersRequest{Query: args.Query, Filter: args.Filter, Limit: args.Limit, Offset: args.Offset})
	if err != nil {
		return nil, fmt.Errorf("failed to list users: %w", err)
	}
	return map[string]interface{}{"users": resp.Data, "pagination": resp.Pagination}, nil
}

func defineDocumentUsersTool() Tool {
	return Tool{
		Name:        "outline_document_users",
		Description: "列出有權限存取某文件的所有使用者。",
		InputSchema: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"id":    map[string]interface{}{"type": "string", "description": "文件 ID"},
				"query": map[string]interface{}{"type": "string", "description": "依名稱篩選（選填）"},
			},
			"required": []string{"id"},
		},
	}
}

func (s *Server) handleDocumentUsers(ctx context.Context, params json.RawMessage) (interface{}, error) {
	var args struct {
		ID    string `json:"id"`
		Query string `json:"query,omitempty"`
	}
	if err := json.Unmarshal(params, &args); err != nil {
		return nil, fmt.Errorf("invalid parameters: %w", err)
	}
	if args.ID == "" {
		return nil, fmt.Errorf("id parameter is required")
	}
	client := s.outlineClient
	if client == nil {
		return nil, fmt.Errorf("outline client not initialized")
	}
	resp, err := client.DocumentUsers(ctx, &outline.DocumentUsersRequest{ID: args.ID, Query: args.Query})
	if err != nil {
		return nil, fmt.Errorf("failed to list document users: %w", err)
	}
	return map[string]interface{}{"users": resp.Data, "pagination": resp.Pagination}, nil
}

func defineDocumentMembershipsTool() Tool {
	return Tool{
		Name:        "outline_document_memberships",
		Description: "列出文件的直接成員（成員關係）。",
		InputSchema: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"id":    map[string]interface{}{"type": "string", "description": "文件 ID"},
				"query": map[string]interface{}{"type": "string", "description": "依名稱篩選（選填）"},
			},
			"required": []string{"id"},
		},
	}
}

func (s *Server) handleDocumentMemberships(ctx context.Context, params json.RawMessage) (interface{}, error) {
	var args struct {
		ID    string `json:"id"`
		Query string `json:"query,omitempty"`
	}
	if err := json.Unmarshal(params, &args); err != nil {
		return nil, fmt.Errorf("invalid parameters: %w", err)
	}
	if args.ID == "" {
		return nil, fmt.Errorf("id parameter is required")
	}
	client := s.outlineClient
	if client == nil {
		return nil, fmt.Errorf("outline client not initialized")
	}
	resp, err := client.DocumentMemberships(ctx, &outline.DocumentMembershipsRequest{ID: args.ID, Query: args.Query})
	if err != nil {
		return nil, fmt.Errorf("failed to list document memberships: %w", err)
	}
	return map[string]interface{}{"users": resp.Data.Users, "memberships": resp.Data.Memberships}, nil
}

func defineGetGroupTool() Tool {
	return Tool{
		Name:        "outline_get_group",
		Description: "取得單一群組資訊。",
		InputSchema: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"id": map[string]interface{}{"type": "string", "description": "群組 ID"},
			},
			"required": []string{"id"},
		},
	}
}

func (s *Server) handleGetGroup(ctx context.Context, params json.RawMessage) (interface{}, error) {
	var args struct{ ID string `json:"id"` }
	if err := json.Unmarshal(params, &args); err != nil || args.ID == "" {
		return nil, fmt.Errorf("id parameter is required")
	}
	client := s.outlineClient
	if client == nil {
		return nil, fmt.Errorf("outline client not initialized")
	}
	resp, err := client.GetGroup(ctx, &outline.GetGroupRequest{ID: args.ID})
	if err != nil {
		return nil, fmt.Errorf("failed to get group: %w", err)
	}
	return map[string]interface{}{"group": resp.Data}, nil
}

func defineListGroupsTool() Tool {
	return Tool{
		Name:        "outline_list_groups",
		Description: "列出團隊群組。",
		InputSchema: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"query":  map[string]interface{}{"type": "string", "description": "搜尋（選填）"},
				"userId": map[string]interface{}{"type": "string", "description": "篩選包含此使用者的群組（選填）"},
				"limit":  map[string]interface{}{"type": "integer", "description": "筆數（選填）"},
				"offset": map[string]interface{}{"type": "integer", "description": "偏移（選填）"},
			},
		},
	}
}

func (s *Server) handleListGroups(ctx context.Context, params json.RawMessage) (interface{}, error) {
	var args struct {
		Query  string `json:"query,omitempty"`
		UserID string `json:"userId,omitempty"`
		Limit  int    `json:"limit,omitempty"`
		Offset int    `json:"offset,omitempty"`
	}
	if err := json.Unmarshal(params, &args); err != nil {
		return nil, fmt.Errorf("invalid parameters: %w", err)
	}
	if args.Limit == 0 {
		args.Limit = 25
	}
	client := s.outlineClient
	if client == nil {
		return nil, fmt.Errorf("outline client not initialized")
	}
	resp, err := client.ListGroups(ctx, &outline.ListGroupsRequest{Query: args.Query, UserID: args.UserID, Limit: args.Limit, Offset: args.Offset})
	if err != nil {
		return nil, fmt.Errorf("failed to list groups: %w", err)
	}
	return map[string]interface{}{"groups": resp.Data.Groups, "pagination": resp.Pagination}, nil
}

func defineExportCollectionTool() Tool {
	return Tool{
		Name:        "outline_export_collection",
		Description: "觸發集合匯出（非同步，回傳 FileOperation 可查進度）。",
		InputSchema: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"id":     map[string]interface{}{"type": "string", "description": "集合 ID"},
				"format": map[string]interface{}{"type": "string", "description": "outline-markdown/json/html（選填）"},
			},
			"required": []string{"id"},
		},
	}
}

func (s *Server) handleExportCollection(ctx context.Context, params json.RawMessage) (interface{}, error) {
	var args struct {
		ID     string `json:"id"`
		Format string `json:"format,omitempty"`
	}
	if err := json.Unmarshal(params, &args); err != nil {
		return nil, fmt.Errorf("invalid parameters: %w", err)
	}
	if args.ID == "" {
		return nil, fmt.Errorf("id parameter is required")
	}
	client := s.outlineClient
	if client == nil {
		return nil, fmt.Errorf("outline client not initialized")
	}
	resp, err := client.ExportCollection(ctx, &outline.ExportCollectionRequest{ID: args.ID, Format: args.Format})
	if err != nil {
		return nil, fmt.Errorf("failed to export collection: %w", err)
	}
	return map[string]interface{}{"fileOperation": resp.Data.FileOperation}, nil
}

func defineGetFileOperationTool() Tool {
	return Tool{
		Name:        "outline_get_file_operation",
		Description: "取得匯入/匯出任務狀態與結果。",
		InputSchema: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"id": map[string]interface{}{"type": "string", "description": "FileOperation ID"},
			},
			"required": []string{"id"},
		},
	}
}

func (s *Server) handleGetFileOperation(ctx context.Context, params json.RawMessage) (interface{}, error) {
	var args struct{ ID string `json:"id"` }
	if err := json.Unmarshal(params, &args); err != nil || args.ID == "" {
		return nil, fmt.Errorf("id parameter is required")
	}
	client := s.outlineClient
	if client == nil {
		return nil, fmt.Errorf("outline client not initialized")
	}
	resp, err := client.GetFileOperation(ctx, &outline.GetFileOperationRequest{ID: args.ID})
	if err != nil {
		return nil, fmt.Errorf("failed to get file operation: %w", err)
	}
	return map[string]interface{}{"fileOperation": resp.Data}, nil
}

func defineListFileOperationsTool() Tool {
	return Tool{
		Name:        "outline_list_file_operations",
		Description: "列出匯入/匯出任務。",
		InputSchema: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"type":  map[string]interface{}{"type": "string", "description": "export 或 import"},
				"limit": map[string]interface{}{"type": "integer", "description": "筆數（選填）"},
				"offset": map[string]interface{}{"type": "integer", "description": "偏移（選填）"},
			},
			"required": []string{"type"},
		},
	}
}

func (s *Server) handleListFileOperations(ctx context.Context, params json.RawMessage) (interface{}, error) {
	var args struct {
		Type   string `json:"type"`
		Limit  int    `json:"limit,omitempty"`
		Offset int    `json:"offset,omitempty"`
	}
	if err := json.Unmarshal(params, &args); err != nil {
		return nil, fmt.Errorf("invalid parameters: %w", err)
	}
	if args.Type != "export" && args.Type != "import" {
		return nil, fmt.Errorf("type must be export or import")
	}
	if args.Limit == 0 {
		args.Limit = 25
	}
	client := s.outlineClient
	if client == nil {
		return nil, fmt.Errorf("outline client not initialized")
	}
	resp, err := client.ListFileOperations(ctx, &outline.ListFileOperationsRequest{Type: args.Type, Limit: args.Limit, Offset: args.Offset})
	if err != nil {
		return nil, fmt.Errorf("failed to list file operations: %w", err)
	}
	return map[string]interface{}{"fileOperations": resp.Data, "pagination": resp.Pagination}, nil
}

// RegisterTools registers all tools (public method)
func (s *Server) RegisterTools() {
	s.registerTools()
}

// registerTools registers all tools
func (s *Server) registerTools() {
	// Search documents
	s.tools.Register(
		"outline_search_documents",
		defineSearchDocumentsTool(),
		s.handleSearchDocuments,
	)

	// Create document
	s.tools.Register(
		"outline_create_document",
		defineCreateDocumentTool(),
		s.handleCreateDocument,
	)

	// Update document
	s.tools.Register(
		"outline_update_document",
		defineUpdateDocumentTool(),
		s.handleUpdateDocument,
	)

	// Get document
	s.tools.Register(
		"outline_get_document",
		defineGetDocumentTool(),
		s.handleGetDocument,
	)

	// List collections
	s.tools.Register(
		"outline_list_collections",
		defineListCollectionsTool(),
		s.handleListCollections,
	)

	// List documents
	s.tools.Register(
		"outline_list_documents",
		defineListDocumentsTool(),
		s.handleListDocuments,
	)

	// Get collection documents (tree)
	s.tools.Register(
		"outline_get_collection_documents",
		defineGetCollectionDocumentsTool(),
		s.handleGetCollectionDocuments,
	)

	// Auth info
	s.tools.Register(
		"outline_auth_info",
		defineAuthInfoTool(),
		s.handleAuthInfo,
	)

	// Get collection (single)
	s.tools.Register(
		"outline_get_collection",
		defineGetCollectionTool(),
		s.handleGetCollection,
	)

	// Phase 2: Document lifecycle
	s.tools.Register("outline_delete_document", defineDeleteDocumentTool(), s.handleDeleteDocument)
	s.tools.Register("outline_archive_document", defineArchiveDocumentTool(), s.handleArchiveDocument)
	s.tools.Register("outline_restore_document", defineRestoreDocumentTool(), s.handleRestoreDocument)
	s.tools.Register("outline_move_document", defineMoveDocumentTool(), s.handleMoveDocument)
	s.tools.Register("outline_unpublish_document", defineUnpublishDocumentTool(), s.handleUnpublishDocument)
	s.tools.Register("outline_export_document", defineExportDocumentTool(), s.handleExportDocument)

	// Phase 3: Collection CRUD & Shares
	s.tools.Register("outline_create_collection", defineCreateCollectionTool(), s.handleCreateCollection)
	s.tools.Register("outline_update_collection", defineUpdateCollectionTool(), s.handleUpdateCollection)
	s.tools.Register("outline_delete_collection", defineDeleteCollectionTool(), s.handleDeleteCollection)
	s.tools.Register("outline_get_share", defineShareInfoTool(), s.handleShareInfo)
	s.tools.Register("outline_list_shares", defineShareListTool(), s.handleShareList)
	s.tools.Register("outline_create_share", defineShareCreateTool(), s.handleShareCreate)
	s.tools.Register("outline_update_share", defineShareUpdateTool(), s.handleShareUpdate)
	s.tools.Register("outline_revoke_share", defineShareRevokeTool(), s.handleShareRevoke)

	// Phase 4: Drafts, Viewed, Templatize, Revisions, Comments, Users, Groups, FileOp
	s.tools.Register("outline_list_drafts", defineListDraftsTool(), s.handleListDrafts)
	s.tools.Register("outline_list_viewed", defineListViewedTool(), s.handleListViewed)
	s.tools.Register("outline_templatize_document", defineTemplatizeDocumentTool(), s.handleTemplatizeDocument)
	s.tools.Register("outline_get_revision", defineGetRevisionTool(), s.handleGetRevision)
	s.tools.Register("outline_list_revisions", defineListRevisionsTool(), s.handleListRevisions)
	s.tools.Register("outline_create_comment", defineCreateCommentTool(), s.handleCreateComment)
	s.tools.Register("outline_get_comment", defineGetCommentTool(), s.handleGetComment)
	s.tools.Register("outline_list_comments", defineListCommentsTool(), s.handleListComments)
	s.tools.Register("outline_get_user", defineGetUserTool(), s.handleGetUser)
	s.tools.Register("outline_list_users", defineListUsersTool(), s.handleListUsers)
	s.tools.Register("outline_document_users", defineDocumentUsersTool(), s.handleDocumentUsers)
	s.tools.Register("outline_document_memberships", defineDocumentMembershipsTool(), s.handleDocumentMemberships)
	s.tools.Register("outline_get_group", defineGetGroupTool(), s.handleGetGroup)
	s.tools.Register("outline_list_groups", defineListGroupsTool(), s.handleListGroups)
	s.tools.Register("outline_export_collection", defineExportCollectionTool(), s.handleExportCollection)
	s.tools.Register("outline_get_file_operation", defineGetFileOperationTool(), s.handleGetFileOperation)
	s.tools.Register("outline_list_file_operations", defineListFileOperationsTool(), s.handleListFileOperations)
}
