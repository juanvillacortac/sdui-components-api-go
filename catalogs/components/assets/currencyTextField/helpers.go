package currencytextfield

import (
	"context"

	"bitbucket.org/bakingthecookie/sdui-core-go/pkg/dynpages"
)

func (template *CurrencyTextFieldTemplate) applyTitleMetaValues(meta TextMeta) {
	if meta.Text != "" {
		template.Title.Meta.Text = meta.Text
	}
	if meta.TextSize != nil {
		template.Title.Meta.TextSize = *meta.TextSize
	}
	if meta.WeightFont != "" {
		template.Title.Meta.WeightFont = meta.WeightFont
	}
	if meta.TextColor != "" {
		template.Title.Meta.TextColor = meta.TextColor
	}
}

func (template *CurrencyTextFieldTemplate) applyTextFieldMetaValues(meta TextFieldMeta) {
	if meta.Content.Text != "" {
		template.TextField.Meta.Text = meta.Content.Text
	}
	if meta.Content.TextSize != nil {
		template.TextField.Meta.TextSize = *meta.Content.TextSize
	}
	if meta.Content.WeightFont != "" {
		template.TextField.Meta.WeightFont = meta.Content.WeightFont
	}
	if meta.Content.TextColor != "" {
		template.TextField.Meta.TextColor = meta.Content.TextColor
	}
	if meta.Placeholder.Text != "" {
		template.TextField.PlaceHolder.Meta.Text = meta.Placeholder.Text
	}
	if meta.Placeholder.TextSize != nil {
		template.TextField.PlaceHolder.Meta.TextSize = *meta.Placeholder.TextSize
	}
	if meta.Placeholder.WeightFont != "" {
		template.TextField.PlaceHolder.Meta.WeightFont = meta.Placeholder.WeightFont
	}
	if meta.Placeholder.TextColor != "" {
		template.TextField.PlaceHolder.Meta.TextColor = meta.Placeholder.TextColor
	}
	if meta.PrefixText.Text != "" {
		template.TextField.PrefixText.Meta.Text = meta.PrefixText.Text
	}
	if meta.PrefixText.TextSize != nil {
		template.TextField.PrefixText.Meta.TextSize = *meta.PrefixText.TextSize
	}
	if meta.PrefixText.WeightFont != "" {
		template.TextField.PrefixText.Meta.WeightFont = meta.PrefixText.WeightFont
	}
	if meta.PrefixText.TextColor != "" {
		template.TextField.PrefixText.Meta.TextColor = meta.PrefixText.TextColor
	}
	if meta.PrefixText.TextAlignment != "" {
		template.TextField.PrefixText.Meta.TextAlignment = meta.PrefixText.TextAlignment
	}
}

func (template *CurrencyTextFieldTemplate) applyErrorLabelMetaValues(meta TextMeta) {
	if meta.Text != "" {
		template.ErrorLabel.Meta.Text = meta.Text
	}
	if meta.TextSize != nil {
		template.ErrorLabel.Meta.TextSize = *meta.TextSize
	}
	if meta.WeightFont != "" {
		template.ErrorLabel.Meta.WeightFont = meta.WeightFont
	}
	if meta.TextColor != "" {
		template.ErrorLabel.Meta.TextColor = meta.TextColor
	}
}

func (template *CurrencyTextFieldTemplate) applyValidationErrorsMetaValues(meta []ValidationErrorMeta) {
	if len(meta) == 0 {
		return
	}

	template.SingleValidation = []TemplateValidationError{}
	for _, validationError := range meta {
		template.SingleValidation = append(template.SingleValidation, TemplateValidationError{
			ID:          validationError.ID,
			RegexInline: validationError.RegexInline,
			Text:        validationError.Text,
		})
	}
}

func (template *CurrencyTextFieldTemplate) applyMetaValues(ctx context.Context, meta Meta) error {
	if meta.ID != "" {
		template.ID = meta.ID
	}
	if meta.Required != nil {
		template.Required = *meta.Required
	}
	if meta.IsEnable != nil {
		template.IsEnable = *meta.IsEnable
	}
	if meta.MinLength != nil {
		template.MinLength = *meta.MinLength
	}
	if meta.MaxLength != nil {
		template.MaxLength = *meta.MaxLength
	}
	if meta.KeyboardType != "" {
		template.KeyboardType = meta.KeyboardType
	}
	if meta.CustomBorderColor != nil {
		template.CustomBorderColor = meta.CustomBorderColor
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

	template.applyTitleMetaValues(meta.Title)
	template.applyTextFieldMetaValues(meta.TextField)
	template.applyErrorLabelMetaValues(meta.ErrorLabel)
	template.applyValidationErrorsMetaValues(meta.ValidationErrors)
	return nil
}
