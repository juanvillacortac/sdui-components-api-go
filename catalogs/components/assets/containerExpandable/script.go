package containerexpandable

import (
	"context"

	"bitbucket.org/bakingthecookie/sdui-core-go/pkg/dynpages"
)

func ComponentHandler(ctx context.Context, req dynpages.ComponentHandlerRequest) (any, error) {
	meta := NewMetaFromMap(req.Meta)
	template := NewContainerExpandableTemplateFromMap(req.Template)

	if meta.ID != "" {
		template.ID = meta.ID
	}
	if meta.IsEnable {
		template.IsEnable = meta.IsEnable
	}
	if meta.Required {
		template.Required = meta.Required
	}

	template.Sections = []Section{}
	for _, section := range meta.Sections {
		helpers := dynpages.NewHandlerHelpers(ctx)
		containerSection := []any{}
		for _, child := range section.Container {
			rendered, err := helpers.RenderComponent(child.Component, child.Meta)
			if err != nil {
				return nil, err
			}
			containerSection = append(containerSection, rendered)
		}
		section := Section{
			Container:   containerSection,
			Description: section.Description,
		}
		template.Sections = append(template.Sections, section)
	}
	return template, nil
}
