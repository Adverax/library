package jsonConfig

import (
	"github.com/adverax/library/configs"
	"github.com/adverax/library/fetchers/maps/json"
)

func NewFileLoaderBuilder() *configs.FileLoaderBuilder {
	return configs.NewFileLoaderBuilder().
		WithSourceBuilder(
			func(fetcher configs.Fetcher) configs.Source {
				return jsonFetcher.New(fetcher)
			},
		)
}
