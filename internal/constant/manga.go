package constant

type MangaSourceID int

type MangaSource struct {
	ID   MangaSourceID
	Host string
}

var (
	MangaDex MangaSource = MangaSource{
		ID:   1,
		Host: "https://api.mangadex.org",
	}

	MangaKatana MangaSource = MangaSource{
		ID:   2,
		Host: "https://mangakatana.com",
	}
)

const (
	MangaDexCoverPath = "https://uploads.mangadex.org/covers/%v/%v"
)
