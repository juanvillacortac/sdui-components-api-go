package button

import "bitbucket.org/bakingthecookie/sdui-core-go/pkg/dynpages"

func ComponentHandler(req dynpages.ComponentHandlerRequest) (any, error) {
	meta := NewMetaFromMap(req.Meta)
	template := NewButtonTemplateFromMap(req.Template)

	template.applyMetaValues(meta)

	return template, nil
}
