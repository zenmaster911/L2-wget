package crawler

import (
	"fmt"
	"log"
	"net/url"
	"strings"
	"sync"

	"github.com/zenmaster911/L2-wget/internal/config"
	"github.com/zenmaster911/L2-wget/pkg/downloader"
	"github.com/zenmaster911/L2-wget/pkg/fetcher"
	"github.com/zenmaster911/L2-wget/pkg/parser"
)

type Crawler struct {
	Config  config.ParseCofig
	Visited sync.Map
	WG      sync.WaitGroup
	Sem     chan struct{}
}

func NewCrawler(cfg config.ParseCofig) *Crawler {
	return &Crawler{
		Config:  cfg,
		Visited: sync.Map{},
		WG:      sync.WaitGroup{},
		Sem:     make(chan struct{}, cfg.Workers),
	}
}

func (c *Crawler) Crawl(targetURL string, depth int) {
	defer c.WG.Done()

	if depth > c.Config.Depth {
		return
	}

	// Нормализуем URL (убираем якоря)
	u, err := url.Parse(targetURL)
	if err != nil {
		return
	}
	u.Fragment = ""
	cleanURL := u.String()

	// Проверяем, были ли мы тут
	if _, loaded := c.Visited.LoadOrStore(cleanURL, true); loaded {
		return
	}

	c.Sem <- struct{}{} // Занимаем слот
	defer func() { <-c.Sem }()

	fmt.Printf("[Depth %d] Скачивание: %s\n", depth, cleanURL)

	data, contentType, err := downloader.Download(cleanURL)
	if err != nil {
		log.Printf("Ошибка загрузки %s: %v", cleanURL, err)
		return
	}

	// Сохраняем файл
	localPath := fetcher.UrlToPath(c.Config.Directory, u)
	err = fetcher.SaveFile(localPath, data)
	if err != nil {
		log.Printf("Ошибка сохранения %s: %v", localPath, err)
		return
	}

	// Если это HTML, парсим ссылки
	if strings.Contains(contentType, "text/html") {
		links := parser.ExtractAndRewriteLinks(data, u)
		for _, link := range links {
			// Рекурсивно идем только по ссылкам того же домена
			linkURL, _ := url.Parse(link)
			if linkURL.Host == c.Config.URL.Host {
				c.WG.Add(1)
				go c.Crawl(link, depth+1)
			} else {
				// Внешние ресурсы (картинки, стили) тоже можно качать,
				// но в данном примере ограничимся одним доменом
			}
		}
	}
}
