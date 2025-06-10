package calculator

func (template *CalculatorTemplate) applyMetaValues(meta Meta) {
	if meta.ID != "" {
		template.ID = meta.ID
	}
	template.IsEnable = meta.IsEnable
	template.Required = meta.Required

	if meta.BottomSheet.Title.Meta.Text != "" {
		template.BottomSheet.Title.Meta.Text = meta.BottomSheet.Title.Meta.Text
	}
	if meta.BottomSheet.Title.Meta.TextAlignment != "" {
		template.BottomSheet.Title.Meta.TextAlignment = meta.BottomSheet.Title.Meta.TextAlignment
	}
	if meta.BottomSheet.Title.Meta.TextColor != "" {
		template.BottomSheet.Title.Meta.TextColor = meta.BottomSheet.Title.Meta.TextColor
	}
	if meta.BottomSheet.Title.Meta.TextSize != 0 {
		template.BottomSheet.Title.Meta.TextSize = meta.BottomSheet.Title.Meta.TextSize
	}
	if meta.BottomSheet.Title.Meta.WeightFont != "" {
		template.BottomSheet.Title.Meta.WeightFont = meta.BottomSheet.Title.Meta.WeightFont
	}
	if meta.BottomSheet.TitleAction.Meta.Text != "" {
		template.BottomSheet.TitleAction.Meta.Text = meta.BottomSheet.TitleAction.Meta.Text
	}
	if meta.BottomSheet.TitleAction.Meta.TextAlignment != "" {
		template.BottomSheet.TitleAction.Meta.TextAlignment = meta.BottomSheet.TitleAction.Meta.TextAlignment
	}
	if meta.BottomSheet.TitleAction.Meta.TextColor != "" {
		template.BottomSheet.TitleAction.Meta.TextColor = meta.BottomSheet.TitleAction.Meta.TextColor
	}
	if meta.BottomSheet.TitleAction.Meta.TextSize != 0 {
		template.BottomSheet.TitleAction.Meta.TextSize = meta.BottomSheet.TitleAction.Meta.TextSize
	}
	if meta.BottomSheet.TitleAction.Meta.WeightFont != "" {
		template.BottomSheet.TitleAction.Meta.WeightFont = meta.BottomSheet.TitleAction.Meta.WeightFont
	}
	if meta.BottomSheet.IconAction.Meta.Icon != "" {
		template.BottomSheet.IconAction.Meta.Icon = meta.BottomSheet.IconAction.Meta.Icon
	}

	for i, content := range meta.BottomSheet.Content {
		if content.Description != nil {
			if content.Description.Meta.Text != "" {
				template.BottomSheet.Content[i].Description.Meta.Text = content.Description.Meta.Text
				template.BottomSheet.Content[i].Description.Meta.TextAlignment = content.Description.Meta.TextAlignment
				template.BottomSheet.Content[i].Description.Meta.TextColor = content.Description.Meta.TextColor
				template.BottomSheet.Content[i].Description.Meta.TextSize = content.Description.Meta.TextSize
				template.BottomSheet.Content[i].Description.Meta.WeightFont = content.Description.Meta.WeightFont
			}
		}

		if content.Title != nil {
			if content.Title.Meta.Text != "" {
				template.BottomSheet.Content[i].Title = &struct {
					Meta struct {
						Text          string `json:"text"`
						TextAlignment string `json:"textAlignment"`
						TextColor     string `json:"textColor"`
						TextSize      int    `json:"textSize"`
						Underline     bool   `json:"underline"`
						WeightFont    string `json:"weightFont"`
					} `json:"meta"`
				}{}
				template.BottomSheet.Content[i].Title.Meta.Text = content.Title.Meta.Text
				template.BottomSheet.Content[i].Title.Meta.TextAlignment = content.Title.Meta.TextAlignment
				template.BottomSheet.Content[i].Title.Meta.TextColor = content.Title.Meta.TextColor
				template.BottomSheet.Content[i].Title.Meta.TextSize = content.Title.Meta.TextSize
				template.BottomSheet.Content[i].Title.Meta.WeightFont = content.Title.Meta.WeightFont
				if content.Title.Meta.Underline != template.BottomSheet.Content[i].Title.Meta.Underline {
					template.BottomSheet.Content[i].Title.Meta.Underline = content.Title.Meta.Underline
				}

			}

		}
	}
	for j, linecontent := range meta.Collection {
		for i, content := range linecontent {

			if content.Description != nil {
				if content.Description.Meta.Text != "" {
					template.Collection[j][i].Description.Meta.Text = content.Description.Meta.Text
					template.Collection[j][i].Description.Meta.TextAlignment = content.Description.Meta.TextAlignment
					//template.Collection[j][i].Description.Meta.TextColor = content.Description.Meta.TextColor
					template.Collection[j][i].Description.Meta.TextSize = content.Description.Meta.TextSize
					template.Collection[j][i].Description.Meta.WeightFont = content.Description.Meta.WeightFont
				}
			}

			if content.Title != nil {
				if content.Title.Meta.Text != "" {
					template.Collection[j][i].Title.Meta.Text = content.Title.Meta.Text
					template.Collection[j][i].Title.Meta.TextAlignment = content.Title.Meta.TextAlignment
					//template.Collection[j][i].Title.Meta.TextColor = content.Title.Meta.TextColor
					template.Collection[j][i].Title.Meta.TextSize = content.Title.Meta.TextSize
					template.Collection[j][i].Title.Meta.WeightFont = content.Title.Meta.WeightFont
				}
			}
		}
	}

	// SelectedValue
	if meta.ListPicker.SelectedValue.ID != 0 {
		template.ListPicker.SelectedValue.ID = meta.ListPicker.SelectedValue.ID
	}

	if meta.ListPicker.SelectedValue.Value != "" {
		template.ListPicker.SelectedValue.Value = meta.ListPicker.SelectedValue.Value
	}

	if len(meta.ListPicker.Items) > 0 {
		template.ListPicker.Items = meta.ListPicker.Items
	}

	if meta.ListPicker.Title.Meta.Text != "" {
		template.ListPicker.Title.Meta.Text = meta.ListPicker.Title.Meta.Text
	}
	if meta.ListPicker.Title.Meta.TextColor != "" {
		template.ListPicker.Title.Meta.TextColor = meta.ListPicker.Title.Meta.TextColor
	}
	if meta.ListPicker.Title.Meta.TextSize != 0 {
		template.ListPicker.Title.Meta.TextSize = meta.ListPicker.Title.Meta.TextSize
	}
	if meta.ListPicker.Title.Meta.WeightFont != "" {
		template.ListPicker.Title.Meta.WeightFont = meta.ListPicker.Title.Meta.WeightFont
	}
	if meta.ListPicker.Title.Meta.TextAlignment != "" {
		template.ListPicker.Title.Meta.TextAlignment = meta.ListPicker.Title.Meta.TextAlignment
	}

	// SliderAmount
	template.SliderAmount.IsEditable = meta.SliderAmount.IsEditable
	if meta.SliderAmount.MaxAmountTitle.Meta.Text != "" {
		template.SliderAmount.MaxAmountTitle.Meta.Text = meta.SliderAmount.MaxAmountTitle.Meta.Text
	}
	if meta.SliderAmount.MaxAmountTitle.Meta.TextAlignment != "" {
		template.SliderAmount.MaxAmountTitle.Meta.TextAlignment = meta.SliderAmount.MaxAmountTitle.Meta.TextAlignment
	}
	if meta.SliderAmount.MaxAmountTitle.Meta.TextColor != "" {
		template.SliderAmount.MaxAmountTitle.Meta.TextColor = meta.SliderAmount.MaxAmountTitle.Meta.TextColor
	}
	if meta.SliderAmount.MaxAmountTitle.Meta.TextSize != 0 {
		template.SliderAmount.MaxAmountTitle.Meta.TextSize = meta.SliderAmount.MaxAmountTitle.Meta.TextSize
	}
	if meta.SliderAmount.MaxAmountTitle.Meta.WeightFont != "" {
		template.SliderAmount.MaxAmountTitle.Meta.WeightFont = meta.SliderAmount.MaxAmountTitle.Meta.WeightFont
	}
	if meta.SliderAmount.Meta.InitialAmount > 0 {
		template.SliderAmount.Meta.InitialAmount = meta.SliderAmount.Meta.InitialAmount
	}
	if meta.SliderAmount.Meta.MaxAmount > 0 {
		template.SliderAmount.Meta.MaxAmount = meta.SliderAmount.Meta.MaxAmount
	}
	if meta.SliderAmount.Meta.MaxTrackTint != "" {
		template.SliderAmount.Meta.MaxTrackTint = meta.SliderAmount.Meta.MaxTrackTint
	}
	if meta.SliderAmount.Meta.MinAmount > 0 {
		template.SliderAmount.Meta.MinAmount = meta.SliderAmount.Meta.MinAmount
	}

	if meta.SliderAmount.Meta.MinTrackTint != "" {
		template.SliderAmount.Meta.MinTrackTint = meta.SliderAmount.Meta.MinTrackTint
	}
	if meta.SliderAmount.Meta.Range > 0 {
		template.SliderAmount.Meta.Range = meta.SliderAmount.Meta.Range
	}

	if meta.SliderAmount.MinAmountTitle.Meta.Text != "" {
		template.SliderAmount.MinAmountTitle.Meta.Text = meta.SliderAmount.MinAmountTitle.Meta.Text
	}
	if meta.SliderAmount.MinAmountTitle.Meta.TextAlignment != "" {
		template.SliderAmount.MinAmountTitle.Meta.TextAlignment = meta.SliderAmount.MinAmountTitle.Meta.TextAlignment
	}
	if meta.SliderAmount.MinAmountTitle.Meta.TextColor != "" {
		template.SliderAmount.MinAmountTitle.Meta.TextColor = meta.SliderAmount.MinAmountTitle.Meta.TextColor
	}
	if meta.SliderAmount.MinAmountTitle.Meta.TextSize != 0 {
		template.SliderAmount.MinAmountTitle.Meta.TextSize = meta.SliderAmount.MinAmountTitle.Meta.TextSize
	}
	if meta.SliderAmount.MinAmountTitle.Meta.WeightFont != "" {
		template.SliderAmount.MinAmountTitle.Meta.WeightFont = meta.SliderAmount.MinAmountTitle.Meta.WeightFont
	}

	// QuotationAmount
	if meta.SliderAmount.QuotationAmount.Currency.Meta.Text != "" {
		template.SliderAmount.QuotationAmount.Currency.Meta.Text = meta.SliderAmount.QuotationAmount.Currency.Meta.Text
	}
	if meta.SliderAmount.QuotationAmount.Currency.Meta.TextAlignment != "" {
		template.SliderAmount.QuotationAmount.Currency.Meta.TextAlignment = meta.SliderAmount.QuotationAmount.Currency.Meta.TextAlignment
	}
	if meta.SliderAmount.QuotationAmount.Currency.Meta.TextColor != "" {
		template.SliderAmount.QuotationAmount.Currency.Meta.TextColor = meta.SliderAmount.QuotationAmount.Currency.Meta.TextColor
	}
	if meta.SliderAmount.QuotationAmount.Currency.Meta.TextSize != 0 {
		template.SliderAmount.QuotationAmount.Currency.Meta.TextSize = meta.SliderAmount.QuotationAmount.Currency.Meta.TextSize
	}
	if meta.SliderAmount.QuotationAmount.Currency.Meta.WeightFont != "" {
		template.SliderAmount.QuotationAmount.Currency.Meta.WeightFont = meta.SliderAmount.QuotationAmount.Currency.Meta.WeightFont
	}
	if meta.SliderAmount.QuotationAmount.Meta.Text != "" {
		template.SliderAmount.QuotationAmount.Meta.Text = meta.SliderAmount.QuotationAmount.Meta.Text
	}
	if meta.SliderAmount.QuotationAmount.Meta.TextColor != "" {
		template.SliderAmount.QuotationAmount.Meta.TextColor = meta.SliderAmount.QuotationAmount.Meta.TextColor
	}
	if meta.SliderAmount.QuotationAmount.Meta.TextSize != 0 {
		template.SliderAmount.QuotationAmount.Meta.TextSize = meta.SliderAmount.QuotationAmount.Meta.TextSize
	}
	if meta.SliderAmount.QuotationAmount.Meta.WeightFont != "" {
		template.SliderAmount.QuotationAmount.Meta.WeightFont = meta.SliderAmount.QuotationAmount.Meta.WeightFont
	}
	if meta.SliderAmount.QuotationAmount.PlaceHolder.Meta.Text != "" {
		template.SliderAmount.QuotationAmount.PlaceHolder.Meta.Text = meta.SliderAmount.QuotationAmount.PlaceHolder.Meta.Text
	}
	if meta.SliderAmount.QuotationAmount.PlaceHolder.Meta.TextColor != "" {
		template.SliderAmount.QuotationAmount.PlaceHolder.Meta.TextColor = meta.SliderAmount.QuotationAmount.PlaceHolder.Meta.TextColor
	}
	if meta.SliderAmount.QuotationAmount.PlaceHolder.Meta.TextSize != 0 {
		template.SliderAmount.QuotationAmount.PlaceHolder.Meta.TextSize = meta.SliderAmount.QuotationAmount.PlaceHolder.Meta.TextSize
	}
	if meta.SliderAmount.QuotationAmount.PlaceHolder.Meta.WeightFont != "" {
		template.SliderAmount.QuotationAmount.PlaceHolder.Meta.WeightFont = meta.SliderAmount.QuotationAmount.PlaceHolder.Meta.WeightFont
	}
	if meta.SliderAmount.QuotationAmount.PlaceHolder.Meta.TextAlignment != "" {
		template.SliderAmount.QuotationAmount.PlaceHolder.Meta.TextAlignment = meta.SliderAmount.QuotationAmount.PlaceHolder.Meta.TextAlignment
	}
	// SliderAmount Title
	if meta.SliderAmount.Title.Meta.Text != "" {
		template.SliderAmount.Title.Meta.Text = meta.SliderAmount.Title.Meta.Text
	}
	if meta.SliderAmount.Title.Meta.TextAlignment != "" {
		template.SliderAmount.Title.Meta.TextAlignment = meta.SliderAmount.Title.Meta.TextAlignment
	}
	if meta.SliderAmount.Title.Meta.TextColor != "" {
		template.SliderAmount.Title.Meta.TextColor = meta.SliderAmount.Title.Meta.TextColor
	}
	if meta.SliderAmount.Title.Meta.TextSize != 0 {
		template.SliderAmount.Title.Meta.TextSize = meta.SliderAmount.Title.Meta.TextSize
	}
	if meta.SliderAmount.Title.Meta.WeightFont != "" {
		template.SliderAmount.Title.Meta.WeightFont = meta.SliderAmount.Title.Meta.WeightFont
	}

}
