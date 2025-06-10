package passwordtextfield

import (
	"context"

	"bitbucket.org/bakingthecookie/sdui-core-go/pkg/dynpages"
)

func ComponentHandler(ctx context.Context, req dynpages.ComponentHandlerRequest) (any, error) {
	meta := NewMetaFromMap(req.Meta)
	template := NewPasswordTextFieldTemplateFromMap(req.Template)
	template.applyMetaValues(meta)
	return template, nil
}
