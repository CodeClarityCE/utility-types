package knowledge

import (
	"time"

	"github.com/google/uuid"
	"github.com/uptrace/bun"
)

type Package struct {
	bun.BaseModel `bun:"table:package,alias:p"`
	Id            uuid.UUID `bun:",pk,autoincrement,type:uuid,default:uuid_generate_v4()"`
	Name          string    `bun:"name"`
	Language      string    `bun:"language"`
	Description   string    `bun:"description"`
	Homepage      string    `bun:"homepage"`
	LatestVersion string    `bun:"latest_version"`
	Versions      []Version `bun:"versions,rel:has-many,join:id=package_id"`
	// Time is the latest version's release time; null when the registry gives none.
	Time time.Time `bun:"time,nullzero"`
	// FetchedAt is when the row was last downloaded from the registry; null when never fetched.
	FetchedAt time.Time      `bun:"fetched_at,nullzero"`
	Keywords  []string       `bun:"keywords"`
	Source    Source         `bun:"source"`
	License   string         `json:"license"`
	Licenses  []LicenseNpm   `json:"licenses"`
	Extra     map[string]any `bun:"extra"`
}

type LicenseNpm struct {
	Type string `json:"type"`
	Url  string `json:"url"`
}

type Source struct {
	Url  string `json:"Url"`
	Type string `json:"Type"`
}

type Version struct {
	bun.BaseModel   `bun:"table:version,alias:v"`
	Id              uuid.UUID         `bun:",pk,autoincrement,type:uuid,default:uuid_generate_v4()"`
	PackageID       uuid.UUID         `bun:"package_id,type:uuid"`
	Version         string            `bun:"version"`
	Dependencies    map[string]string `bun:"dependencies"`
	DevDependencies map[string]string `bun:"dev_dependencies"`
	Extra           map[string]any    `bun:"extra"`
	CreatedAt       time.Time         `bun:"created_at"`
	UpdatedAt       time.Time         `bun:"updated_at"`
}

type VersionEdge struct{}
