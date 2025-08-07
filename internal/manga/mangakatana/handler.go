package mangakatana

import (
	"fmt"
	"strings"

	"github.com/Artexus/project-m-sdk/internal/constant"
	"github.com/Artexus/project-m-sdk/internal/util/scraper"
	"github.com/Artexus/project-m-sdk/shared/entity/manga"
	"github.com/gocolly/colly"
)

type Handler struct {
	Collector scraper.Collector
}

func NewHandler(collector scraper.Collector) *Handler {
	return &Handler{
		Collector: collector,
	}
}

func (h Handler) Timeline(page int) (responses []manga.Manga, err error) {
	responses = make([]manga.Manga, 0)
	h.Collector.OnHTML("#wrap_content #book_list", func(h *colly.HTMLElement) {
		h.ForEach(".item", func(i int, h *colly.HTMLElement) {
			a := h.DOM.Find(".title a")
			image, _ := h.DOM.Find("div.wrap_img img").Attr("src")

			splt := strings.Split(a.AttrOr("href", ""), "/")
			m := manga.Manga{
				Title:       a.Text(),
				MangaCover:  image,
				Description: h.DOM.Find(".summary").Text(),
				DetailSlug:  splt[len(splt)-1],
			}

			responses = append(responses, m)
		})
	})

	h.Collector.Visit(fmt.Sprintf("page/%d", page))
	return
}

func (h Handler) GetChapter(slug string) (responses []manga.Chapter, err error) {
	responses = make([]manga.Chapter, 0)
	h.Collector.OnHTML("#single_book", func(h *colly.HTMLElement) {
		h.ForEach(".chapters .chapter", func(i int, h *colly.HTMLElement) {
			a := h.DOM.Find("a")
			responses = append(responses, manga.Chapter{
				Name: a.Text(),
				Slug: strings.Replace(a.AttrOr("href", ""), constant.MangaKatana.Host+"/manga/", "", 1),
			})
		})
	})

	h.Collector.Visit(fmt.Sprintf("manga/%v", slug))
	return
}

func (h Handler) GetContent(slug string) (responses []manga.Content, err error) {
	responses = make([]manga.Content, 0)

	page, _ := h.Collector.Page(fmt.Sprintf("manga/%v", slug))
	images := page.MustElements(".wrap_img img")
	c := 1
	for _, img := range images {
		var src *string
		src, err = img.Attribute("data-src")
		if err != nil {
			return
		}

		responses = append(responses, manga.Content{
			ImageURL: *src,
			Page:     c,
		})

		c++
	}

	page.MustClose()
	return
}
