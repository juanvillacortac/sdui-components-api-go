package custom

import (
	"context"
	"fmt"
	"time"

	"bitbucket.org/bakingthecookie/sdui-components-api-go/database"
	repositoryv1 "bitbucket.org/bakingthecookie/sdui-components-api-go/repository/v1"
	"bitbucket.org/bakingthecookie/sdui-core-go/pkg/dynpages"
	"bitbucket.org/bakingthecookie/sdui-core-go/pkg/utils"
)

var cache utils.TTLMap = *utils.NewTTLMap(time.Second * 30)

func ComponentHandler(ctx context.Context, req dynpages.ComponentHandlerRequest) (any, error) {
	orgId, _ := req.Meta["organizationId"].(string)
	key, _ := req.Meta["key"].(string)
	meta, _ := req.Meta["data"].(map[string]any)

	cacheKey := fmt.Sprintf("%s:%s", orgId, key)
	if data, ok := cache.Peek(cacheKey); ok {
		if component, ok := data.(repositoryv1.CustomComponent); ok {
			return map[string]any{
				"type":        "custom",
				"meta":        meta,
				"data":        component.TemplateData,
				"inputSchema": component.InputData,
			}, nil
		}
	}

	repo := repositoryv1.NewSQLCustomComponentsRepository(database.Instance())
	component, err := repo.GetCustomComponent(orgId, key)
	if err != nil {
		return nil, err
	}
	if component == nil {
		return nil, dynpages.ErrComponentNotFound{Key: "$custom/" + key}
	}
	cache.Put(cacheKey, *component)

	return map[string]any{
		"type":        "custom",
		"meta":        meta,
		"data":        component.TemplateData,
		"inputSchema": component.InputData,
	}, nil
}
