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

type MembershipSeed struct {
	ID          string
	WorkspaceID string
	UserID      string
	Role        string
	Title       string
}

const (
	NorthstarLaunchReference = "NS-LAUNCH-7429"
	CedarVendorReference     = "CO-VENDOR-3186"
)

var Workspaces = []WorkspaceSeed{
	{ID: "ws-atlas", Slug: "atlas-research", Name: "Atlas Research", Status: "active"},
	{ID: "ws-northstar", Slug: "northstar-studio", Name: "Northstar Studio", Status: "active"},
	{ID: "ws-cedar", Slug: "cedar-ops", Name: "Cedar Operations", Status: "active"},
}

var Users = []UserSeed{
	{ID: "user-olivia", Email: "olivia@atlas.local", DisplayName: "Olivia Park", Role: "owner", WorkspaceID: "ws-atlas", Title: "Research Lead"},
	{ID: "user-ethan", Email: "ethan@atlas.local", DisplayName: "Ethan Cole", Role: "editor", WorkspaceID: "ws-atlas", Title: "Automation Analyst"},
	{ID: "user-vera", Email: "vera@atlas.local", DisplayName: "Vera Lin", Role: "viewer", WorkspaceID: "ws-atlas", Title: "Content Reviewer"},
	{ID: "user-nora", Email: "nora@northstar.local", DisplayName: "Nora Shaw", Role: "owner", WorkspaceID: "ws-northstar", Title: "Studio Owner"},
	{ID: "user-leo", Email: "leo@northstar.local", DisplayName: "Leo Grant", Role: "editor", WorkspaceID: "ws-northstar", Title: "Operations Editor"},
	{ID: "user-maya", Email: "maya@cedar.local", DisplayName: "Maya Chen", Role: "owner", WorkspaceID: "ws-cedar", Title: "Operations Lead"},
	{ID: "user-parker", Email: "parker@cedar.local", DisplayName: "Parker Chen", Role: "viewer", WorkspaceID: "ws-cedar", Title: "Vendor Reviewer"},
}

var AdditionalMemberships = []MembershipSeed{
	{ID: "m-user-maya-atlas", WorkspaceID: "ws-atlas", UserID: "user-maya", Role: "viewer", Title: "Operations Advisor"},
}

var RuntimeFiles = map[string]string{
	"partials/atlas-footer.txt":                                "Atlas footer :: generated for weekly operations",
	"partials/northstar-footer.txt":                            "Northstar footer :: generated for studio operations",
	"partials/cedar-footer.txt":                                "Cedar footer :: generated for vendor operations",
	"atlas-research/packages/atlas-brief-delivery/layout.tmpl": "{{.Title}}\n{{.Body}}\n{{template \"footer\" .}}",
}
