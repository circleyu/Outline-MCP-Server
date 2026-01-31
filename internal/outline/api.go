package outline

import "context"

// ListDocuments lists documents
func (c *Client) ListDocuments(ctx context.Context, req *ListDocumentsRequest) (*ListDocumentsResponse, error) {
	resp, err := c.doRequestMaybeRetry(ctx, "POST", "/api/documents.list", req)
	if err != nil {
		return nil, err
	}

	var result ListDocumentsResponse
	if err := c.parseResponse(resp, &result); err != nil {
		return nil, err
	}

	return &result, nil
}

// GetDocument gets a document by ID
func (c *Client) GetDocument(ctx context.Context, req *GetDocumentRequest) (*GetDocumentResponse, error) {
	resp, err := c.doRequestMaybeRetry(ctx, "POST", "/api/documents.info", req)
	if err != nil {
		return nil, err
	}

	var result GetDocumentResponse
	if err := c.parseResponse(resp, &result); err != nil {
		return nil, err
	}

	return &result, nil
}

// CreateDocument creates a new document
func (c *Client) CreateDocument(ctx context.Context, req *CreateDocumentRequest) (*CreateDocumentResponse, error) {
	resp, err := c.doRequestMaybeRetry(ctx, "POST", "/api/documents.create", req)
	if err != nil {
		return nil, err
	}

	var result CreateDocumentResponse
	if err := c.parseResponse(resp, &result); err != nil {
		return nil, err
	}

	return &result, nil
}

// UpdateDocument updates an existing document
func (c *Client) UpdateDocument(ctx context.Context, req *UpdateDocumentRequest) (*UpdateDocumentResponse, error) {
	resp, err := c.doRequestMaybeRetry(ctx, "POST", "/api/documents.update", req)
	if err != nil {
		return nil, err
	}

	var result UpdateDocumentResponse
	if err := c.parseResponse(resp, &result); err != nil {
		return nil, err
	}

	return &result, nil
}

// SearchDocuments searches documents
func (c *Client) SearchDocuments(ctx context.Context, req *SearchDocumentsRequest) (*SearchDocumentsResponse, error) {
	resp, err := c.doRequestMaybeRetry(ctx, "POST", "/api/documents.search", req)
	if err != nil {
		return nil, err
	}

	var result SearchDocumentsResponse
	if err := c.parseResponse(resp, &result); err != nil {
		return nil, err
	}

	return &result, nil
}

// ListCollections lists collections
func (c *Client) ListCollections(ctx context.Context, req *ListCollectionsRequest) (*ListCollectionsResponse, error) {
	resp, err := c.doRequestMaybeRetry(ctx, "POST", "/api/collections.list", req)
	if err != nil {
		return nil, err
	}

	var result ListCollectionsResponse
	if err := c.parseResponse(resp, &result); err != nil {
		return nil, err
	}

	return &result, nil
}

// AuthInfo returns the current auth info (user, team, groups)
func (c *Client) AuthInfo(ctx context.Context) (*AuthInfoResponse, error) {
	resp, err := c.doRequestMaybeRetry(ctx, "POST", "/api/auth.info", nil)
	if err != nil {
		return nil, err
	}

	var result AuthInfoResponse
	if err := c.parseResponse(resp, &result); err != nil {
		return nil, err
	}

	return &result, nil
}

// GetCollectionDocuments returns the document tree for a collection (NavigationNode)
func (c *Client) GetCollectionDocuments(ctx context.Context, req *GetCollectionDocumentsRequest) (*GetCollectionDocumentsResponse, error) {
	resp, err := c.doRequestMaybeRetry(ctx, "POST", "/api/collections.documents", req)
	if err != nil {
		return nil, err
	}

	var result GetCollectionDocumentsResponse
	if err := c.parseResponse(resp, &result); err != nil {
		return nil, err
	}

	return &result, nil
}

