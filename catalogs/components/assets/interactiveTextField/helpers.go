package interactivetextfield

import (
	"context"
	"fmt"
	"strings"

	"bitbucket.org/bakingthecookie/sdui-core-go/pkg/dynpages"
)

var autocapitalizationTypeValues = []string{
	"none",
	"words",
	"sentences",
	"allCharacters",
}

func (template *InteractiveTextFieldTemplate) applyTextMetaValues(meta TextMeta) {
	if meta.Value != "" {
		template.TextField.Meta.Text = meta.Value
	}
	if meta.Size != nil {
		template.TextField.Meta.TextSize = *meta.Size
	}
	if meta.Color != "" {
		template.TextField.Meta.TextColor = meta.Color
	}
	if meta.WeightFont != "" {
		template.TextField.Meta.WeightFont = meta.WeightFont
	}
}

func (template *InteractiveTextFieldTemplate) applyTitleMetaValues(meta TextMeta) {
	if meta.Value != "" {
		template.Title.Meta.Text = meta.Value
	}
	if meta.Size != nil {
		template.Title.Meta.TextSize = *meta.Size
	}
	if meta.Color != "" {
		template.Title.Meta.TextColor = meta.Color
	}
	if meta.WeightFont != "" {
		template.Title.Meta.WeightFont = meta.WeightFont
	}

	if meta.TextAlignment != nil {
		template.Title.Meta.TextAlignment = meta.TextAlignment
	}
}

func (template *InteractiveTextFieldTemplate) applySubtitleMetaValues(meta *TextMeta) {
	if meta == nil {
		template.Subtitle = nil
		return
	}
	if meta.Value != "" {
		template.Subtitle.Meta.Text = meta.Value
	}
	if meta.Size != nil {
		template.Subtitle.Meta.TextSize = *meta.Size
	}
	if meta.Color != "" {
		template.Subtitle.Meta.TextColor = meta.Color
	}
	if meta.WeightFont != "" {
		template.Subtitle.Meta.WeightFont = meta.WeightFont
	}

	if meta.TextAlignment != nil {
		template.Subtitle.Meta.TextAlignment = meta.TextAlignment
	}
}

func (template *InteractiveTextFieldTemplate) applyHelpIconMetaValues(meta *TextMeta) {
	if meta == nil {
		template.HelpIcon = nil
		return
	}
	if meta.Value != "" {
		template.HelpIcon.SubtitleInfo.Meta.Text = meta.Value
	}
	if meta.Size != nil {
		template.HelpIcon.SubtitleInfo.Meta.TextSize = *meta.Size
	}
	if meta.Color != "" {
		template.HelpIcon.SubtitleInfo.Meta.TextColor = meta.Color
	}
	if meta.WeightFont != "" {
		template.HelpIcon.SubtitleInfo.Meta.WeightFont = meta.WeightFont
	}
}

func (template *InteractiveTextFieldTemplate) applyPlaceHolderMetaValues(meta TextMeta) {
	if meta.Value != "" {
		template.TextField.PlaceHolder.Meta.Text = meta.Value
	}
	if meta.Size != nil {
		template.TextField.PlaceHolder.Meta.TextSize = *meta.Size
	}
	if meta.Color != "" {
		template.TextField.PlaceHolder.Meta.TextColor = meta.Color
	}
	if meta.WeightFont != "" {
		template.TextField.PlaceHolder.Meta.WeightFont = meta.WeightFont
	}
}

func (template *InteractiveTextFieldTemplate) applyErrorLabelMetaValues(meta TextMeta) {
	if meta.Size != nil {
		template.ErrorLabel.Meta.TextSize = *meta.Size
	}
	if meta.Color != "" {
		template.ErrorLabel.Meta.TextColor = meta.Color
	}
	if meta.WeightFont != "" {
		template.ErrorLabel.Meta.WeightFont = meta.WeightFont
	}
}

