package bottomsheetlabellist

import (
	"context"

	"bitbucket.org/bakingthecookie/sdui-core-go/pkg/dynpages"
)

func ComponentHandler(ctx context.Context, req dynpages.ComponentHandlerRequest) (any, error) {
	meta := NewMetaFromMap(req.Meta)
	template := NewBottomSheetLabelListTemplateFromMap(req.Template)
	template.applyMetaValues(ctx, meta)
	return template, nil
}