// GetCollection returns a single collection by ID (collections.info)
func (c *Client) GetCollection(ctx context.Context, req *GetCollectionRequest) (*GetCollectionResponse, error) {
	resp, err := c.doRequestMaybeRetry(ctx, "POST", "/api/collections.info", req)
	if err != nil {
		return nil, err
	}

	var result GetCollectionResponse
	if err := c.parseResponse(resp, &result); err != nil {
		return nil, err
	}

	return &result, nil
}

// --- Phase 2: Document lifecycle ---

// DeleteDocument deletes a document (moves to trash unless permanent is true)
func (c *Client) DeleteDocument(ctx context.Context, req *DeleteDocumentRequest) (*DeleteDocumentResponse, error) {
	resp, err := c.doRequestMaybeRetry(ctx, "POST", "/api/documents.delete", req)
	if err != nil {
		return nil, err
	}

	var result DeleteDocumentResponse
	if err := c.parseResponse(resp, &result); err != nil {
		return nil, err
	}

	return &result, nil
}

// ArchiveDocument archives a document
func (c *Client) ArchiveDocument(ctx context.Context, req *ArchiveDocumentRequest) (*ArchiveDocumentResponse, error) {
	resp, err := c.doRequestMaybeRetry(ctx, "POST", "/api/documents.archive", req)
	if err != nil {
		return nil, err
	}

	var result ArchiveDocumentResponse
	if err := c.parseResponse(resp, &result); err != nil {
		return nil, err
	}

	return &result, nil
}

// RestoreDocument restores an archived or deleted document
func (c *Client) RestoreDocument(ctx context.Context, req *RestoreDocumentRequest) (*RestoreDocumentResponse, error) {
	resp, err := c.doRequestMaybeRetry(ctx, "POST", "/api/documents.restore", req)
	if err != nil {
		return nil, err
	}

	var result RestoreDocumentResponse
	if err := c.parseResponse(resp, &result); err != nil {
		return nil, err
	}

	return &result, nil
}

// MoveDocument moves a document to a new collection or parent
func (c *Client) MoveDocument(ctx context.Context, req *MoveDocumentRequest) (*MoveDocumentResponse, error) {
	resp, err := c.doRequestMaybeRetry(ctx, "POST", "/api/documents.move", req)
	if err != nil {
		return nil, err
	}

	var result MoveDocumentResponse
	if err := c.parseResponse(resp, &result); err != nil {
		return nil, err
	}

	return &result, nil
}

// UnpublishDocument unpublishes a document (moves to draft)
func (c *Client) UnpublishDocument(ctx context.Context, req *UnpublishDocumentRequest) (*UnpublishDocumentResponse, error) {
	resp, err := c.doRequestMaybeRetry(ctx, "POST", "/api/documents.unpublish", req)
	if err != nil {
		return nil, err
	}

	var result UnpublishDocumentResponse
	if err := c.parseResponse(resp, &result); err != nil {
		return nil, err
	}

	return &result, nil
}

// ExportDocument exports a document as Markdown
func (c *Client) ExportDocument(ctx context.Context, req *ExportDocumentRequest) (*ExportDocumentResponse, error) {
	resp, err := c.doRequestMaybeRetry(ctx, "POST", "/api/documents.export", req)
	if err != nil {
		return nil, err
	}

	var result ExportDocumentResponse
	if err := c.parseResponse(resp, &result); err != nil {
		return nil, err
	}

	return &result, nil
}

// --- Phase 3: Collection CRUD & Shares ---

// CreateCollection creates a new collection
func (c *Client) CreateCollection(ctx context.Context, req *CreateCollectionRequest) (*CreateCollectionResponse, error) {
	resp, err := c.doRequestMaybeRetry(ctx, "POST", "/api/collections.create", req)
	if err != nil {
		return nil, err
	}

	var result CreateCollectionResponse
	if err := c.parseResponse(resp, &result); err != nil {
		return nil, err
	}

	return &result, nil
}