func (template *InteractiveTextFieldTemplate) applyValidationErrorsValues(ctx context.Context, meta Meta) {
	validationErrors := make([]TemplateValidationError, 0)

	if !meta.OmitLengthValidation {
		lengthValidations := make([]TemplateValidationError, 0)
		minLengthTextVal, _ := dynpages.NewHandlerHelpers(ctx).ExecDirective("$parse:locales.yaml?.errorMinLength.(lang)")
		maxLengthTextVal, _ := dynpages.NewHandlerHelpers(ctx).ExecDirective("$parse:locales.yaml?.errorMaxLength.(lang)")
		minLengthText, _ := minLengthTextVal.(string)
		maxLengthText, _ := maxLengthTextVal.(string)

		rMin := fmt.Sprintf("^.{%v,}$", template.MinLength)
		rMax := fmt.Sprintf("^.{0,%v}$", template.MaxLength)

		for id, value := range meta.ValidationErrors {
			switch id {
			case "errorMinLength":
				if value.Text != "" {
					minLengthText = value.Text
				}
				if value.RegexInline != "" {
					rMin = value.RegexInline
				}
				delete(meta.ValidationErrors, id)
			case "errorMaxLength":
				if value.Text != "" {
					maxLengthText = value.Text
				}
				if value.RegexInline != "" {
					rMax = value.RegexInline
				}
				delete(meta.ValidationErrors, id)
			}
		}

		if minLengthText != "" {
			lengthValidations = append(lengthValidations, TemplateValidationError{
				ID:          "errorMinLength",
				RegexInline: rMin,
				Text:        fmt.Sprintf(minLengthText, template.MinLength),
			})
		}
		if maxLengthText != "" {
			lengthValidations = append(lengthValidations, TemplateValidationError{
				ID:          "errorMaxLength",
				RegexInline: rMax,
				Text:        fmt.Sprintf(maxLengthText, template.MaxLength),
			})
		}

		dict := map[string]int{}
		for i, v := range lengthValidations {
			dict[v.ID] = i
		}
		for id, value := range meta.ValidationErrors {
			idx, ok := dict[id]
			if ok {
				if value.Text != "" {
					lengthValidations[idx].Text = value.Text
				}
				if value.RegexInline != "" {
					lengthValidations[idx].RegexInline = value.RegexInline
				}
				continue
			}
		}

		validationErrors = append(lengthValidations, validationErrors...)
	}

	if !meta.ReplaceValidations {
		for _, v := range template.SingleValidation {
			validationErrors = append(validationErrors, v)
		}
		dict := map[string]int{}
		for i, v := range validationErrors {
			dict[v.ID] = i
		}
		for id, value := range meta.ValidationErrors {
			idx, ok := dict[id]
			if ok {
				if value.Text != "" {
					validationErrors[idx].Text = value.Text
				}
				if value.RegexInline != "" {
					validationErrors[idx].RegexInline = value.RegexInline
				}
				continue
			} else {
				validationErrors = append(validationErrors, TemplateValidationError{
					ID:          id,
					Text:        value.Text,
					RegexInline: value.RegexInline,
				})
			}
		}
	} else {
		for key, v := range meta.ValidationErrors {
			validationErrors = append(validationErrors, TemplateValidationError{
				ID:          key,
				Text:        v.Text,
				RegexInline: v.RegexInline,
			})
		}
	}

	template.SingleValidation = nil
	template.MultipleValidation = nil

	if meta.IsMultipleValidation {
		template.MultipleValidation = validationErrors
	} else {
		template.SingleValidation = validationErrors
	}
}

func (template *InteractiveTextFieldTemplate) applyMetaValues(ctx context.Context, meta Meta) {
	if meta.ID != "" {
		template.ID = meta.ID
	}
	if meta.Required != nil {
		template.Required = *meta.Required
	}
	if meta.IsEnable != nil {
		template.IsEnable = *meta.IsEnable
	}
	if meta.MaxLength != nil {
		template.MaxLength = *meta.MaxLength
	}
	if meta.MinLength != nil {
		template.MinLength = *meta.MinLength
	}
	if meta.Regex != "" {
		template.Regex = meta.Regex
	}
	if meta.KeyboardType != "" {
		template.KeyboardType = meta.KeyboardType
	} else if meta.Regex != "" {
		result := AnalyzeRegex(meta.Regex)
		switch result {
		case NumericOnly:
			template.KeyboardType = "DECIMAL"
		}
	}
	if meta.CustomBorderColor != nil {
		template.CustomBorderColor = meta.CustomBorderColor
	}
	if meta.AutocapitalizationType != "" {
		for _, v := range autocapitalizationTypeValues {
			if strings.EqualFold(meta.AutocapitalizationType, v) {
				template.AutocapitalizationType = &v
				break
			}
		}
	}

	template.applyTitleMetaValues(meta.Title)
	template.applySubtitleMetaValues(meta.Subtitle)
	template.applyHelpIconMetaValues(meta.HelpIcon)
	template.applyTextMetaValues(meta.Text)
	template.applyPlaceHolderMetaValues(meta.PlaceHolder)
	template.applyValidationErrorsValues(ctx, meta)
}
