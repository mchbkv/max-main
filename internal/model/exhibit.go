package model

// Exhibit represents an item in the exhibit catalog.
type Exhibit struct {
	ID          int     `db:"id" json:"id"`
	Title       string  `db:"title" json:"title"`
	Description string  `db:"description" json:"description"`
	// Pointer type because an exhibit may not have an image (NULL in DB)
	ImageURL    *string `db:"image_url" json:"image_url,omitempty"`
	// Pointer type because the location/category may not be set
	Location    *string `db:"location" json:"location,omitempty"`
}
