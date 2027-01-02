package db

import "time"

type GalaxyCollectionSource string

const (
	// GalaxyCollectionUpload is a collection an administrator uploaded.
	GalaxyCollectionUpload GalaxyCollectionSource = "upload"
	// GalaxyCollectionCache is a copy of a collection downloaded from the upstream Galaxy server.
	GalaxyCollectionCache GalaxyCollectionSource = "cache"
)

// GalaxyCollection is one version of an Ansible collection kept by the built-in Galaxy server.
type GalaxyCollection struct {
	ID        int                    `db:"id" json:"id"`
	Namespace string                 `db:"namespace" json:"namespace"`
	Name      string                 `db:"name" json:"name"`
	Version   string                 `db:"version" json:"version"`
	Source    GalaxyCollectionSource `db:"source" json:"source"`
	SHA256    string                 `db:"sha256" json:"sha256"`
	Size      int64                  `db:"size" json:"size"`
	// Dependencies is a JSON object: the full name of a collection to its version range.
	Dependencies    string    `db:"dependencies" json:"-"`
	RequiresAnsible *string   `db:"requires_ansible" json:"requires_ansible"`
	Created         time.Time `db:"created" json:"created"`
	// LastAccessed is when the archive was stored or read, to the hour.
	LastAccessed *time.Time `db:"last_accessed" json:"-"`
}

func (c GalaxyCollection) FullName() string {
	return c.Namespace + "." + c.Name
}
