package checkbox

import (
	"context"

	"bitbucket.org/bakingthecookie/sdui-core-go/pkg/dynpages"
)

func (template *CheckboxTemplate) applyMetaValues(ctx context.Context, meta Meta) error {

	template.Required = meta.Required
	template.DefaultValue = meta.DefaultValue
	template.IsEnabled = meta.IsEnabled
	template.SelectedValue = meta.SelectedValue
	template.DefaultValue = meta.SelectedValue

	if meta.CheckboxAlignment != "" {
		template.CheckboxAlignment = meta.CheckboxAlignment
	}

	if meta.ID != "" {
		template.ID = meta.ID
	}

	if meta.Title.Meta.Text != "" {
		template.Title.Meta.Text = meta.Title.Meta.Text
	}

	if meta.Title.Meta.TextAlignment != "" {
		template.Title.Meta.TextAlignment = meta.Title.Meta.TextAlignment
	}

	if meta.Title.Meta.TextColor != "" {
		template.Title.Meta.TextColor = meta.Title.Meta.TextColor
	}

	if meta.Title.Meta.TextSize != 0 {
		template.Title.Meta.TextSize = meta.Title.Meta.TextSize
	}

	if meta.Title.Meta.WeightFont != "" {
		template.Title.Meta.WeightFont = meta.Title.Meta.WeightFont
	}

	if meta.Title.Meta.SecondaryTextColor != "" {
		template.Title.Meta.SecondaryTextColor = meta.Title.Meta.SecondaryTextColor
	}

	if meta.Title.Meta.SecondaryWeightFont != "" {
		template.Title.Meta.SecondaryWeightFont = meta.Title.Meta.SecondaryWeightFont
	}

	if meta.TitleHelp != nil {
		template.TitleHelp = &defaultTitleHelp
		if meta.TitleHelp.Text != "" {
			template.TitleHelp.Meta.Text = meta.TitleHelp.Text
		}
		if meta.TitleHelp.TextSize != 0 {
			template.TitleHelp.Meta.TextSize = meta.TitleHelp.TextSize
		}
		if meta.TitleHelp.TextColor != "" {
			template.TitleHelp.Meta.TextColor = meta.TitleHelp.TextColor
		}
		if meta.TitleHelp.WeightFont != "" {
			template.TitleHelp.Meta.WeightFont = meta.TitleHelp.WeightFont
		}
		if meta.TitleHelp.TextAlignment != "" {
			template.TitleHelp.Meta.TextAlignment = meta.TitleHelp.TextAlignment
		}
	}

	for _, elmentSecondaryText := range meta.Title.Meta.SecondaryText {
		if elmentSecondaryText != "" {
			template.Title.Meta.SecondaryText = append(template.Title.Meta.SecondaryText, elmentSecondaryText)
		}
	}

	if meta.BottomSheet != nil {
		helpers := dynpages.NewHandlerHelpers(ctx)

		component, err := helpers.RenderComponent("bottomsheet", meta.BottomSheet)
		if err != nil {
			return err
		}
		if component != nil {
			m, _ := dynpages.ToMap(component)
			if bottomSheet, ok := m["bottomSheet"].(map[string]any); ok && bottomSheet != nil {
				template.BottomSheet = bottomSheet
			}
		}
	}

	return nil
}
