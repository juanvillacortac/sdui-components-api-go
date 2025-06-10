package interactivetextfieldscard

import (
	"context"
	"strings"

	"bitbucket.org/bakingthecookie/sdui-core-go/pkg/api"
	"bitbucket.org/bakingthecookie/sdui-core-go/pkg/dynpages"
)

func ComponentHandler(ctx context.Context, req dynpages.ComponentHandlerRequest) (any, error) {
	meta := NewMetaFromMap(req.Meta)
	template := NewInteractiveTextFieldsCardTemplateFromMap(req.Template)

	if strings.EqualFold(req.GeneralParams.Platform, api.PlatformAndroid) {
		template.Type = "interactiveTextFieldsCard"
	}

	if err := template.ApplyMeta(ctx, meta); err != nil {
		return nil, err
	}

	return template, nil
}