// UpdateCollection updates an existing collection
func (c *Client) UpdateCollection(ctx context.Context, req *UpdateCollectionRequest) (*UpdateCollectionResponse, error) {
	resp, err := c.doRequestMaybeRetry(ctx, "POST", "/api/collections.update", req)
	if err != nil {
		return nil, err
	}

	var result UpdateCollectionResponse
	if err := c.parseResponse(resp, &result); err != nil {
		return nil, err
	}

	return &result, nil
}

// DeleteCollection deletes a collection and its documents
func (c *Client) DeleteCollection(ctx context.Context, req *DeleteCollectionRequest) (*DeleteCollectionResponse, error) {
	resp, err := c.doRequestMaybeRetry(ctx, "POST", "/api/collections.delete", req)
	if err != nil {
		return nil, err
	}

	var result DeleteCollectionResponse
	if err := c.parseResponse(resp, &result); err != nil {
		return nil, err
	}

	return &result, nil
}

// ShareInfo returns a share by id or documentId
func (c *Client) ShareInfo(ctx context.Context, req *ShareInfoRequest) (*ShareInfoResponse, error) {
	resp, err := c.doRequestMaybeRetry(ctx, "POST", "/api/shares.info", req)
	if err != nil {
		return nil, err
	}

	var result ShareInfoResponse
	if err := c.parseResponse(resp, &result); err != nil {
		return nil, err
	}

	return &result, nil
}

// ShareList lists shares
func (c *Client) ShareList(ctx context.Context, req *ShareListRequest) (*ShareListResponse, error) {
	resp, err := c.doRequestMaybeRetry(ctx, "POST", "/api/shares.list", req)
	if err != nil {
		return nil, err
	}

	var result ShareListResponse
	if err := c.parseResponse(resp, &result); err != nil {
		return nil, err
	}

	return &result, nil
}

// ShareCreate creates a share for a document
func (c *Client) ShareCreate(ctx context.Context, req *ShareCreateRequest) (*ShareCreateResponse, error) {
	resp, err := c.doRequestMaybeRetry(ctx, "POST", "/api/shares.create", req)
	if err != nil {
		return nil, err
	}

	var result ShareCreateResponse
	if err := c.parseResponse(resp, &result); err != nil {
		return nil, err
	}

	return &result, nil
}

// ShareUpdate updates a share (e.g. published)
func (c *Client) ShareUpdate(ctx context.Context, req *ShareUpdateRequest) (*ShareUpdateResponse, error) {
	resp, err := c.doRequestMaybeRetry(ctx, "POST", "/api/shares.update", req)
	if err != nil {
		return nil, err
	}

	var result ShareUpdateResponse
	if err := c.parseResponse(resp, &result); err != nil {
		return nil, err
	}

	return &result, nil
}

// ShareRevoke revokes a share
func (c *Client) ShareRevoke(ctx context.Context, req *ShareRevokeRequest) (*ShareRevokeResponse, error) {
	resp, err := c.doRequestMaybeRetry(ctx, "POST", "/api/shares.revoke", req)
	if err != nil {
		return nil, err
	}

	var result ShareRevokeResponse
	if err := c.parseResponse(resp, &result); err != nil {
		return nil, err
	}

	return &result, nil
}

// --- Phase 4: Drafts, Viewed, Templatize, Revisions, Comments ---

