package button

import "bitbucket.org/bakingthecookie/sdui-core-go/pkg/dynpages"

func ComponentHandler(req dynpages.ComponentHandlerRequest) (any, error) {
	meta := NewMetaFromMap(req.Meta)
	template := NewButtonTemplateFromMap(req.Template)

	currentPage, _ := req.Meta["@currentPage"].(string)
	template.applyMetaValues(meta, currentPage)

	return template, nil
}
