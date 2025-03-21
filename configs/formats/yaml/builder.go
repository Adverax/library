package yamlConfig

import (
	"github.com/adverax/library/access/fetchers/maps/yaml"
	"github.com/adverax/library/configs"
)

type Source struct {
	fetcher configs.Fetcher
}

func NewFileLoaderBuilder() *configs.FileLoaderBuilder {
	return configs.NewFileLoaderBuilder().
		WithSourceBuilder(
			func(fetcher configs.Fetcher) configs.Source {
				return yamlFetcher.New(fetcher)
			},
		)
}
