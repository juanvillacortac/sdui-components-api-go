package brandselectioncards

import (
	"context"

	"bitbucket.org/bakingthecookie/sdui-core-go/pkg/dynpages"
)

func ComponentHandler(ctx context.Context, req dynpages.ComponentHandlerRequest) (any, error) {
	meta := NewMetaFromMap(req.Meta)
	template := NewBrandSelectionCardsTemplateFromMap(req.Template)
	template.applyMetaValues(meta)
	helpers := dynpages.NewHandlerHelpers(ctx)
	// Default render labelListCard

	if meta.LabelListCard != nil {
		renderedLabelListCard, err := helpers.RenderComponent("labelListCard", meta.LabelListCard.Meta)
		if err != nil {
			return template, err
		}

		labelListCard := renderedLabelListCard.(map[string]any)
		template.LabelListCard = &labelListCard
	}

	if meta.LabelIconCard != nil {
		renderedLabelIconCard, err := helpers.RenderComponent("labelIconCard", meta.LabelIconCard.Meta)
		if err != nil {
			return template, err
		}
		labelIconCard := renderedLabelIconCard.(map[string]any)
		template.LabelIconCard = &labelIconCard
	}

	for _, pc := range meta.BrandCards {
		rendered, err := helpers.RenderComponent(pc.Component, pc.Meta)
		if err != nil {
			return template, err
		}
		template.BrandCards = append(template.BrandCards, rendered)
	}

	return template, nil
}
