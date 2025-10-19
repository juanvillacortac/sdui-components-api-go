package interactivedpicard

import (
	"context"
	"encoding/json"
	"fmt"

	"bitbucket.org/bakingthecookie/sdui-core-go/pkg/dynpages"
)

func (template *InteractiveDpicardTemplate) applyTextMetaValues(meta TextMeta) {
	if meta.Value != "" {
		template.ExpandableCard.InteractiveTextField.TextField.Meta.Text = meta.Value
	}
	if meta.Size != nil {
		template.ExpandableCard.InteractiveTextField.TextField.Meta.TextSize = *meta.Size
	}
	if meta.Color != "" {
		template.ExpandableCard.InteractiveTextField.TextField.Meta.TextColor = meta.Color
	}
	if meta.WeightFont != "" {
		template.ExpandableCard.InteractiveTextField.TextField.Meta.WeightFont = meta.WeightFont
	}
}

func (template *InteractiveDpicardTemplate) applyTitleMetaValues(meta TextMeta) {
	if meta.Value != "" {
		template.ExpandableCard.InteractiveTextField.Title.Meta.Text = meta.Value
	}
	if meta.Size != nil {
		template.ExpandableCard.InteractiveTextField.Title.Meta.TextSize = *meta.Size
	}
	if meta.Color != "" {
		template.ExpandableCard.InteractiveTextField.Title.Meta.TextColor = meta.Color
	}
	if meta.WeightFont != "" {
		template.ExpandableCard.InteractiveTextField.Title.Meta.WeightFont = meta.WeightFont
	}
}

func (template *InteractiveDpicardTemplate) applyPlaceHolderMetaValues(meta TextMeta) {
	if meta.Value != "" {
		template.ExpandableCard.InteractiveTextField.TextField.PlaceHolder.Meta.Text = meta.Value
	}
	if meta.Size != nil {
		template.ExpandableCard.InteractiveTextField.TextField.PlaceHolder.Meta.TextSize = *meta.Size
	}
	if meta.Color != "" {
		template.ExpandableCard.InteractiveTextField.TextField.PlaceHolder.Meta.TextColor = meta.Color
	}
	if meta.WeightFont != "" {
		template.ExpandableCard.InteractiveTextField.TextField.PlaceHolder.Meta.WeightFont = meta.WeightFont
	}
}

func (template *InteractiveDpicardTemplate) applySubtitleCollapsedMetaValues(meta TextMeta) {
	if meta.Value != "" {
		template.ExpandableCard.SubtitleCollapsed.Meta.Text = meta.Value
	}
	if meta.Size != nil {
		template.ExpandableCard.SubtitleCollapsed.Meta.TextSize = *meta.Size
	}
	if meta.Color != "" {
		template.ExpandableCard.SubtitleCollapsed.Meta.TextColor = meta.Color
	}
	if meta.WeightFont != "" {
		template.ExpandableCard.SubtitleCollapsed.Meta.WeightFont = meta.WeightFont
	}
	if meta.Text != "" {
		template.ExpandableCard.SubtitleCollapsed.Meta.Text = meta.Text
	}
}

func (template *InteractiveDpicardTemplate) applySubtitleExpandableMetaValues(meta TextMeta) {
	if meta.Value != "" {
		template.ExpandableCard.SubtitleExpandable.Meta.Text = meta.Value
	}
	if meta.Size != nil {
		template.ExpandableCard.SubtitleExpandable.Meta.TextSize = *meta.Size
	}
	if meta.Color != "" {
		template.ExpandableCard.SubtitleExpandable.Meta.TextColor = meta.Color
	}
	if meta.WeightFont != "" {
		template.ExpandableCard.SubtitleExpandable.Meta.WeightFont = meta.WeightFont
	}
}

func (template *InteractiveDpicardTemplate) applySuccessSubtitleMetaValues(meta TextMeta) {
	if meta.Value != "" {
		template.ExpandableCard.SuccessSubtitle.Meta.Text = meta.Value
	}
	if meta.Size != nil {
		template.ExpandableCard.SuccessSubtitle.Meta.TextSize = *meta.Size
	}
	if meta.Color != "" {
		template.ExpandableCard.SuccessSubtitle.Meta.TextColor = meta.Color
	}
	if meta.WeightFont != "" {
		template.ExpandableCard.SuccessSubtitle.Meta.WeightFont = meta.WeightFont
	}
}

