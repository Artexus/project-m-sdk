package shared

import "github.com/Artexus/project-m-sdk/shared/entity/manga"

type IManga interface {
	// Get Timeline gets latest updated chapter
	Timeline(page int) (responses []manga.Manga, err error)

	// Get List of Chapters
	GetChapter(slug string) (responses []manga.Chapter, err error)

	// Get Chapter Contents
	GetContent(slug string) (responses []manga.Content, err error)
}
