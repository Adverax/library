package jsonConfig

import (
	"github.com/adverax/library/access/fetchers/maps/json"
	"github.com/adverax/library/configs"
)

func NewFileLoaderBuilder() *configs.FileLoaderBuilder {
	return configs.NewFileLoaderBuilder().
		WithSourceBuilder(
			func(fetcher configs.Fetcher) configs.Source {
				return jsonFetcher.New(fetcher)
			},
		)
}
