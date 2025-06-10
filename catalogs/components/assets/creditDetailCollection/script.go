package creditdetailcollection

import (
	"context"

	"bitbucket.org/bakingthecookie/sdui-core-go/pkg/dynpages"
)

func ComponentHandler(ctx context.Context, req dynpages.ComponentHandlerRequest) (any, error) {
	meta := NewMetaFromMap(req.Meta)
	template := NewCreditDetailCollectionTemplateFromMap(req.Template)

	if meta.Required != nil {
		template.Required = *meta.Required
	}

	if meta.ID != "" {
		template.ID = meta.ID
	}

	if meta.Type != "" {
		template.Type = meta.Type
	}

	helpers := dynpages.NewHandlerHelpers(ctx)
	for _, pc := range meta.SummaryQuotationCards {
		rendered, err := helpers.RenderComponent(pc.Component, pc.Meta)
		if err != nil {
			return template, err
		}
		template.SummaryQuotationCards = append(template.SummaryQuotationCards, rendered)
	}

	if meta.Checkbox != nil {
		renderedCheckbox, err := helpers.RenderComponent(meta.Checkbox.Component, meta.Checkbox.Meta)
		if err != nil {
			return template, err
		}
		template.Checkbox = &renderedCheckbox
	}

	if meta.CheckboxWithLink != nil {
		renderedCheckbox, err := helpers.RenderComponent(meta.CheckboxWithLink.Component, meta.CheckboxWithLink.Meta)
		if err != nil {
			return template, err
		}
		template.CheckboxWithLink = &renderedCheckbox
	}

	return template, nil
}
