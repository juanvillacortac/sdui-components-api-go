package radiobuttonscard

import (
	"context"

	"bitbucket.org/bakingthecookie/sdui-core-go/pkg/dynpages"
)

func (template *RadioButtonsCardTemplate) applyTitleMetaValues(meta Meta) {
	if meta.Title.Text != "" {
		template.Title.Meta.Text = meta.Title.Text
	}
	if meta.Title.TextSize != nil {
		template.Title.Meta.TextSize = *meta.Title.TextSize
	}
	if meta.Title.WeightFont != "" {
		template.Title.Meta.WeightFont = meta.Title.WeightFont
	}
	if meta.Title.TextColor != "" {
		template.Title.Meta.TextColor = meta.Title.TextColor
	}
	if meta.Title.TextAlignment != "" {
		template.Title.Meta.TextAlignment = meta.Title.TextAlignment
	}
}

func (template *RadioButtonsCardTemplate) applyCardMetaValues(ctx context.Context, meta Meta) error {

	if meta.Card.Title != nil {
		template.CardContent.Title = &TemplateTitle{}
		if meta.Card.Title.Text != "" {
			template.CardContent.Title.Meta.Text = meta.Card.Title.Text
		}
		if meta.Card.Title.TextSize != nil {
			template.CardContent.Title.Meta.TextSize = *meta.Card.Title.TextSize
		}
		if meta.Card.Title.WeightFont != "" {
			template.CardContent.Title.Meta.WeightFont = meta.Card.Title.WeightFont
		}
		if meta.Card.Title.TextColor != "" {
			template.CardContent.Title.Meta.TextColor = meta.Card.Title.TextColor
		}
	}

	valueStr, _ := meta.Value.(string)
	var textFieldValue string

	if values, ok := meta.Value.([]any); ok && values != nil {
		for _, v := range values {
			m, _ := v.(map[string]any)
			if m != nil {
				idStr, _ := m["id"].(string)
				value, _ := m["value"].(string)
				if idStr != "" {
					valueStr = idStr
					textFieldValue = value
				}
			}
		}
	}

	helper := dynpages.NewHandlerHelpers(ctx)
	if len(meta.Card.Options) > 0 {
		template.CardContent.Options = []any{}
		for _, option := range meta.Card.Options {
			templateOption := TemplateOption{}
			templateOption.ID = option.Id
			if valueStr == templateOption.ID {
				templateOption.IsSelected = true
			}
			if option.IsSelected != nil {
				templateOption.IsSelected = *option.IsSelected
			}
			templateOption.Label.Meta.Text = option.Label.Text
			templateOption.Label.Meta.TextColor = option.Label.TextColor
			templateOption.Label.Meta.WeightFont = option.Label.WeightFont
			if option.Label.TextSize != nil {
				templateOption.Label.Meta.TextSize = *option.Label.TextSize
			}
			templateOption.Label.Meta.TextAlignment = option.Label.TextAlignment

			outsideKeys := []string{
				"id",
				"required",
				"isEnable",
				"title",
				"subtitle",
				"helpIcon",
			}
			toSkip := map[string]struct{}{}
			if option.TextField != nil {
				componentMap := map[string]any{}
				componentMap["value"] = textFieldValue
				textMeta, _ := option.TextField["text"].(map[string]any)
				if textMeta == nil {
					textMeta = map[string]any{}
				}
				textMeta["value"] = textFieldValue
				option.TextField["text"] = textMeta

				component, err := helper.RenderComponent("interactiveTextField", option.TextField)
				if err != nil {
					return err
				}
				nestedMap, _ := dynpages.ToMap(component)
				for _, key := range outsideKeys {
					_, skip := toSkip[key]
					if _, ok := nestedMap[key]; ok && !skip {
						componentMap[key] = nestedMap[key]
					}
					delete(nestedMap, key)
				}
				componentMap["interactiveTextField"] = nestedMap

				componentMap["value"] = textFieldValue

				templateOption.TextFieldOptionCard = componentMap
			}

			template.CardContent.Options = append(template.CardContent.Options, templateOption)
		}
	}

	return nil
}

func (template *RadioButtonsCardTemplate) applyBottomSheetMetaValues(meta Meta) {
	if meta.BottomSheet.Title.Text != "" {
		template.BottomSheet.Title.Meta.Text = meta.BottomSheet.Title.Text
	}
	if meta.BottomSheet.Title.TextSize != nil {
		template.BottomSheet.Title.Meta.TextSize = *meta.BottomSheet.Title.TextSize
	}
	if meta.BottomSheet.Title.WeightFont != "" {
		template.BottomSheet.Title.Meta.WeightFont = meta.BottomSheet.Title.WeightFont
	}
	if meta.BottomSheet.Title.TextColor != "" {
		template.BottomSheet.Title.Meta.TextColor = meta.BottomSheet.Title.TextColor
	}

	if len(meta.BottomSheet.Content) > 0 {
		template.BottomSheet.Content = []any{}
		for _, description := range meta.BottomSheet.Content {
			templateDescription := TemplateDescription{}
			templateDescription.Description.Meta.Text = description.Description.Text
			templateDescription.Description.Meta.TextColor = description.Description.TextColor
			templateDescription.Description.Meta.WeightFont = description.Description.WeightFont
			templateDescription.Description.Meta.TextAlignment = description.Description.TextAlignment
			templateDescription.Description.Meta.SecondaryText = description.Description.SecondaryText
			templateDescription.Description.Meta.SecondaryWeightFont = description.Description.SecondaryWeightFont
			templateDescription.Description.Meta.SecondaryTextColor = description.Description.SecondaryTextColor
			if description.Description.TextSize != nil {
				templateDescription.Description.Meta.TextSize = *description.Description.TextSize
			}
			template.BottomSheet.Content = append(template.BottomSheet.Content, templateDescription)
		}
	}
}

func (template *RadioButtonsCardTemplate) applyMetaValues(ctx context.Context, meta Meta) error {
	if meta.ID != "" {
		template.ID = meta.ID
	}

	if meta.Required != nil {
		template.Required = *meta.Required
	}

	if color := meta.IconColor; color != "" {
		template.Icon.Meta.ForegroundColor = color
	}
	if icon := meta.Icon; icon != "" {
		template.Icon.Meta.Icon = icon
	} else {
		template.Icon = nil
	}

	template.applyTitleMetaValues(meta)
	if err := template.applyCardMetaValues(ctx, meta); err != nil {
		return err
	}
	template.applyBottomSheetMetaValues(meta)

	return nil
}
