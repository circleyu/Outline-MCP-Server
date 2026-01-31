package outline

import "time"

// Document represents an Outline document
type Document struct {
	ID            string     `json:"id"`
	Title         string     `json:"title"`
	Text          string     `json:"text"`
	URL           string     `json:"url,omitempty"`
	CreatedAt     *time.Time `json:"createdAt,omitempty"`
	UpdatedAt     *time.Time `json:"updatedAt,omitempty"`
	PublishedAt   *time.Time `json:"publishedAt,omitempty"`
	CreatedBy     *User      `json:"createdBy,omitempty"`
	UpdatedBy       *User     `json:"updatedBy,omitempty"`
	CollectionID  string     `json:"collectionId,omitempty"`
	Collaborators []User     `json:"collaborators,omitempty"`
	Revision      int        `json:"revision,omitempty"`
}

// User represents an Outline user
type User struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email,omitempty"`
}

// Collection represents an Outline collection
type Collection struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
	Documents   struct {
		Count int `json:"count"`
	} `json:"documents,omitempty"`
	Permission string `json:"permission,omitempty"`
}

// ListDocumentsRequest represents a request to list documents
type ListDocumentsRequest struct {
	CollectionID string   `json:"collectionId,omitempty"`
	Sort         string   `json:"sort,omitempty"`
	Direction    string   `json:"direction,omitempty"`
	Offset       int      `json:"offset,omitempty"`
	Limit        int      `json:"limit,omitempty"`
	StatusFilter []string `json:"statusFilter,omitempty"`
}

// ListDocumentsResponse represents a response from listing documents
type ListDocumentsResponse struct {
	Data       []Document `json:"data"`
	Pagination Pagination `json:"pagination"`
	Policies   []Policy   `json:"policies"`
}

// GetDocumentRequest represents a request to get a document
type GetDocumentRequest struct {
	ID      string `json:"id"`
	ShareID string `json:"shareId,omitempty"`
}

// GetDocumentResponse represents a response from getting a document
type GetDocumentResponse struct {
	Data     Document `json:"data"`
	Policies []Policy `json:"policies"`
}

// CreateDocumentRequest represents a request to create a document
type CreateDocumentRequest struct {
	Title            string `json:"title"`
	Text             string `json:"text"`
	CollectionID     string `json:"collectionId,omitempty"`
	Publish          bool   `json:"publish,omitempty"`
	ParentDocumentID string `json:"parentDocumentId,omitempty"`
}

// CreateDocumentResponse represents a response from creating a document
type CreateDocumentResponse struct {
	Data     Document `json:"data"`
	Policies []Policy `json:"policies"`
}

// UpdateDocumentRequest represents a request to update a document
type UpdateDocumentRequest struct {
	ID      string `json:"id"`
	Title   string `json:"title,omitempty"`
	Text    string `json:"text,omitempty"`
	Publish bool   `json:"publish,omitempty"`
}

// UpdateDocumentResponse represents a response from updating a document
type UpdateDocumentResponse struct {
	Data Document `json:"data"`
}

// SearchDocumentsRequest represents a request to search documents
type SearchDocumentsRequest struct {
	Query          string `json:"query"`
	CollectionID   string `json:"collectionId,omitempty"`
	SnippetMinWords int   `json:"snippetMinWords,omitempty"`
	SnippetMaxWords int   `json:"snippetMaxWords,omitempty"`
	Offset         int   `json:"offset,omitempty"`
	Limit          int   `json:"limit,omitempty"`
}

// SearchResult represents a search result
type SearchResult struct {
	ID      string `json:"id"`
	Title   string `json:"title"`
	Snippet string `json:"snippet"`
}

// SearchDocumentsResponse represents a response from searching documents
type SearchDocumentsResponse struct {
	Data       []SearchResult `json:"data"`
	Pagination Pagination     `json:"pagination"`
}

// ListCollectionsRequest represents a request to list collections
type ListCollectionsRequest struct {
	Query    string `json:"query,omitempty"`
	Archived bool   `json:"archived,omitempty"`
	ListOnly bool   `json:"listOnly,omitempty"`
	Offset   int    `json:"offset,omitempty"`
	Limit    int    `json:"limit,omitempty"`
}

