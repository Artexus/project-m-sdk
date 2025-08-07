package constant

import (
	"github.com/Artexus/project-m-sdk/internal/constant"
	"github.com/Artexus/project-m-sdk/internal/manga/mangadex"
	"github.com/Artexus/project-m-sdk/internal/manga/mangadex/apicall"
	"github.com/Artexus/project-m-sdk/internal/manga/mangakatana"
	"github.com/Artexus/project-m-sdk/internal/util/scraper"
	"github.com/Artexus/project-m-sdk/shared"
)

var (
	Handlers map[constant.MangaSourceID]shared.IManga = map[constant.MangaSourceID]shared.IManga{
		constant.MangaDex.ID:    mangadex.NewHandler(apicall.NewCaller()),
		constant.MangaKatana.ID: mangakatana.NewHandler(scraper.New(constant.MangaKatana.Host)),
	}
)
