package lottieAnimation

import "bitbucket.org/bakingthecookie/sdui-core-go/pkg/dynpages"

func ComponentHandler(req dynpages.ComponentHandlerRequest) (any, error) {
	meta := NewMetaFromMap(req.Meta)
	template := NewLottieAnimationTemplateFromMap(req.Template)

	template.applyMetaValues(meta)

	return template, nil
}
