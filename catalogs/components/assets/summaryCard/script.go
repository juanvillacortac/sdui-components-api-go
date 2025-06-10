package summarycard

import (
	"context"

	"bitbucket.org/bakingthecookie/sdui-core-go/pkg/dynpages"
)

func ComponentHandler(ctx context.Context, req dynpages.ComponentHandlerRequest) (any, error) {
	meta := NewMetaFromMap(req.Meta)
	template := NewSummaryCardTemplateFromMap(req.Template)
	template.applyMetaValues(meta)

	helpers := dynpages.NewHandlerHelpers(ctx)

	componentTitle, err := helpers.RenderComponent("label", meta.Title.Meta)
	if err != nil {
		return template, err
	}
	template.SummaryCard.Title = componentTitle.(map[string]any)

	componentFooterTitle, err := helpers.RenderComponent("label", meta.Footer.Title.Meta)
	if err != nil {
		return template, err
	}
	template.SummaryCard.Footer.Title = componentFooterTitle.(map[string]any)

	componentFooterDescription, err := helpers.RenderComponent("label", meta.Footer.Description.Meta)
	if err != nil {
		return template, err
	}
	template.SummaryCard.Footer.Description = componentFooterDescription.(map[string]any)

	componentSummaryAccountTitle, err := helpers.RenderComponent("label", meta.Summary.Account.Title.Meta)
	if err != nil {
		return template, err
	}
	template.SummaryCard.Summary.Account.Title = componentSummaryAccountTitle.(map[string]any)

	componentSummaryAccountAccountName, err := helpers.RenderComponent("label", meta.Summary.Account.AccountName.Meta)
	if err != nil {
		return template, err
	}
	template.SummaryCard.Summary.Account.AccountName = componentSummaryAccountAccountName.(map[string]any)

	componentSummaryAccountAccountDetail, err := helpers.RenderComponent("label", meta.Summary.Account.AccountDetail.Meta)
	if err != nil {
		return template, err
	}
	template.SummaryCard.Summary.Account.AccountDetail = componentSummaryAccountAccountDetail.(map[string]any)

	for _, content := range meta.Summary.Content {
		componentSummaryContentTitle, err := helpers.RenderComponent("label", content.Title.Meta)
		if err != nil {
			return template, err
		}

		componentSummaryContentDescription, err := helpers.RenderComponent("label", content.Description.Meta)
		if err != nil {
			return template, err
		}

		template.SummaryCard.Summary.Content = append(template.SummaryCard.Summary.Content, map[string]any{
			"title":       componentSummaryContentTitle.(map[string]any),
			"description": componentSummaryContentDescription.(map[string]any),
		})
	}

	return template, nil
}
