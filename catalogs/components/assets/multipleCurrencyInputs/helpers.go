package multiplecurrencyinputs

func (template *MultipleCurrencyInputsTemplate) applyTitleMetaValues(meta TextMeta) {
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
	if meta.TextColor != "" {
		template.Title.Meta.TextAlignment = meta.TextAlignment
	}
}

func (template *MultipleCurrencyInputsTemplate) applyListPickerMetaValues(meta ListPickerHelper) {
	if meta.Title.Text != "" {
		template.ListPicker.Title.Meta.Text = meta.Title.Text
	}
	if meta.Title.TextSize != nil {
		template.ListPicker.Title.Meta.TextSize = *meta.Title.TextSize
	}
	if meta.Title.WeightFont != "" {
		template.ListPicker.Title.Meta.WeightFont = meta.Title.WeightFont
	}
	if meta.Title.TextAlignment != "" {
		template.ListPicker.Title.Meta.TextAlignment = meta.Title.TextAlignment
	}
	if meta.Title.TextColor != "" {
		template.ListPicker.Title.Meta.TextColor = meta.Title.TextColor
	}

	if len(meta.Items) > 0 {
		template.ListPicker.Items = make([]interface{}, 0)
		for _, item := range meta.Items {
			template.ListPicker.Items = append(template.ListPicker.Items, item)
		}
	}

}

func (template *MultipleCurrencyInputsTemplate) applyBottomSheetTitleMetaValues(meta TextMeta) {
	if meta.Text != "" {
		template.BottomSheet.Title.Meta.Text = meta.Text
	}
	if meta.TextSize != nil {
		template.BottomSheet.Title.Meta.TextSize = *meta.TextSize
	}
	if meta.WeightFont != "" {
		template.BottomSheet.Title.Meta.WeightFont = meta.WeightFont
	}
	if meta.TextAlignment != "" {
		template.BottomSheet.Title.Meta.TextAlignment = meta.TextAlignment
	}
	if meta.TextColor != "" {
		template.BottomSheet.Title.Meta.TextColor = meta.TextColor
	}
}

func (template *MultipleCurrencyInputsTemplate) applyTextFieldMetaValues(meta TextMeta) {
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
	if meta.TextAlignment != "" {
		template.TextField.Meta.TextColor = meta.TextColor
	}
}

func (template *MultipleCurrencyInputsTemplate) applyPlaceholderMetaValues(meta TextMeta) {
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
	if meta.TextAlignment != "" {
		template.TextField.PlaceHolder.Meta.TextAlignment = meta.TextAlignment
	}
}

func (template *MultipleCurrencyInputsTemplate) applyAddButtonMetaValues(meta TextMeta) {
	if meta.Text != "" {
		template.AddButton.Title.Meta.Text = meta.Text
	}
	if meta.TextSize != nil {
		template.AddButton.Title.Meta.TextSize = *meta.TextSize
	}
	if meta.WeightFont != "" {
		template.AddButton.Title.Meta.WeightFont = meta.WeightFont
	}
	if meta.TextColor != "" {
		template.AddButton.Title.Meta.TextColor = meta.TextColor
	}
	if meta.TextAlignment != "" {
		template.AddButton.Title.Meta.TextAlignment = meta.TextAlignment
	}
}

func (template *MultipleCurrencyInputsTemplate) applyErrorLabelMetaValues(meta TextMeta) {
	if meta.TextSize != nil {
		template.ErrorLabel.Meta.TextSize = *meta.TextSize
	}
	if meta.WeightFont != "" {
		template.ErrorLabel.Meta.WeightFont = meta.WeightFont
	}
	if meta.TextColor != "" {
		template.ErrorLabel.Meta.TextColor = meta.TextColor
	}
	if meta.Text != "" {
		template.ErrorLabel.Meta.Text = meta.Text
	}
	if meta.TextAlignment != "" {
		template.ErrorLabel.Meta.TextAlignment = meta.TextAlignment
	}
}

func (template *MultipleCurrencyInputsTemplate) applyContentMetaValues(metaValues []ContentHelper) {
	if len(metaValues) > 0 {
		template.BottomSheet.Content = make([]TemplateContentHelper, 0)

		for _, meta := range metaValues {
			templateContent := TemplateContentHelper{}
			if meta.Title.Text != "" {
				templateContent.Title.Meta.Text = meta.Title.Text
			}

			if meta.Title.TextSize != nil {
				templateContent.Title.Meta.TextSize = *meta.Title.TextSize
			}

			if meta.Title.WeightFont != "" {
				templateContent.Title.Meta.WeightFont = meta.Title.WeightFont
			}

			if meta.Title.TextAlignment != "" {
				templateContent.Title.Meta.TextAlignment = meta.Title.TextAlignment
			}

			if meta.Title.TextColor != "" {
				templateContent.Title.Meta.TextColor = meta.Title.TextColor
			}

			if meta.Description.Text != "" {
				templateContent.Description.Meta.Text = meta.Description.Text
			}

			if meta.Description.TextSize != nil {
				templateContent.Description.Meta.TextSize = *meta.Description.TextSize
			}

			if meta.Description.WeightFont != "" {
				templateContent.Description.Meta.WeightFont = meta.Description.WeightFont
			}

			if meta.Description.TextAlignment != "" {
				templateContent.Description.Meta.TextAlignment = meta.Description.TextAlignment
			}

			if meta.Description.TextColor != "" {
				templateContent.Description.Meta.TextColor = meta.Description.TextColor
			}

			template.BottomSheet.Content = append(template.BottomSheet.Content, TemplateContentHelper(templateContent))
		}
	}
}

func (template *MultipleCurrencyInputsTemplate) applyMetaValues(meta Meta) {
	if meta.ID != "" {
		template.ID = meta.ID
	}
	if meta.Value != "" {
		template.TextField.Value = meta.Value
	}
	if meta.MinLength != nil {
		template.TextField.MinLength = *meta.MinLength
	}
	if meta.MaxLength != nil {
		template.TextField.MaxLength = *meta.MaxLength
	}
	if meta.KeyboardType != "" {
		template.TextField.KeyboardType = meta.KeyboardType
	}
	if meta.Regex != "" {
		template.TextField.Regex = meta.Regex
	}
	if meta.RegexInline != "" {
		template.TextField.RegexInline = meta.RegexInline
	}
	if len(meta.CurrencyValues) > 0 {
		template.CurrencyInputsValues = make([]interface{}, 0)
		for _, currencyValue := range meta.CurrencyValues {
			template.CurrencyInputsValues = append(template.CurrencyInputsValues, currencyValue)
		}
	}

	if meta.LimitComponent > 0 {
		template.LimitComponent = meta.LimitComponent
	}

	if len(meta.ValidationErrors) > 0 {
		template.ValidationErrors = meta.ValidationErrors
	}

	template.applyTitleMetaValues(meta.Title)
	template.applyListPickerMetaValues(meta.ListPicker)
	template.applyBottomSheetTitleMetaValues(meta.BottomSheetTitle)
	template.applyTextFieldMetaValues(meta.TextField)
	template.applyPlaceholderMetaValues(meta.Placeholder)
	template.applyAddButtonMetaValues(meta.AddButton)
	template.applyErrorLabelMetaValues(meta.ErrorLabel)
	//template.applyValidationErrorMetaValues(meta.ValidationErrors)
	template.applyContentMetaValues(meta.Content)
}
