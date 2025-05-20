package custom

import (
	"context"

	"bitbucket.org/bakingthecookie/sdui-components-api-go/database"
	repositoryv1 "bitbucket.org/bakingthecookie/sdui-components-api-go/repository/v1"
	"bitbucket.org/bakingthecookie/sdui-core-go/pkg/dynpages"
)

func ComponentHandler(ctx context.Context, req dynpages.ComponentHandlerRequest) (any, error) {
	orgId, _ := req.Meta["organizationId"].(string)
	key, _ := req.Meta["key"].(string)
	meta, _ := req.Meta["data"].(map[string]any)

	repo := repositoryv1.NewSQLCustomComponentsRepository(database.Instance())
	component, err := repo.GetCustomComponent(orgId, key)
	if err != nil {
		return nil, err
	}

	return map[string]any{
		"meta":        meta,
		"data":        component.TemplateData,
		"inputSchema": component.InputData,
	}, nil
}
