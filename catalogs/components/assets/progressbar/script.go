package progressbar

import "bitbucket.org/bakingthecookie/sdui-core-go/pkg/dynpages"

func ComponentHandler(req dynpages.ComponentHandlerRequest) (any, error) {
	meta := NewMetaFromMap(req.Meta)
	template := NewProgressbarTemplateFromMap(req.Template)

	template.applyMetaValues(meta)

	return template, nil
}
