package countryphonenumbertextfield

import "fmt"

func (template *CountryPhoneNumberTextFieldTemplate) applyMetaValues(meta Meta) {
	if meta.ID != "" {
		template.ID = meta.ID
	}

	if meta.Required != nil {
		template.Required = *meta.Required
	}
	if meta.Title != nil {
		template.Title.Meta.applyMetaValues(*meta.Title)
	}
	fmt.Printf("Test %+v\n", meta.InteractiveTextField)
	if meta.InteractiveTextField != nil {
		template.TextField.applyMetaValues(*meta.InteractiveTextField)
	}

	if meta.CountryPhonePicker != nil {
		template.CountryPhonePicker.applyMetaValues(*meta.CountryPhonePicker)
	}

	//Select Value from CountryPhonePicker.Option from ID Value
	if meta.SelectedValue != nil {
		for i := range template.CountryPhonePicker.Options {
			if template.CountryPhonePicker.Options[i].ID == *meta.SelectedValue {
				template.SelectedValue = template.CountryPhonePicker.Options[i]
			}
		}
	}
}
func (template *InteractiveTextField) applyMetaValues(meta InteractiveTextFieldMeta) {
	if meta.ID != "" {
		template.ID = meta.ID
	}
	if meta.IsEnable != nil {
		template.IsEnable = *meta.IsEnable
	}
	if meta.Required != nil {
		template.Required = *meta.Required
	}
	if meta.KeyboardType != "" {
		template.KeyboardType = meta.KeyboardType
	}
	if meta.MinLength != 0 {
		template.MinLength = meta.MinLength
	}
	if meta.MaxLength != 0 {
		template.MaxLength = meta.MaxLength
	}
	if meta.CustomBorderColor != "" {
		template.CustomBorderColor = meta.CustomBorderColor
	}
	if meta.KeyboardType != "" {
		template.KeyboardType = meta.KeyboardType
	}
	if meta.Title != nil {
		template.Title.applyMetaValues(*meta.Title)
	}
	if meta.ErrorLabel != nil {
		template.ErrorLabel.applyMetaValues(*meta.ErrorLabel)
	}
	if meta.TextField != nil {
		template.TextField.applyMetaValues(*meta.TextField)
	}
	if len(meta.SingleValidation) > 0 {
		singleValidationList := make([]ValidationError, 0, len(meta.SingleValidation))
		for _, meta := range meta.SingleValidation {
			validate := ValidationError{}
			validate.applyMetaValues(meta)
			singleValidationList = append(singleValidationList, validate)
		}
		template.SingleValidation = singleValidationList
	}
}

func (template *CountryPhonePicker) applyMetaValues(meta CountryPhonePickerMeta) {
	if meta.Title != nil {
		template.Title.applyMetaValues(*meta.Title)
	}
	if len(meta.Options) > 0 {
		OptionList := make([]CountryPhonePickerItem, 0, len(meta.Options))
		for _, meta := range meta.Options {
			option := CountryPhonePickerItem{}
			option.applyMetaValues(meta)
			OptionList = append(OptionList, option)
		}
		template.Options = OptionList
	}
}
func (template *CountryPhonePickerItem) applyMetaValues(meta CountryPhonePickerMetaItem) {
	if meta.ID != 0 {
		template.ID = meta.ID
	}
	if meta.MinLength != 0 {
		template.MinLength = meta.MinLength
	}
	if meta.Title != "" {
		template.Title = meta.Title
	}
	if meta.Value != "" {
		template.Value = meta.Value
	}
	if meta.Icon != "" {
		template.Icon = meta.Icon
	}
	if meta.AdditionalInformation != nil {
		template.AdditionalInformation = &Label{}
		template.AdditionalInformation.applyMetaValues(*meta.AdditionalInformation)
	}
	if meta.Detail != nil {
		template.Detail.applyMetaValues(*meta.Detail)
	}
	if meta.LinkedRadioGroup != nil {
		template.LinkedRadioGroup = &LinkedRadioGroup{}
		template.LinkedRadioGroup.applyMetaValues(*meta.LinkedRadioGroup)
	}
	if len(meta.SingleValidation) > 0 {
		singleValidationList := make([]ValidationError, 0, len(meta.SingleValidation))
		for _, meta := range meta.SingleValidation {
			validate := ValidationError{}
			validate.applyMetaValues(meta)
			singleValidationList = append(singleValidationList, validate)
		}
		template.SingleValidation = singleValidationList
	}
}
func (template *LinkedRadioGroup) applyMetaValues(meta LinkedRadioGroupMeta) {
	if meta.ID != "" {
		template.ID = meta.ID
	}
	if meta.Type != "" {
		template.Type = meta.Type
	}
	if meta.Title != nil {
		template.Title.applyMetaValues(*meta.Title)
	}
	if len(meta.Options) > 0 {
		OptionList := make([]LinkedRadioGroupItem, 0, len(meta.Options))
		for _, meta := range meta.Options {
			option := LinkedRadioGroupItem{}
			option.applyMetaValues(meta)
			OptionList = append(OptionList, option)
		}
		template.Options = OptionList
	}
}
func (template *LinkedRadioGroupItem) applyMetaValues(meta LinkedRadioGroupItemMeta) {
	if meta.ID != "" {
		template.ID = meta.ID
	}
	if meta.Label != nil {
		template.Label.applyMetaValues(*meta.Label)
	}
}
func (template *TextField) applyMetaValues(meta TextFieldMeta) {
	if meta.Meta != nil {
		template.Meta.applyMetaValues(*meta.Meta)
	}
	if meta.PlaceHolder != nil {
		template.PlaceHolder.Meta.applyMetaValues(*meta.PlaceHolder)
	}
}

func (template *Label) applyMetaValues(meta LabelMeta) {
	template.Meta.applyMetaValues(meta.Meta)
}

func (template *Text) applyMetaValues(meta TextMeta) {
	if meta.TextColor != "" {
		template.TextColor = meta.TextColor
	}
	if meta.TextAlignment != "" {
		template.TextAlignment = meta.TextAlignment
	}
	if meta.Text != "" {
		template.Text = meta.Text
	}
	if meta.WeightFont != "" {
		template.WeightFont = meta.WeightFont
	}
	if meta.TextSize != 0 {
		template.TextSize = meta.TextSize
	}
}
func (template *ValidationError) applyMetaValues(meta ValidationErrorMeta) {
	if meta.ID != "" {
		template.ID = meta.ID
	}
	if meta.Text != "" {
		template.Text = meta.Text
	}
	if meta.RegexInline != nil {
		template.RegexInline = meta.RegexInline
	}
}
