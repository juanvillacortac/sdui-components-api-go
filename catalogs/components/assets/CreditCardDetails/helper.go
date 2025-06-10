package creditcarddetails

func (template *CreditCardDetailsTemplate) applyMetaValues(meta Meta) {
	// CardDetails
	for i, row := range meta.CardDetails {
		for j, item := range row {
			if item.Description.Meta.Text != "" {
				template.CardDetails[i][j].Description.Meta.Text = item.Description.Meta.Text
			}
			if item.Description.Meta.TextAlignment != "" {
				template.CardDetails[i][j].Description.Meta.TextAlignment = item.Description.Meta.TextAlignment
			}
			if item.Description.Meta.TextColor != "" {
				template.CardDetails[i][j].Description.Meta.TextColor = item.Description.Meta.TextColor
			}
			if item.Description.Meta.TextSize != 0 {
				template.CardDetails[i][j].Description.Meta.TextSize = item.Description.Meta.TextSize
			}
			if item.Description.Meta.WeightFont != "" {
				template.CardDetails[i][j].Description.Meta.WeightFont = item.Description.Meta.WeightFont
			}

			if item.Title.Meta.Text != "" {
				template.CardDetails[i][j].Title.Meta.Text = item.Title.Meta.Text
			}
			if item.Title.Meta.TextAlignment != "" {
				template.CardDetails[i][j].Title.Meta.TextAlignment = item.Title.Meta.TextAlignment
			}
			if item.Title.Meta.TextColor != "" {
				template.CardDetails[i][j].Title.Meta.TextColor = item.Title.Meta.TextColor
			}
			if item.Title.Meta.TextSize != 0 {
				template.CardDetails[i][j].Title.Meta.TextSize = item.Title.Meta.TextSize
			}
			if item.Title.Meta.WeightFont != "" {
				template.CardDetails[i][j].Title.Meta.WeightFont = item.Title.Meta.WeightFont
			}
		}
	}

	// Top-level fields
	if meta.CardImage != "" {
		template.CardImage = meta.CardImage
	}
	if meta.ID != "" {
		template.ID = meta.ID
	}
	if meta.Type != "" {
		template.Type = meta.Type
	}
}
