package phonenumbertextfield

import (
	"context"

	"bitbucket.org/bakingthecookie/sdui-core-go/pkg/dynpages"
)

func (template *PhoneNumberTextFieldTemplate) applyTitleMetaValues(meta TextMeta) {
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

func (template *PhoneNumberTextFieldTemplate) applyTextFieldMetaValues(meta TextMeta) {
	if meta.Text != "" {
		template.TextField.Meta.Text = meta.Text
	}
	if meta.TextSize != nil {
		template.TextField.Meta.TextSize = *meta.TextSize
	}
	if meta.WeightFont != "" {
		template.TextField.Meta.WeightFont = meta.WeightFont
	}
	if meta.TextColor != "" {
		template.TextField.Meta.TextColor = meta.TextColor
	}
}

func (template *PhoneNumberTextFieldTemplate) applyPlaceholderMetaValues(meta TextMeta) {
	if meta.Text != "" {
		template.TextField.PlaceHolder.Meta.Text = meta.Text
	}
	if meta.TextSize != nil {
		template.TextField.PlaceHolder.Meta.TextSize = *meta.TextSize
	}
	if meta.WeightFont != "" {
		template.TextField.PlaceHolder.Meta.WeightFont = meta.WeightFont
	}
	if meta.TextColor != "" {
		template.TextField.PlaceHolder.Meta.TextColor = meta.TextColor
	}
}

func (template *PhoneNumberTextFieldTemplate) applyPrefixTextMetaValues(meta TextMeta) {
	if meta.Text != "" {
		template.TextField.PrefixText.Meta.Text = meta.Text
	}
	if meta.TextSize != nil {
		template.TextField.PrefixText.Meta.TextSize = *meta.TextSize
	}
	if meta.WeightFont != "" {
		template.TextField.PrefixText.Meta.WeightFont = meta.WeightFont
	}
	if meta.TextColor != "" {
		template.TextField.PrefixText.Meta.TextColor = meta.TextColor
	}
}

func (template *PhoneNumberTextFieldTemplate) applyErrorLabelMetaValues(meta TextMeta) {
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

func (template *PhoneNumberTextFieldTemplate) applyValidationErrorMetaValues(metaValues []ValidationErrorMeta) {
	if len(metaValues) > 0 {
		template.SingleValidation = make([]TemplateValidationError, 0)
	}

	for _, meta := range metaValues {
		if meta.ID != "" {
			template.SingleValidation = append(template.SingleValidation, TemplateValidationError{
				ID:          meta.ID,
				RegexInline: meta.RegexInline,
				Text:        meta.Text,
			})
		}
	}
}

func (template *PhoneNumberTextFieldTemplate) applyMetaValues(ctx context.Context, meta Meta) error {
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
	if meta.KeyboardType != "" {
		template.KeyboardType = meta.KeyboardType
	}
	if meta.Regex != "" {
		template.Regex = meta.Regex
	}
	if meta.PrefixIcon != "" {
		template.TextField.PrefixIcon = &meta.PrefixIcon
	}
	if meta.CustomBorderColor != nil {
		template.CustomBorderColor = meta.CustomBorderColor
	}

	template.applyTitleMetaValues(meta.Title)
	template.applyTextFieldMetaValues(meta.TextField)
	template.applyPlaceholderMetaValues(meta.Placeholder)
	template.applyPrefixTextMetaValues(meta.PrefixText)
	template.applyErrorLabelMetaValues(meta.ErrorLabel)
	template.applyValidationErrorMetaValues(meta.ValidationErrors)

	if meta.IconRight != nil {
		template.IconRight = &IconRigthTemplate{
			Meta: *meta.IconRight,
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