func (template *InteractiveDpicardTemplate) applyValidationErrorsValues(ctx context.Context, meta Meta) {
	singleValidations := append([]TemplateValidationError{}, template.ExpandableCard.InteractiveTextField.SingleValidation...)

	if !meta.OmitLengthValidation {
		minLengthTextVal, _ := dynpages.NewHandlerHelpers(ctx).ExecDirective("$parse:locales.yaml?.errorMinLength.(lang)")
		maxLengthTextVal, _ := dynpages.NewHandlerHelpers(ctx).ExecDirective("$parse:locales.yaml?.errorMaxLength.(lang)")
		minLengthText, _ := minLengthTextVal.(string)
		maxLengthText, _ := maxLengthTextVal.(string)
		rMin := fmt.Sprintf("^.{%v,}$", template.ExpandableCard.InteractiveTextField.MinLength)
		rMax := fmt.Sprintf("^.{0,%v}$", template.ExpandableCard.InteractiveTextField.MaxLength)
		if minLengthText != "" {
			item := TemplateValidationError{
				ID:          "errorMinLength",
				RegexInline: rMin,
				Text:        fmt.Sprintf(minLengthText, template.ExpandableCard.InteractiveTextField.MinLength),
			}
			singleValidations = append(singleValidations, item)
		}
		if maxLengthText != "" {
			item := TemplateValidationError{
				ID:          "errorMaxLength",
				RegexInline: rMax,
				Text:        fmt.Sprintf(maxLengthText, template.ExpandableCard.InteractiveTextField.MaxLength),
			}
			singleValidations = append(singleValidations, item)
		}
	}

	if meta.ReplaceSingleValidations {
		singleValidations = make([]TemplateValidationError, 0)
		for id, value := range meta.SingleValidations {
			singleValidations = append(singleValidations, TemplateValidationError{
				ID:          id,
				Text:        value.Text,
				RegexInline: value.RegexInline,
			})
		}
	} else {
		dict := map[string]int{}
		for i, v := range singleValidations {
			dict[v.ID] = i
		}
		for id, value := range meta.SingleValidations {
			idx, ok := dict[id]
			if ok {
				if value.Text != "" {
					singleValidations[idx].Text = value.Text
				}
				if value.RegexInline != "" {
					singleValidations[idx].RegexInline = value.RegexInline
				}
				continue
			} else {
				singleValidations = append(singleValidations, TemplateValidationError{
					ID:          id,
					Text:        value.Text,
					RegexInline: value.RegexInline,
				})
			}
		}
	}
	template.ExpandableCard.InteractiveTextField.SingleValidation = singleValidations

	multipleValidations := append([]any{}, template.ExpandableCard.InteractiveTextField.MultipleValidation...)
	dict := map[string]int{}
	for i, v := range multipleValidations {
		data, _ := dynpages.ToMap(v)
		if id, ok := data["id"].(string); ok {
			dict[id] = i
		}
	}
	for id, value := range meta.MultipleValidations {
		idx, ok := dict[id]
		if ok {
			var templateData TemplateValidationError
			jsonData, err := json.Marshal(multipleValidations[idx])
			if err != nil {
				panic(err)
			}
			if err := json.Unmarshal(jsonData, &templateData); err != nil {
				panic(err)
			}
			if value.Text != "" {
				templateData.Text = value.Text
			}
			if value.RegexInline != "" {
				templateData.RegexInline = value.RegexInline
			}
			multipleValidations[idx] = templateData
			continue
		} else {
			multipleValidations = append(multipleValidations, TemplateValidationError{
				ID:          id,
				Text:        value.Text,
				RegexInline: value.RegexInline,
			})
		}
	}
	template.ExpandableCard.InteractiveTextField.MultipleValidation = multipleValidations

	if meta.ReplaceMultipleValidations {
		multipleValidations = make([]any, 0)
		for id, value := range meta.MultipleValidations {
			multipleValidations = append(multipleValidations, TemplateValidationError{
				ID:          id,
				Text:        value.Text,
				RegexInline: value.RegexInline,
			})
		}
	}
}

func (template *InteractiveDpicardTemplate) applyMetaValues(ctx context.Context, meta Meta) {
	if meta.ID != "" {
		template.ID = meta.ID
	}
	if meta.Required != nil {
		template.Required = *meta.Required
	}
	if meta.IsEnable != nil {
		template.IsEnable = *meta.IsEnable
	}
	if meta.ShowManualDpi != nil {
		template.ShowManualDpi = *meta.ShowManualDpi
	}
	if meta.MaxLength != nil {
		template.ExpandableCard.InteractiveTextField.MaxLength = *meta.MaxLength
	}
	if meta.MinLength != nil {
		template.ExpandableCard.InteractiveTextField.MinLength = *meta.MinLength
	}
	if meta.Regex != "" {
		template.ExpandableCard.InteractiveTextField.Regex = meta.Regex
	}
	if meta.KeyboardType != "" {
		template.ExpandableCard.InteractiveTextField.KeyboardType = meta.KeyboardType
	}

	if meta.PreviewFront != "" {
		template.ExpandableCard.PreviewFront.Value = &meta.PreviewFront
	}
	if meta.PreviewBack != "" {
		template.ExpandableCard.PreviewBack.Value = &meta.PreviewBack
	}

	if template.ExpandableCard.PreviewFront.Value != nil {
		template.ExpandableCard.PreviewFront.PlaceHolder = nil
	}
	if template.ExpandableCard.PreviewBack.Value != nil {
		template.ExpandableCard.PreviewBack.PlaceHolder = nil
	}

	template.applyTitleMetaValues(meta.Title)
	template.applyTextMetaValues(meta.Text)
	template.applyPlaceHolderMetaValues(meta.PlaceHolder)
	template.applyValidationErrorsValues(ctx, meta)
	template.applySubtitleCollapsedMetaValues(meta.SubtitleCollapsed)
	template.applySubtitleExpandableMetaValues(meta.SubtitleExpandable)
	template.applySuccessSubtitleMetaValues(meta.SuccessSubtitle)
}
