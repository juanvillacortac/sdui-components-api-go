package camerainput

import (
	"context"

	"bitbucket.org/bakingthecookie/sdui-core-go/pkg/dynpages"
)

func ComponentHandler(ctx context.Context, req dynpages.ComponentHandlerRequest) (any, error) {
	template := NewCameraInputTemplateFromMap(req.Template)
	required, _ := req.Meta["required"].(bool)
	template.Required = required
	return template, nil
}
