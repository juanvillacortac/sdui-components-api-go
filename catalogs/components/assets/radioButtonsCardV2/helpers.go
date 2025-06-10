package radiobuttonscardv2

import (
	"context"
	"log"

	"bitbucket.org/bakingthecookie/sdui-core-go/pkg/dynpages"
)

var defaultTitleMeta = struct {
	Text          string
	TextAlignment string
	TextColor     string
	TextSize      int
	WeightFont    string
}{
	Text:          "",
	TextAlignment: "left",
	TextColor:     "#003865",
	TextSize:      11,
	WeightFont:    "bold",
}

func NewDefaultTemplateTitle() TemplateTitle {
	return TemplateTitle{
		Meta: struct {
			Text          string `json:"text"`
			TextAlignment string `json:"textAlignment"`
			TextColor     string `json:"textColor"`
			TextSize      int    `json:"textSize"`
			WeightFont    string `json:"weightFont"`
		}{
			Text:          defaultTitleMeta.Text,
			TextAlignment: defaultTitleMeta.TextAlignment,
			TextColor:     defaultTitleMeta.TextColor,
			TextSize:      defaultTitleMeta.TextSize,
			WeightFont:    defaultTitleMeta.WeightFont,
		},
	}
}

func (template *RadioButtonsCardV2Template) applyTitleMetaValues(meta Meta) {
	if meta.Title.Text != "" {
		template.CardContent.Title.Meta.Text = meta.Title.Text
	}
	if meta.Title.TextSize != nil {
		template.CardContent.Title.Meta.TextSize = *meta.Title.TextSize
	}
	if meta.Title.WeightFont != "" {
		template.CardContent.Title.Meta.WeightFont = meta.Title.WeightFont
	}
	if meta.Title.TextColor != "" {
		template.CardContent.Title.Meta.TextColor = meta.Title.TextColor
	}
	if meta.Title.TextAlignment != "" {
		template.CardContent.Title.Meta.TextAlignment = meta.Title.TextAlignment
	}
}

func (template *RadioButtonsCardV2Template) applyCardMetaValues(ctx context.Context, meta Meta) error {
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
				}

				if _, ok := nestedMap["title"]; ok {
					nestedMap["title"] = NewDefaultTemplateTitle()
				}
				componentMap["interactiveTextField"] = nestedMap

				componentMap["value"] = textFieldValue
				componentMap["type"] = "textFieldOptionCard"

				templateOption.TextFieldOptionCard = componentMap
			}

			template.CardContent.Options = append(template.CardContent.Options, templateOption)
		}
	}

	return nil
}

func (template *RadioButtonsCardV2Template) applyBottomSheetMetaValues(meta Meta) {
	if meta.BottomSheet.Title.Text != "" {
		template.CardContent.BottomSheet.Title.Meta.Text = meta.BottomSheet.Title.Text
	}
	if meta.BottomSheet.Title.TextSize != nil {
		template.CardContent.BottomSheet.Title.Meta.TextSize = *meta.BottomSheet.Title.TextSize
	}
	if meta.BottomSheet.Title.WeightFont != "" {
		template.CardContent.BottomSheet.Title.Meta.WeightFont = meta.BottomSheet.Title.WeightFont
	}
	if meta.BottomSheet.Title.TextColor != "" {
		template.CardContent.BottomSheet.Title.Meta.TextColor = meta.BottomSheet.Title.TextColor
	}

	if len(meta.BottomSheet.Content) > 0 {
		template.CardContent.BottomSheet.Content = []any{}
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
			template.CardContent.BottomSheet.Content = append(template.CardContent.BottomSheet.Content, templateDescription)
		}
	}
}

func (template *RadioButtonsCardV2Template) applyMetaValues(ctx context.Context, meta Meta) error {
	if meta.ID != "" {
		template.ID = meta.ID
	}

	if meta.Required != nil {
		template.Required = *meta.Required
	}

	if color := meta.IconColor; color != "" {
		template.CardContent.Icon.Meta.ForegroundColor = color
	}
	if icon := meta.Icon; icon != "" {
		log.Println(template.CardContent.Icon == nil)
		template.CardContent.Icon.Meta.Icon = icon
	} else {
		template.CardContent.Icon = nil
	}

	template.applyTitleMetaValues(meta)
	if err := template.applyCardMetaValues(ctx, meta); err != nil {
		return err
	}

	if meta.BottomSheet != nil {
		template.applyBottomSheetMetaValues(meta)
	} else {
		template.CardContent.BottomSheet = nil
	}

	return nil
}