// ListDrafts lists draft documents
func (c *Client) ListDrafts(ctx context.Context, req *ListDraftsRequest) (*ListDraftsResponse, error) {
	resp, err := c.doRequestMaybeRetry(ctx, "POST", "/api/documents.drafts", req)
	if err != nil {
		return nil, err
	}
	var result ListDraftsResponse
	if err := c.parseResponse(resp, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// ListViewed lists recently viewed documents
func (c *Client) ListViewed(ctx context.Context, req *ListViewedRequest) (*ListViewedResponse, error) {
	resp, err := c.doRequestMaybeRetry(ctx, "POST", "/api/documents.viewed", req)
	if err != nil {
		return nil, err
	}
	var result ListViewedResponse
	if err := c.parseResponse(resp, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// TemplatizeDocument creates a template from a document
func (c *Client) TemplatizeDocument(ctx context.Context, req *TemplatizeDocumentRequest) (*TemplatizeDocumentResponse, error) {
	resp, err := c.doRequestMaybeRetry(ctx, "POST", "/api/documents.templatize", req)
	if err != nil {
		return nil, err
	}
	var result TemplatizeDocumentResponse
	if err := c.parseResponse(resp, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// GetRevision gets a single revision
func (c *Client) GetRevision(ctx context.Context, req *GetRevisionRequest) (*GetRevisionResponse, error) {
	resp, err := c.doRequestMaybeRetry(ctx, "POST", "/api/revisions.info", req)
	if err != nil {
		return nil, err
	}
	var result GetRevisionResponse
	if err := c.parseResponse(resp, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// ListRevisions lists document revisions
func (c *Client) ListRevisions(ctx context.Context, req *ListRevisionsRequest) (*ListRevisionsResponse, error) {
	resp, err := c.doRequestMaybeRetry(ctx, "POST", "/api/revisions.list", req)
	if err != nil {
		return nil, err
	}
	var result ListRevisionsResponse
	if err := c.parseResponse(resp, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// CreateComment creates a comment
func (c *Client) CreateComment(ctx context.Context, req *CreateCommentRequest) (*CreateCommentResponse, error) {
	resp, err := c.doRequestMaybeRetry(ctx, "POST", "/api/comments.create", req)
	if err != nil {
		return nil, err
	}
	var result CreateCommentResponse
	if err := c.parseResponse(resp, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// GetComment gets a comment
func (c *Client) GetComment(ctx context.Context, req *GetCommentRequest) (*GetCommentResponse, error) {
	resp, err := c.doRequestMaybeRetry(ctx, "POST", "/api/comments.info", req)
	if err != nil {
		return nil, err
	}
	var result GetCommentResponse
	if err := c.parseResponse(resp, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// UpdateComment updates a comment
func (c *Client) UpdateComment(ctx context.Context, req *UpdateCommentRequest) (*UpdateCommentResponse, error) {
	resp, err := c.doRequestMaybeRetry(ctx, "POST", "/api/comments.update", req)
	if err != nil {
		return nil, err
	}
	var result UpdateCommentResponse
	if err := c.parseResponse(resp, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// DeleteComment deletes a comment
func (c *Client) DeleteComment(ctx context.Context, req *DeleteCommentRequest) (*DeleteCommentResponse, error) {
	resp, err := c.doRequestMaybeRetry(ctx, "POST", "/api/comments.delete", req)
	if err != nil {
		return nil, err
	}
	var result DeleteCommentResponse
	if err := c.parseResponse(resp, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// ListComments lists comments
func (c *Client) ListComments(ctx context.Context, req *ListCommentsRequest) (*ListCommentsResponse, error) {
	resp, err := c.doRequestMaybeRetry(ctx, "POST", "/api/comments.list", req)
	if err != nil {
		return nil, err
	}
	var result ListCommentsResponse
	if err := c.parseResponse(resp, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// --- Phase 4: Users, Document memberships, Groups ---

// GetUser gets a user by ID
func (c *Client) GetUser(ctx context.Context, req *GetUserRequest) (*GetUserResponse, error) {
	resp, err := c.doRequestMaybeRetry(ctx, "POST", "/api/users.info", req)
	if err != nil {
		return nil, err
	}
	var result GetUserResponse
	if err := c.parseResponse(resp, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// ListUsers lists users
func (c *Client) ListUsers(ctx context.Context, req *ListUsersRequest) (*ListUsersResponse, error) {
	resp, err := c.doRequestMaybeRetry(ctx, "POST", "/api/users.list", req)
	if err != nil {
		return nil, err
	}
	var result ListUsersResponse
	if err := c.parseResponse(resp, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// DocumentUsers lists users with access to a document
func (c *Client) DocumentUsers(ctx context.Context, req *DocumentUsersRequest) (*DocumentUsersResponse, error) {
	resp, err := c.doRequestMaybeRetry(ctx, "POST", "/api/documents.users", req)
	if err != nil {
		return nil, err
	}
	var result DocumentUsersResponse
	if err := c.parseResponse(resp, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// DocumentMemberships lists direct memberships for a document
func (c *Client) DocumentMemberships(ctx context.Context, req *DocumentMembershipsRequest) (*DocumentMembershipsResponse, error) {
	resp, err := c.doRequestMaybeRetry(ctx, "POST", "/api/documents.memberships", req)
	if err != nil {
		return nil, err
	}
	var result DocumentMembershipsResponse
	if err := c.parseResponse(resp, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// AddDocumentUser adds a user to a document
func (c *Client) AddDocumentUser(ctx context.Context, req *AddDocumentUserRequest) (*AddDocumentUserResponse, error) {
	resp, err := c.doRequestMaybeRetry(ctx, "POST", "/api/documents.add_user", req)
	if err != nil {
		return nil, err
	}
	var result AddDocumentUserResponse
	if err := c.parseResponse(resp, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// RemoveDocumentUser removes a user from a document
func (c *Client) RemoveDocumentUser(ctx context.Context, req *RemoveDocumentUserRequest) (*RemoveDocumentUserResponse, error) {
	resp, err := c.doRequestMaybeRetry(ctx, "POST", "/api/documents.remove_user", req)
	if err != nil {
		return nil, err
	}
	var result RemoveDocumentUserResponse
	if err := c.parseResponse(resp, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// GetGroup gets a group by ID
func (c *Client) GetGroup(ctx context.Context, req *GetGroupRequest) (*GetGroupResponse, error) {
	resp, err := c.doRequestMaybeRetry(ctx, "POST", "/api/groups.info", req)
	if err != nil {
		return nil, err
	}
	var result GetGroupResponse
	if err := c.parseResponse(resp, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// ListGroups lists groups
func (c *Client) ListGroups(ctx context.Context, req *ListGroupsRequest) (*ListGroupsResponse, error) {
	resp, err := c.doRequestMaybeRetry(ctx, "POST", "/api/groups.list", req)
	if err != nil {
		return nil, err
	}
	var result ListGroupsResponse
	if err := c.parseResponse(resp, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// --- Phase 4: Collections export, FileOperations ---

// ExportCollection triggers a collection export (returns FileOperation)
func (c *Client) ExportCollection(ctx context.Context, req *ExportCollectionRequest) (*ExportCollectionResponse, error) {
	resp, err := c.doRequestMaybeRetry(ctx, "POST", "/api/collections.export", req)
	if err != nil {
		return nil, err
	}
	var result ExportCollectionResponse
	if err := c.parseResponse(resp, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// ExportAllCollections triggers export of all collections
func (c *Client) ExportAllCollections(ctx context.Context, req *ExportAllCollectionsRequest) (*ExportAllCollectionsResponse, error) {
	resp, err := c.doRequestMaybeRetry(ctx, "POST", "/api/collections.export_all", req)
	if err != nil {
		return nil, err
	}
	var result ExportAllCollectionsResponse
	if err := c.parseResponse(resp, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// GetFileOperation gets a file operation by ID
func (c *Client) GetFileOperation(ctx context.Context, req *GetFileOperationRequest) (*GetFileOperationResponse, error) {
	resp, err := c.doRequestMaybeRetry(ctx, "POST", "/api/fileOperations.info", req)
	if err != nil {
		return nil, err
	}
	var result GetFileOperationResponse
	if err := c.parseResponse(resp, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// ListFileOperations lists file operations
func (c *Client) ListFileOperations(ctx context.Context, req *ListFileOperationsRequest) (*ListFileOperationsResponse, error) {
	resp, err := c.doRequestMaybeRetry(ctx, "POST", "/api/fileOperations.list", req)
	if err != nil {
		return nil, err
	}
	var result ListFileOperationsResponse
	if err := c.parseResponse(resp, &result); err != nil {
		return nil, err
	}
	return &result, nil
}
