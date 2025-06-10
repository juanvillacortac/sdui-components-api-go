package textfield

import (
	"fmt"
	"regexp"

	"bitbucket.org/bakingthecookie/sdui-core-go/pkg/dynpages"
)

func ComponentHandler(req dynpages.ComponentHandlerRequest) (any, error) {
	meta := NewMetaFromMap(req.Meta)
	template := NewTextfieldTemplateFromMap(req.Template)
	template.applyMetaValues(meta)

	if meta.Validate && template.Regex != "" && template.TextField.Meta.Text != "" {
		re, err := regexp.Compile(template.Regex)
		if err != nil {
			return template, err
		}
		if ok := re.MatchString(template.TextField.Meta.Text); !ok {
			return template, fmt.Errorf("campo %s no válido: %s", template.ID, template.TextField.Meta.Text)
		}
	}

	return template, nil
}