// ListCollectionsResponse represents a response from listing collections
type ListCollectionsResponse struct {
	Data       []Collection `json:"data"`
	Pagination Pagination   `json:"pagination"`
}

// Pagination represents pagination information
type Pagination struct {
	Offset int `json:"offset"`
	Limit  int `json:"limit"`
	Total  int `json:"total"`
}

// Policy represents a permission policy
type Policy struct {
	ID     string `json:"id"`
	Read   bool   `json:"read,omitempty"`
	Update bool   `json:"update,omitempty"`
	Delete bool   `json:"delete,omitempty"`
}

// --- Auth (auth.info) ---

// AuthUser represents the current user in auth.info response
type AuthUser struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email,omitempty"`
	Role  string `json:"role,omitempty"`
}

// AuthTeam represents the team in auth.info response
type AuthTeam struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	AvatarURL string `json:"avatarUrl,omitempty"`
}

// AuthGroup represents a group in auth.info response
type AuthGroup struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// AuthInfoData is the data payload of auth.info
type AuthInfoData struct {
	User               AuthUser   `json:"user"`
	Team               AuthTeam   `json:"team"`
	CollaborationToken string     `json:"collaborationToken,omitempty"`
	Groups             []AuthGroup `json:"groups,omitempty"`
}

// AuthInfoResponse represents a response from auth.info
type AuthInfoResponse struct {
	Data AuthInfoData `json:"data"`
}

// --- Collections.documents (tree) & collections.info ---

// NavigationNode represents a node in the collection document tree (collections.documents)
type NavigationNode struct {
	ID       string           `json:"id"`
	Title    string           `json:"title"`
	URL      string           `json:"url,omitempty"`
	Children []NavigationNode `json:"children,omitempty"`
}

// GetCollectionDocumentsRequest represents a request to get collection document tree
type GetCollectionDocumentsRequest struct {
	ID string `json:"id"`
}

// GetCollectionDocumentsResponse represents a response from collections.documents
type GetCollectionDocumentsResponse struct {
	Data []NavigationNode `json:"data"`
}

// GetCollectionRequest represents a request to get a single collection (collections.info)
type GetCollectionRequest struct {
	ID string `json:"id"`
}

// GetCollectionResponse represents a response from collections.info
type GetCollectionResponse struct {
	Data     Collection `json:"data"`
	Policies []Policy   `json:"policies,omitempty"`
}

// --- Phase 2: Document lifecycle (delete, archive, restore, move, unpublish, export) ---

// DeleteDocumentRequest represents a request to delete a document
type DeleteDocumentRequest struct {
	ID        string `json:"id"`
	Permanent bool   `json:"permanent,omitempty"`
}

// DeleteDocumentResponse represents a response from documents.delete
type DeleteDocumentResponse struct {
	Success bool `json:"success"`
}

// ArchiveDocumentRequest represents a request to archive a document
type ArchiveDocumentRequest struct {
	ID string `json:"id"`
}

// ArchiveDocumentResponse represents a response from documents.archive
type ArchiveDocumentResponse struct {
	Data     Document `json:"data"`
	Policies []Policy `json:"policies,omitempty"`
}

// RestoreDocumentRequest represents a request to restore a document
type RestoreDocumentRequest struct {
	ID         string `json:"id"`
	RevisionID string `json:"revisionId,omitempty"`
}

// RestoreDocumentResponse represents a response from documents.restore
type RestoreDocumentResponse struct {
	Data     Document `json:"data"`
	Policies []Policy `json:"policies,omitempty"`
}

// MoveDocumentRequest represents a request to move a document
type MoveDocumentRequest struct {
	ID               string `json:"id"`
	CollectionID     string `json:"collectionId,omitempty"`
	ParentDocumentID string `json:"parentDocumentId,omitempty"`
}

