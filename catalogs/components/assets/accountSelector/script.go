package accountselector

import (
	"context"

	"bitbucket.org/bakingthecookie/sdui-core-go/pkg/dynpages"
)

func ComponentHandler(ctx context.Context, req dynpages.ComponentHandlerRequest) (any, error) {
	meta := NewMetaFromMap(req.Meta)
	template := NewAccountSelectorTemplateFromMap(req.Template)
	template.applyMetaValues(meta)

	helpers := dynpages.NewHandlerHelpers(ctx)
	if len(meta.AccountPicker.Accounts) > 0 {
		for _, account := range meta.AccountPicker.Accounts {
			componentAccount, err := helpers.RenderComponent("accountSelectorItem", account.Meta)
			if err != nil {
				return template, err
			}
			template.AccountPicker.Accounts = append(template.AccountPicker.Accounts, componentAccount.(map[string]any))
		}
	}

	component, err := helpers.RenderComponent("bottomsheet", meta.BottomSheet)
	if err != nil {
		return template, err
	}

	if component != nil {
		m, _ := dynpages.ToMap(component)
		if bottomSheet, ok := m["bottomSheet"].(map[string]any); ok && bottomSheet != nil {
			template.BottomSheet = bottomSheet
		}
	}

	selectedValueComponent, err := helpers.RenderComponent("accountSelectorItem", meta.AccountPicker.SelectedValue.Meta)
	if err != nil {
		return template, err
	}

	if selectedValueComponent != nil {
		template.AccountPicker.SelectedValue = selectedValueComponent.(map[string]any)
	}

	return template, nil
}
