package apicall

import (
	"encoding/json"
	"fmt"
	"strconv"
	"time"

	"github.com/Artexus/project-m-sdk/internal/constant"
	"github.com/Artexus/project-m-sdk/internal/util/rest"
)

type caller struct {
	client *rest.Client
	host   string
}

type IMangaDexAPI interface {
	GetTimeline(page int) (responses []GetTimelineResponse, err error)
	GetCoverArt(ids []string) (responses []GetCoverArtResponse, err error)
	GetChapterFeed(mangaID string) (responses []GetChapterFeedResponse, err error)
	GetContent(chapterID string) (responses []GetContentResponse, err error)
}

func NewCaller() IMangaDexAPI {
	return caller{
		client: rest.NewClient(),
		host:   constant.MangaDex.Host,
	}
}

type Response struct {
	Response string          `json:"response"`
	Data     json.RawMessage `json:"data"`
}

type GetTimelineResponse struct {
	ID          string    `json:"id"`
	AuthorID    string    `json:"author_id"`
	CoverArtID  string    `json:"cover_art_id"`
	Type        string    `json:"type"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func (c caller) GetTimeline(page int) (responses []GetTimelineResponse, err error) {
	responses = make([]GetTimelineResponse, 0)
	params := make([][]string, 0)
	body, err := c.client.Get(rest.Request{
		URL:    fmt.Sprintf("%v/manga", c.host),
		Params: append(params, []string{"limit", strconv.Itoa(10)}, []string{"offset", strconv.Itoa((page - 1) * 10)}, []string{"order[latestUploadedChapter]", "desc"}, []string{"hasAvailableChapters", "true"}, []string{"availableTranslatedLanguage[]", "en"}, []string{"hasAvailableChapters", "true"}),
	})
	if err != nil {
		return
	}

	respJSON := Response{}
	_ = json.Unmarshal(body, &respJSON)

	type Relationship struct {
		ID   string `json:"id"`
		Type string `json:"type"`
	}

	type Attributes struct {
		Title       map[string]string `json:"title"`
		Description map[string]string `json:"description"`
		UpdatedAt   time.Time         `json:"updated_at"`
	}

	type Data struct {
		ID            string         `json:"id"`
		Type          string         `json:"type"`
		Attributes    Attributes     `json:"attributes"`
		Relationships []Relationship `json:"relationships"`
	}

	datas := []Data{}
	json.Unmarshal(respJSON.Data, &datas)

	for _, r := range datas {
		mapRelationship := make(map[string]string, 0)
		for _, relationship := range r.Relationships {
			mapRelationship[relationship.Type] = relationship.ID
		}

		responses = append(responses, GetTimelineResponse{
			ID:          r.ID,
			Type:        r.Type,
			Title:       r.Attributes.Title["en"],
			Description: r.Attributes.Description["en"],
			AuthorID:    mapRelationship["author"],
			CoverArtID:  mapRelationship["cover_art"],
			UpdatedAt:   r.Attributes.UpdatedAt,
		})
	}
	return
}

type GetCoverArtResponse struct {
	ID       string `json:"id"`
	Filename string `json:"filename"`
}

func (c caller) GetCoverArt(ids []string) (responses []GetCoverArtResponse, err error) {
	responses = make([]GetCoverArtResponse, 0)

	params := make([][]string, 0)
	for _, v := range ids {
		params = append(params, []string{"ids[]", v})
	}

	req := rest.Request{
		URL:    fmt.Sprintf("%v/cover", c.host),
		Params: params,
	}

	body, err := c.client.Get(req)
	if err != nil {
		return
	}

	respJSON := Response{}
	_ = json.Unmarshal(body, &respJSON)

	type Attributes struct {
		Filename string `json:"fileName"`
	}

	type Data struct {
		ID         string     `json:"id"`
		Type       string     `json:"type"`
		Attributes Attributes `json:"attributes"`
	}

	datas := []Data{}
	json.Unmarshal(respJSON.Data, &datas)

	for _, v := range datas {
		responses = append(responses, GetCoverArtResponse{
			ID:       v.ID,
			Filename: v.Attributes.Filename,
		})
	}

	return
}

type GetChapterFeedResponse struct {
	ID          string `json:"id"`
	ChapterName string `json:"chapter_name"`
}

func (c caller) GetChapterFeed(mangaID string) (responses []GetChapterFeedResponse, err error) {
	responses = make([]GetChapterFeedResponse, 0)
	req := rest.Request{
		URL: fmt.Sprintf("%v/manga/%v/feed", c.host, mangaID),
		Params: [][]string{
			{"translatedLanguage[]", "en"},
			{"order[chapter]", "desc"},
		},
	}

	body, err := c.client.Get(req)
	if err != nil {
		return
	}

	respJSON := Response{}
	_ = json.Unmarshal(body, &respJSON)

	type Attributes struct {
		Chapter string  `json:"chapter"`
		Title   *string `json:"title"`
	}

	type Data struct {
		ID         string     `json:"id"`
		Type       string     `json:"type"`
		Attributes Attributes `json:"attributes"`
	}

	datas := []Data{}
	json.Unmarshal(respJSON.Data, &datas)

	for _, v := range datas {
		chapter := fmt.Sprintf("Ch. %v", v.Attributes.Chapter)
		if v.Attributes.Title != nil {
			chapter = fmt.Sprintf("%v - %v", chapter, *v.Attributes.Title)
		}

		responses = append(responses, GetChapterFeedResponse{
			ID:          v.ID,
			ChapterName: chapter,
		})
	}
	return
}

type GetContentResponse struct {
	URL string `json:"url"`
}

func (c caller) GetContent(chapterID string) (responses []GetContentResponse, err error) {
	responses = make([]GetContentResponse, 0)
	req := rest.Request{
		URL: fmt.Sprintf("%v/at-home/server/%v", c.host, chapterID),
		Params: [][]string{
			{"forcePort443", "false"},
		},
	}

	body, err := c.client.Get(req)
	if err != nil {
		return
	}

	type Chapter struct {
		Data      []string `json:"data"`
		DataSaver []string `json:"dataSaver"`
		Hash      string   `json:"hash"`
	}

	type Response struct {
		BaseURL  string  `json:"baseUrl"`
		Chapters Chapter `json:"chapter"`
	}

	resp := Response{}
	json.Unmarshal(body, &resp)

	for i := range resp.Chapters.Data {
		responses = append(responses, GetContentResponse{
			URL: resp.BaseURL + "/data/" + resp.Chapters.Hash + "/" + resp.Chapters.Data[i],
		})
	}

	return
}
