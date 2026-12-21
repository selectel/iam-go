package projects

// ListRequest represents query parameters for the GET iam/v1/projects endpoint.
type ListRequest struct {
	// IncludeDeleted adds deleted projects to the response.
	IncludeDeleted bool
	// IncludeRoles adds the roles of the current user to every project.
	IncludeRoles bool
}

// Project represents a project of the account.
type Project struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	Description string   `json:"description"`
	DomainID    string   `json:"domain_id"`
	DomainName  string   `json:"domain_name"`
	IsDeleted   bool     `json:"is_deleted"`
	DeletedAt   string   `json:"deleted_at"`
	Roles       []string `json:"roles"`
}

// ListResponse is a response payload for the GET iam/v1/projects endpoint.
type ListResponse struct {
	Projects []Project `json:"projects"`
}