// MoveDocumentResponse represents a response from documents.move
type MoveDocumentResponse struct {
	Data struct {
		Documents   []Document   `json:"documents"`
		Collections []Collection `json:"collections"`
	} `json:"data"`
	Policies []Policy `json:"policies,omitempty"`
}

// UnpublishDocumentRequest represents a request to unpublish a document
type UnpublishDocumentRequest struct {
	ID string `json:"id"`
}

// UnpublishDocumentResponse represents a response from documents.unpublish
type UnpublishDocumentResponse struct {
	Data     Document `json:"data"`
	Policies []Policy `json:"policies,omitempty"`
}

// ExportDocumentRequest represents a request to export a document as Markdown
type ExportDocumentRequest struct {
	ID string `json:"id"`
}

// ExportDocumentResponse represents a response from documents.export (data is raw Markdown string)
type ExportDocumentResponse struct {
	Data string `json:"data"`
}

// --- Phase 3: Collection CRUD & Shares ---

// CreateCollectionRequest represents a request to create a collection
type CreateCollectionRequest struct {
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
	Permission  string `json:"permission,omitempty"` // read, read_write
	Icon        string `json:"icon,omitempty"`
	Color       string `json:"color,omitempty"`
	Sharing     bool   `json:"sharing,omitempty"`
}

// CreateCollectionResponse represents a response from collections.create
type CreateCollectionResponse struct {
	Data     Collection `json:"data"`
	Policies []Policy   `json:"policies,omitempty"`
}

// UpdateCollectionRequest represents a request to update a collection
type UpdateCollectionRequest struct {
	ID          string `json:"id"`
	Name        string `json:"name,omitempty"`
	Description string `json:"description,omitempty"`
	Permission  string `json:"permission,omitempty"`
	Icon        string `json:"icon,omitempty"`
	Color       string `json:"color,omitempty"`
	Sharing     bool   `json:"sharing,omitempty"`
}

// UpdateCollectionResponse represents a response from collections.update
type UpdateCollectionResponse struct {
	Data     Collection `json:"data"`
	Policies []Policy   `json:"policies,omitempty"`
}

// DeleteCollectionRequest represents a request to delete a collection
type DeleteCollectionRequest struct {
	ID string `json:"id"`
}

// DeleteCollectionResponse represents a response from collections.delete
type DeleteCollectionResponse struct {
	Success bool `json:"success"`
}

// Share represents a document share
type Share struct {
	ID        string `json:"id"`
	DocumentID string `json:"documentId,omitempty"`
	Published bool   `json:"published,omitempty"`
	URL       string `json:"url,omitempty"`
}

// ShareInfoRequest represents a request to get a share (shares.info)
type ShareInfoRequest struct {
	ID         string `json:"id,omitempty"`
	DocumentID string `json:"documentId,omitempty"`
}

// ShareInfoResponse represents a response from shares.info
type ShareInfoResponse struct {
	Data     Share   `json:"data"`
	Policies []Policy `json:"policies,omitempty"`
}

// ShareListRequest represents a request to list shares
type ShareListRequest struct {
	Query    string `json:"query,omitempty"`
	Offset   int    `json:"offset,omitempty"`
	Limit    int    `json:"limit,omitempty"`
	Sort     string `json:"sort,omitempty"`
	Direction string `json:"direction,omitempty"`
}

// ShareListResponse represents a response from shares.list
type ShareListResponse struct {
	Data       []Share    `json:"data"`
	Policies   []Policy   `json:"policies,omitempty"`
	Pagination Pagination `json:"pagination"`
}

// ShareCreateRequest represents a request to create a share
type ShareCreateRequest struct {
	DocumentID string `json:"documentId"`
}

// ShareCreateResponse represents a response from shares.create
type ShareCreateResponse struct {
	Data     Share   `json:"data"`
	Policies []Policy `json:"policies,omitempty"`
}

// ShareUpdateRequest represents a request to update a share (e.g. published)
type ShareUpdateRequest struct {
	ID        string `json:"id"`
	Published bool   `json:"published"`
}

// ShareUpdateResponse represents a response from shares.update
type ShareUpdateResponse struct {
	Data     Share   `json:"data"`
	Policies []Policy `json:"policies,omitempty"`
}

