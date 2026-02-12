package parser

import (
	"bytes"
	"fmt"
	"log"
	"net/url"
	"strconv"
	"strings"

	"github.com/zenmaster911/L2-wget/internal/config"
	"golang.org/x/net/html"
)

// func Parser(url string, depth int, wg *sync.WaitGroup) {

// 	data, ctype, err := downloader.Download(url, wg)
// 	if err != nil {
// 		log.Printf("data download error from %s: %v", url, err)
// 	}
// 	doc, err := html.P
// }

func ExtractAndRewriteLinks(data []byte, currentURL *url.URL) []string {
	var links []string
	doc, err := html.Parse(bytes.NewReader(data))
	if err != nil {
		return nil
	}

	var f func(*html.Node)
	f = func(n *html.Node) {
		if n.Type == html.ElementNode {
			attrs := map[string]string{"a": "href", "img": "src", "link": "href", "script": "src"}
			if attrName, ok := attrs[n.Data]; ok {
				for _, attr := range n.Attr {
					if attr.Key == attrName {
						resolvedURL := resolve(currentURL, attr.Val)
						links = append(links, resolvedURL)
					}
				}
			}
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			f(c)
		}
	}
	f(doc)
	return links
}

func MustParseArgs(cfg *config.ParseCofig) (raw string) {
	var inputRequest string

	fmt.Println("to change the depth, please use \"-l\" flag (2 by default)")
	fmt.Println("to change directory , please use \"-o\" flag (/downloaded by deafault)")
	fmt.Println("to change worker amount, please use \"-w\" flag (2 by default)")
	fmt.Println("Example: test org -l3 -o home/user/download -w4 ")
	fmt.Print("please enter necessary data starting with link here, starting with link here : ")
	fmt.Scanln(&inputRequest)
	args := strings.Fields(inputRequest)
	for i, v := range args {
		if i == 0 {
			if url, err := url.Parse(v); err != nil {
				log.Fatal("wrong link format")
			} else {
				cfg.URL = url
			}
			continue
		}

		switch {

		case strings.HasPrefix(v, "-l"):
			if len(v) > 2 {
				if num, err := strconv.Atoi(v[2:]); err != nil {
					log.Print("due to incorrect -l flag argument type max depth will be set to 2")
					continue
				} else {
					cfg.Depth = num
					continue
				}
			}
			if num, err := strconv.Atoi(args[i+1]); err != nil {
				log.Print("due to incorrect -l flag argument type max depth will be set to 2")
				continue
			} else {
				cfg.Depth = num
			}

		case strings.HasPrefix(v, "-o"):
			if len(v) > 2 {
				address := v[2:]
				cfg.Directory = address
			} else {
				address := args[i+1]
				cfg.Directory = address
			}

		case strings.HasPrefix(v, "-w"):
			if len(v) > 2 {
				if num, err := strconv.Atoi(v[2:]); err != nil {
					log.Print("due to incorrect -w amiunt of workers will be set to 2")
					continue
				} else {
					cfg.Workers = num
					continue
				}
			}
			if num, err := strconv.Atoi(args[i+1]); err != nil {
				log.Print("due to incorrect -w amiunt of workers will be set to 2")
				continue
			} else {
				cfg.Workers = num
			}
		}
	}
	return args[0]
}

func resolve(base *url.URL, href string) string {
	u, err := url.Parse(href)
	if err != nil {
		return href
	}
	return base.ResolveReference(u).String()
}
