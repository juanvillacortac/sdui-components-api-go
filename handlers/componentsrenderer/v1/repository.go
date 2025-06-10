package componentsrendererv1handler

import (
	"context"
	"strings"

	"maps"

	"bitbucket.org/bakingthecookie/sdui-components-api-go/catalogs"
	"bitbucket.org/bakingthecookie/sdui-components-api-go/catalogs/components"
	"bitbucket.org/bakingthecookie/sdui-core-go/pkg/dynpages/engine"
)

var componentsRepo engine.ComponentsRepository = &componentsRepoImpl{
	baseRepo: components.Repository,
}

type componentsRepoImpl struct {
	baseRepo engine.ComponentsRepository
}

func (c *componentsRepoImpl) GetComponentKeys(ctx context.Context) ([]string, error) {
	baseKeys, err := c.baseRepo.GetComponentKeys(ctx)
	if err != nil {
		return nil, err
	}
	var keys []string
	keys = append(keys, baseKeys...)
	return baseKeys, nil
}

func (c *componentsRepoImpl) GetComponents(ctx context.Context, keys []string) (map[string]engine.ComponentSource, error) {
	components := map[string]engine.ComponentSource{}
	var customComponentsKeys []string
	var baseComponentsKeys []string
	for _, key := range keys {
		if strings.HasPrefix(catalogs.CustomComponentsKeyPrefix, key) {
			customComponentsKeys = append(customComponentsKeys, key)
		} else {
			baseComponentsKeys = append(baseComponentsKeys, key)
		}
	}

	baseComponents, err := c.baseRepo.GetComponents(ctx, baseComponentsKeys)
	if err != nil {
		return nil, err
	}

	maps.Copy(components, baseComponents)

	return components, nil
}
