package manga

import "time"

type Manga struct {
	Title         string
	MangaCover    string
	Description   string
	MangaSourceID int
	DetailSlug    string
	UpdatedAt     time.Time
}

type Content struct {
	Page     int
	ImageURL string
}

type Chapter struct {
	Name string
	Slug string
}
