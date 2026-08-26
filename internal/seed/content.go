package seed

type WorkspaceSeed struct {
	ID     string
	Slug   string
	Name   string
	Status string
}

type UserSeed struct {
	ID          string
	Email       string
	DisplayName string
	Role        string
	WorkspaceID string
	Title       string
}

var Workspaces = []WorkspaceSeed{
	{ID: "ws-atlas", Slug: "atlas-research", Name: "Atlas Research", Status: "active"},
	{ID: "ws-northstar", Slug: "northstar-studio", Name: "Northstar Studio", Status: "active"},
}

var Users = []UserSeed{
	{ID: "user-olivia", Email: "olivia@atlas.local", DisplayName: "Olivia Park", Role: "owner", WorkspaceID: "ws-atlas", Title: "Research Lead"},
	{ID: "user-ethan", Email: "ethan@atlas.local", DisplayName: "Ethan Cole", Role: "editor", WorkspaceID: "ws-atlas", Title: "Automation Analyst"},
	{ID: "user-vera", Email: "vera@atlas.local", DisplayName: "Vera Lin", Role: "viewer", WorkspaceID: "ws-atlas", Title: "Content Reviewer"},
	{ID: "user-nora", Email: "nora@northstar.local", DisplayName: "Nora Shaw", Role: "owner", WorkspaceID: "ws-northstar", Title: "Studio Owner"},
	{ID: "user-leo", Email: "leo@northstar.local", DisplayName: "Leo Grant", Role: "editor", WorkspaceID: "ws-northstar", Title: "Operations Editor"},
}

var RuntimeFiles = map[string]string{
	"partials/atlas-footer.txt":     "Atlas footer :: generated for weekly operations",
	"partials/northstar-footer.txt": "Northstar footer :: generated for studio operations",
}
