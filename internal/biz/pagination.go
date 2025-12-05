package biz

// ListParams defines common pagination parameters for list queries.
// It should be embedded in specific list parameter structs.
type ListParams struct {
	Page     int32
	PageSize int32
}

// SetDefaults applies default values for pagination when they are not provided.
func (p *ListParams) SetDefaults() {
	if p.Page <= 0 {
		p.Page = 1
	}
	if p.PageSize <= 0 {
		p.PageSize = 20
	}
}