// ShareRevokeRequest represents a request to revoke a share
type ShareRevokeRequest struct {
	ID string `json:"id"`
}

// ShareRevokeResponse represents a response from shares.revoke
type ShareRevokeResponse struct {
	Success bool `json:"success"`
}

// --- Phase 4: Drafts, Viewed, Import, Templatize, Revisions, Comments, Users, Groups, FileOp ---

// ListDraftsRequest represents a request to list draft documents
type ListDraftsRequest struct {
	CollectionID string `json:"collectionId,omitempty"`
	DateFilter   string `json:"dateFilter,omitempty"` // day, week, month, year
	Offset       int    `json:"offset,omitempty"`
	Limit        int    `json:"limit,omitempty"`
	Sort         string `json:"sort,omitempty"`
	Direction    string `json:"direction,omitempty"`
}

// ListDraftsResponse represents a response from documents.drafts
type ListDraftsResponse struct {
	Data       []Document   `json:"data"`
	Policies   []Policy     `json:"policies,omitempty"`
	Pagination Pagination   `json:"pagination"`
}

// ListViewedRequest represents a request to list recently viewed documents
type ListViewedRequest struct {
	Offset    int    `json:"offset,omitempty"`
	Limit     int    `json:"limit,omitempty"`
	Sort      string `json:"sort,omitempty"`
	Direction string `json:"direction,omitempty"`
}

// ListViewedResponse represents a response from documents.viewed
type ListViewedResponse struct {
	Data       []Document   `json:"data"`
	Policies   []Policy     `json:"policies,omitempty"`
	Pagination Pagination   `json:"pagination"`
}

// TemplatizeDocumentRequest represents a request to create a template from a document
type TemplatizeDocumentRequest struct {
	ID string `json:"id"`
}

// TemplatizeDocumentResponse represents a response from documents.templatize
type TemplatizeDocumentResponse struct {
	Data     Document `json:"data"`
	Policies []Policy `json:"policies,omitempty"`
}

// Revision represents a document revision
type Revision struct {
	ID         string     `json:"id"`
	DocumentID string     `json:"documentId,omitempty"`
	Title      string     `json:"title,omitempty"`
	Text       string     `json:"text,omitempty"`
	CreatedAt  *time.Time `json:"createdAt,omitempty"`
	CreatedBy  *User      `json:"createdBy,omitempty"`
}

// GetRevisionRequest represents a request to get a revision
type GetRevisionRequest struct {
	ID string `json:"id"`
}

// GetRevisionResponse represents a response from revisions.info
type GetRevisionResponse struct {
	Data Revision `json:"data"`
}

// ListRevisionsRequest represents a request to list document revisions
type ListRevisionsRequest struct {
	DocumentID string `json:"documentId"`
	Offset     int    `json:"offset,omitempty"`
	Limit      int    `json:"limit,omitempty"`
	Sort       string `json:"sort,omitempty"`
	Direction  string `json:"direction,omitempty"`
}

// ListRevisionsResponse represents a response from revisions.list
type ListRevisionsResponse struct {
	Data       []Revision `json:"data"`
	Pagination Pagination `json:"pagination"`
}

// Comment represents a document comment
type Comment struct {
	ID               string     `json:"id"`
	DocumentID       string     `json:"documentId,omitempty"`
	ParentCommentID  string     `json:"parentCommentId,omitempty"`
	Data             interface{} `json:"data,omitempty"`
	Text             string     `json:"text,omitempty"`
	CreatedAt        *time.Time `json:"createdAt,omitempty"`
	CreatedBy        *User      `json:"createdBy,omitempty"`
	UpdatedAt        *time.Time `json:"updatedAt,omitempty"`
	UpdatedBy        *User      `json:"updatedBy,omitempty"`
}

// CreateCommentRequest represents a request to create a comment
type CreateCommentRequest struct {
	DocumentID       string      `json:"documentId"`
	ParentCommentID  string      `json:"parentCommentId,omitempty"`
	Data             interface{} `json:"data,omitempty"`
	Text             string      `json:"text,omitempty"`
}

