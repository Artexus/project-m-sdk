package mangadex

import (
	"fmt"

	"github.com/Artexus/project-m-sdk/internal/constant"
	"github.com/Artexus/project-m-sdk/internal/manga/mangadex/apicall"
	"github.com/Artexus/project-m-sdk/shared/entity/manga"
	"github.com/pkg/errors"
)

type Handler struct {
	client apicall.IMangaDexAPI
}

func NewHandler(client apicall.IMangaDexAPI) *Handler {
	return &Handler{
		client: client,
	}
}

func (h Handler) Timeline(page int) (responses []manga.Manga, err error) {
	responses = make([]manga.Manga, 0)
	timeline, err := h.client.GetTimeline(page)
	if err != nil {
		err = errors.Wrap(err, "mangadex api: get timeline")
		return
	}

	coverArtIDs := []string{}
	for _, r := range timeline {
		coverArtIDs = append(coverArtIDs, r.CoverArtID)
	}

	coverArts, err := h.client.GetCoverArt(coverArtIDs)
	if err != nil {
		err = errors.Wrap(err, "mangadex api: get cover art")
	}

	mapCoverArt := make(map[string]string, 0)
	for _, v := range coverArts {
		mapCoverArt[v.ID] = v.Filename
	}

	for _, v := range timeline {
		responses = append(responses, manga.Manga{
			Title:         v.Title,
			MangaCover:    fmt.Sprintf(constant.MangaDexCoverPath, v.ID, mapCoverArt[v.CoverArtID]),
			Description:   v.Description,
			MangaSourceID: int(constant.MangaDex.ID),
			DetailSlug:    v.ID,
		})
	}

	return
}

func (h Handler) GetChapter(slug string) (responses []manga.Chapter, err error) {
	responses = make([]manga.Chapter, 0)
	chapters, err := h.client.GetChapterFeed(slug)
	if err != nil {
		err = errors.Wrap(err, "mangadex api: get chapter feed")
		return
	}

	for i := range chapters {
		responses = append(responses, manga.Chapter{
			Name: chapters[i].ChapterName,
			Slug: chapters[i].ID,
		})
	}

	return
}

func (h Handler) GetContent(slug string) (responses []manga.Content, err error) {
	contents, err := h.client.GetContent(slug)
	if err != nil {
		err = errors.Wrap(err, "mangadex api: get content")
		return
	}

	for i := range contents {
		responses = append(responses, manga.Content{
			Page:     i + 1,
			ImageURL: contents[i].URL,
		})
	}

	return
}
