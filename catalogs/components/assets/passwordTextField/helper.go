package passwordtextfield

func (template *PasswordTextFieldTemplate) applyMetaValues(meta Meta) {
	if meta.ID != "" {
		template.ID = meta.ID
	}
	if meta.IsEnable != nil {
		template.IsEnable = *meta.IsEnable
	}
	if meta.Required != nil {
		template.Required = *meta.Required
	}

	if meta.MinLength != 0 {
		template.MinLength = meta.MinLength
	}
	if meta.MaxLength != 0 {
		template.MaxLength = meta.MaxLength
	}
	if meta.KeyboardType != "" {
		template.KeyboardType = meta.KeyboardType
	}
	if meta.CustomBorderColor != "" {
		template.CustomBorderColor = meta.CustomBorderColor
	}
	if meta.RightIcon != "" {
		template.RightIcon.Meta.Icon = meta.RightIcon
	}
	template.applyValidationErrorValues(meta.SingleValidation, meta.MultipleValidation)

	template.Title.Meta.applyTextValues(meta.Title.Meta)
	template.ErrorLabel.Meta.applyTextValues(meta.ErrorLabel.Meta)
	template.InformativeLabel.Meta.applyTextValues(meta.InformativeLabel.Meta)
	template.TextField.applyInteractiveTextFieldValues(meta.TextField)
}

func (template *Text) applyTextValues(meta TextMeta) {
	if meta.Color != "" {
		template.Color = meta.Color
	}
	if meta.TextAlignment != nil {
		template.TextAlignment = meta.TextAlignment
	}
	if meta.Value != "" {
		template.Value = meta.Value
	}
	if meta.WeightFont != "" {
		template.WeightFont = meta.WeightFont
	}
	if meta.Size != nil {
		template.Size = meta.Size
	}
}

func (template *TextField) applyInteractiveTextFieldValues(meta TextFieldMeta) {
	template.Meta.applyTextValues(meta.Meta)
	template.PlaceHolder.applyTextValues(meta.Meta)
}

func (template *PasswordTextFieldTemplate) applyValidationErrorValues(singleValidation []ValidationErrorMeta, multipleValidation []ValidationErrorMeta) {
	if len(singleValidation) != 0 {
		singleValidationList := make([]ValidationError, 0, len(singleValidation))
		for _, meta := range singleValidation {
			validate := ValidationError{}
			if meta.ID != "" {
				validate.ID = meta.ID
			}
			if meta.RegexInline != nil {
				validate.RegexInline = *meta.RegexInline
			}
			if meta.Text != "" {
				validate.Text = meta.Text
			}
			singleValidationList = append(singleValidationList, validate)
		}
		template.SingleValidation = singleValidationList
	}

	if len(multipleValidation) != 0 {
		multiValidationList := make([]ValidationError, 0, len(multipleValidation))
		for _, meta := range multiValidationList {
			validate := ValidationError{}
			if meta.ID != "" {
				validate.ID = meta.ID
			}
			if meta.Text != "" {
				validate.Text = meta.Text
			}
			multiValidationList = append(multiValidationList, validate)
		}
		template.MultipleValidation = multiValidationList
	}
}