// CreateCommentResponse represents a response from comments.create
type CreateCommentResponse struct {
	Data Comment `json:"data"`
}

// GetCommentRequest represents a request to get a comment
type GetCommentRequest struct {
	ID               string `json:"id"`
	IncludeAnchorText bool   `json:"includeAnchorText,omitempty"`
}

// GetCommentResponse represents a response from comments.info
type GetCommentResponse struct {
	Data     Comment `json:"data"`
	Policies []Policy `json:"policies,omitempty"`
}

// UpdateCommentRequest represents a request to update a comment
type UpdateCommentRequest struct {
	ID   string      `json:"id"`
	Data interface{} `json:"data"`
}

// UpdateCommentResponse represents a response from comments.update
type UpdateCommentResponse struct {
	Data     Comment `json:"data"`
	Policies []Policy `json:"policies,omitempty"`
}

// DeleteCommentRequest represents a request to delete a comment
type DeleteCommentRequest struct {
	ID string `json:"id"`
}

// DeleteCommentResponse represents a response from comments.delete
type DeleteCommentResponse struct {
	Success bool `json:"success"`
}

// ListCommentsRequest represents a request to list comments
type ListCommentsRequest struct {
	DocumentID       string `json:"documentId,omitempty"`
	CollectionID     string `json:"collectionId,omitempty"`
	IncludeAnchorText bool  `json:"includeAnchorText,omitempty"`
	Offset           int   `json:"offset,omitempty"`
	Limit            int   `json:"limit,omitempty"`
	Sort             string `json:"sort,omitempty"`
	Direction        string `json:"direction,omitempty"`
}

// ListCommentsResponse represents a response from comments.list
type ListCommentsResponse struct {
	Data       []Comment  `json:"data"`
	Policies   []Policy   `json:"policies,omitempty"`
	Pagination Pagination `json:"pagination"`
}

// GetUserRequest represents a request to get a user
type GetUserRequest struct {
	ID string `json:"id"`
}

// GetUserResponse represents a response from users.info
type GetUserResponse struct {
	Data     User    `json:"data"`
	Policies []Policy `json:"policies,omitempty"`
}

// ListUsersRequest represents a request to list users
type ListUsersRequest struct {
	Query    string `json:"query,omitempty"`
	Filter   string `json:"filter,omitempty"` // all, invited, active, suspended
	Role     string `json:"role,omitempty"`
	Offset   int    `json:"offset,omitempty"`
	Limit    int    `json:"limit,omitempty"`
	Sort     string `json:"sort,omitempty"`
	Direction string `json:"direction,omitempty"`
}

// ListUsersResponse represents a response from users.list
type ListUsersResponse struct {
	Data       []User     `json:"data"`
	Policies   []Policy   `json:"policies,omitempty"`
	Pagination Pagination `json:"pagination"`
}

// DocumentUsersRequest represents a request to list document users
type DocumentUsersRequest struct {
	ID    string `json:"id"`
	Query string `json:"query,omitempty"`
}

// DocumentUsersResponse represents a response from documents.users
type DocumentUsersResponse struct {
	Data       []User     `json:"data"`
	Pagination Pagination `json:"pagination,omitempty"`
	Policies   []Policy   `json:"policies,omitempty"`
}

// Membership represents a membership
type Membership struct {
	ID         string `json:"id"`
	UserID     string `json:"userId,omitempty"`
	DocumentID string `json:"documentId,omitempty"`
	Permission string `json:"permission,omitempty"`
}

// DocumentMembershipsRequest represents a request to list document memberships
type DocumentMembershipsRequest struct {
	ID    string `json:"id"`
	Query string `json:"query,omitempty"`
}

// DocumentMembershipsResponse represents a response from documents.memberships
type DocumentMembershipsResponse struct {
	Data struct {
		Users       []User       `json:"users"`
		Memberships []Membership `json:"memberships"`
	} `json:"data"`
	Pagination Pagination `json:"pagination,omitempty"`
	Policies   []Policy   `json:"policies,omitempty"`
}

