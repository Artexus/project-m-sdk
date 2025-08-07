package scraper

import (
	"fmt"

	"github.com/go-rod/rod"
	"github.com/gocolly/colly"
)

type Collector struct {
	host      string
	collector *colly.Collector
	rod       *rod.Browser
}

func New(host string) Collector {
	return Collector{
		host:      host,
		collector: colly.NewCollector(),
		rod:       rod.New().MustConnect(),
	}
}

func (c *Collector) OnHTML(selector string, callback colly.HTMLCallback) {
	c.collector.OnHTML(selector, callback)
}

func (c *Collector) Visit(path string) error {
	return c.collector.Visit(fmt.Sprintf("%v/%v", c.host, path))
}

func (c *Collector) Page(path string) (page *rod.Page, err error) {
	page = c.rod.MustPage(fmt.Sprintf("%v/%v", c.host, path))
	page.MustWaitLoad()

	return
}
