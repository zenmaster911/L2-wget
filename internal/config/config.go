package config

import (
	"net/url"
	"sync"
)

type ParseCofig struct {
	URL       *url.URL
	Depth     int
	Directory string
	Workers   int
}

type DLMirror struct {
	Config  ParseCofig
	Visited sync.Map
	WG      sync.WaitGroup
	Sem     chan struct{}
}