// AddDocumentUserRequest represents a request to add a user to a document
type AddDocumentUserRequest struct {
	ID         string `json:"id"`
	UserID     string `json:"userId"`
	Permission string `json:"permission,omitempty"`
}

// AddDocumentUserResponse represents a response from documents.add_user
type AddDocumentUserResponse struct {
	Data struct {
		Users       []User       `json:"users"`
		Memberships []Membership `json:"memberships"`
	} `json:"data"`
}

// RemoveDocumentUserRequest represents a request to remove a user from a document
type RemoveDocumentUserRequest struct {
	ID     string `json:"id"`
	UserID string `json:"userId"`
}

// RemoveDocumentUserResponse represents a response from documents.remove_user
type RemoveDocumentUserResponse struct {
	Success bool `json:"success"`
}

// Group represents a group
type Group struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// GetGroupRequest represents a request to get a group
type GetGroupRequest struct {
	ID string `json:"id"`
}

// GetGroupResponse represents a response from groups.info
type GetGroupResponse struct {
	Data     Group   `json:"data"`
	Policies []Policy `json:"policies,omitempty"`
}

// ListGroupsRequest represents a request to list groups
type ListGroupsRequest struct {
	UserID     string `json:"userId,omitempty"`
	ExternalID string `json:"externalId,omitempty"`
	Query      string `json:"query,omitempty"`
	Offset     int    `json:"offset,omitempty"`
	Limit      int    `json:"limit,omitempty"`
	Sort       string `json:"sort,omitempty"`
	Direction  string `json:"direction,omitempty"`
}

// ListGroupsResponse represents a response from groups.list
type ListGroupsResponse struct {
	Data       struct {
		Groups            []Group `json:"groups"`
		GroupMemberships  interface{} `json:"groupMemberships,omitempty"`
	} `json:"data"`
	Policies   []Policy   `json:"policies,omitempty"`
	Pagination Pagination `json:"pagination"`
}

// FileOperation represents a file operation (export/import job)
type FileOperation struct {
	ID        string  `json:"id"`
	Type      string  `json:"type"` // export, import
	State     string  `json:"state,omitempty"`
	Progress  float64 `json:"progress,omitempty"`
	Error     string  `json:"error,omitempty"`
	URL       string  `json:"url,omitempty"`
	Size      int64   `json:"size,omitempty"`
}

// GetFileOperationRequest represents a request to get a file operation
type GetFileOperationRequest struct {
	ID string `json:"id"`
}

// GetFileOperationResponse represents a response from fileOperations.info
type GetFileOperationResponse struct {
	Data FileOperation `json:"data"`
}

// ListFileOperationsRequest represents a request to list file operations
type ListFileOperationsRequest struct {
	Type      string `json:"type"` // export, import
	Offset    int    `json:"offset,omitempty"`
	Limit     int    `json:"limit,omitempty"`
	Sort      string `json:"sort,omitempty"`
	Direction string `json:"direction,omitempty"`
}

// ListFileOperationsResponse represents a response from fileOperations.list
type ListFileOperationsResponse struct {
	Data       []FileOperation `json:"data"`
	Pagination Pagination      `json:"pagination"`
}

// ExportCollectionRequest represents a request to export a collection
type ExportCollectionRequest struct {
	ID     string `json:"id"`
	Format string `json:"format,omitempty"` // outline-markdown, json, html
}

// ExportCollectionResponse represents a response from collections.export
type ExportCollectionResponse struct {
	Data struct {
		FileOperation FileOperation `json:"fileOperation"`
	} `json:"data"`
}

// ExportAllCollectionsRequest represents a request to export all collections
type ExportAllCollectionsRequest struct {
	Format             string `json:"format,omitempty"`
	IncludeAttachments bool   `json:"includeAttachments,omitempty"`
	IncludePrivate     bool   `json:"includePrivate,omitempty"`
}

// ExportAllCollectionsResponse represents a response from collections.export_all
type ExportAllCollectionsResponse struct {
	Data struct {
		FileOperation FileOperation `json:"fileOperation"`
	} `json:"data"`
}
