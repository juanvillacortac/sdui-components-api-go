package interactivecard

func (template *InteractiveCardTemplate) applyMetaValues(meta Meta) {
	// Card Horizontal
	if meta.Card.Horizontal.Image != "" {
		template.Card.Horizontal.Image = meta.Card.Horizontal.Image
	}
	template.Card.Horizontal.IsDefault = meta.Card.Horizontal.IsDefault

	// Card ID
	if meta.Card.ID != "" {
		template.Card.ID = meta.Card.ID
	}

	// Card Vertical
	if meta.Card.Vertical.Image != "" {
		template.Card.Vertical.Image = meta.Card.Vertical.Image
	}
	template.Card.Vertical.IsDefault = meta.Card.Vertical.IsDefault

	// ID
	if meta.ID != "" {
		template.ID = meta.ID
	}

	// InteractiveTextField ErrorLabel Meta
	if meta.InteractiveTextField.ErrorLabel.Meta.TextColor != "" {
		template.InteractiveTextField.ErrorLabel.Meta.TextColor = meta.InteractiveTextField.ErrorLabel.Meta.TextColor
	}
	if meta.InteractiveTextField.ErrorLabel.Meta.TextSize != 0 {
		template.InteractiveTextField.ErrorLabel.Meta.TextSize = meta.InteractiveTextField.ErrorLabel.Meta.TextSize
	}
	if meta.InteractiveTextField.ErrorLabel.Meta.WeightFont != "" {
		template.InteractiveTextField.ErrorLabel.Meta.WeightFont = meta.InteractiveTextField.ErrorLabel.Meta.WeightFont
	}
	if meta.InteractiveTextField.ID != "" {
		template.InteractiveTextField.ID = meta.InteractiveTextField.ID
	}
	template.InteractiveTextField.IsEnable = meta.InteractiveTextField.IsEnable

	template.InteractiveTextField.Required = meta.InteractiveTextField.Required
	// InteractiveTextField KeyboardType
	if meta.InteractiveTextField.KeyboardType != "" {
		template.InteractiveTextField.KeyboardType = meta.InteractiveTextField.KeyboardType
	}

	// InteractiveTextField MaxLength
	if meta.InteractiveTextField.MaxLength != 0 {
		template.InteractiveTextField.MaxLength = meta.InteractiveTextField.MaxLength
	}

	// InteractiveTextField MinLength
	if meta.InteractiveTextField.MinLength != 0 {
		template.InteractiveTextField.MinLength = meta.InteractiveTextField.MinLength
	}

	// InteractiveTextField Regex
	if meta.InteractiveTextField.Regex != "" {
		template.InteractiveTextField.Regex = meta.InteractiveTextField.Regex
	}

	// InteractiveTextField SingleValidation
	for _, validation := range meta.InteractiveTextField.SingleValidation {
		if validation.ID != "" {
			template.InteractiveTextField.SingleValidation = append(template.InteractiveTextField.SingleValidation, validation)
		}
	}

	// InteractiveTextField TextField Meta
	if meta.InteractiveTextField.TextField.Meta.Text != "" {
		template.InteractiveTextField.TextField.Meta.Text = meta.InteractiveTextField.TextField.Meta.Text
	}
	if meta.InteractiveTextField.TextField.Meta.TextColor != "" {
		template.InteractiveTextField.TextField.Meta.TextColor = meta.InteractiveTextField.TextField.Meta.TextColor
	}
	if meta.InteractiveTextField.TextField.Meta.TextSize != 0 {
		template.InteractiveTextField.TextField.Meta.TextSize = meta.InteractiveTextField.TextField.Meta.TextSize
	}
	if meta.InteractiveTextField.TextField.Meta.WeightFont != "" {
		template.InteractiveTextField.TextField.Meta.WeightFont = meta.InteractiveTextField.TextField.Meta.WeightFont
	}

	// InteractiveTextField TextField PlaceHolder Meta
	if meta.InteractiveTextField.TextField.PlaceHolder.Meta.Text != "" {
		template.InteractiveTextField.TextField.PlaceHolder.Meta.Text = meta.InteractiveTextField.TextField.PlaceHolder.Meta.Text
	}
	if meta.InteractiveTextField.TextField.PlaceHolder.Meta.TextColor != "" {
		template.InteractiveTextField.TextField.PlaceHolder.Meta.TextColor = meta.InteractiveTextField.TextField.PlaceHolder.Meta.TextColor
	}
	if meta.InteractiveTextField.TextField.PlaceHolder.Meta.TextSize != 0 {
		template.InteractiveTextField.TextField.PlaceHolder.Meta.TextSize = meta.InteractiveTextField.TextField.PlaceHolder.Meta.TextSize
	}
	if meta.InteractiveTextField.TextField.PlaceHolder.Meta.WeightFont != "" {
		template.InteractiveTextField.TextField.PlaceHolder.Meta.WeightFont = meta.InteractiveTextField.TextField.PlaceHolder.Meta.WeightFont
	}

	// InteractiveTextField Title Meta
	if meta.InteractiveTextField.Title.Meta.Text != "" {
		template.InteractiveTextField.Title.Meta.Text = meta.InteractiveTextField.Title.Meta.Text
	}
	if meta.InteractiveTextField.Title.Meta.TextColor != "" {
		template.InteractiveTextField.Title.Meta.TextColor = meta.InteractiveTextField.Title.Meta.TextColor
	}
	if meta.InteractiveTextField.Title.Meta.TextSize != 0 {
		template.InteractiveTextField.Title.Meta.TextSize = meta.InteractiveTextField.Title.Meta.TextSize
	}
	if meta.InteractiveTextField.Title.Meta.WeightFont != "" {
		template.InteractiveTextField.Title.Meta.WeightFont = meta.InteractiveTextField.Title.Meta.WeightFont
	}

	// InteractiveTextField Value
	if meta.InteractiveTextField.Value != "" {
		template.InteractiveTextField.Value = meta.InteractiveTextField.Value
	}

	// LabelIcon Icon Meta
	if meta.LabelIcon.Icon.Meta.ForegroundColor != "" {
		template.LabelIcon.Icon.Meta.ForegroundColor = meta.LabelIcon.Icon.Meta.ForegroundColor
	}
	if meta.LabelIcon.Icon.Meta.Gravity != "" {
		template.LabelIcon.Icon.Meta.Gravity = meta.LabelIcon.Icon.Meta.Gravity
	}
	if meta.LabelIcon.Icon.Meta.Icon != "" {
		template.LabelIcon.Icon.Meta.Icon = meta.LabelIcon.Icon.Meta.Icon
	}

	// LabelIcon Label Meta
	if meta.LabelIcon.Label.Meta.Text != "" {
		template.LabelIcon.Label.Meta.Text = meta.LabelIcon.Label.Meta.Text
	}
	if meta.LabelIcon.Label.Meta.TextAlignment != "" {
		template.LabelIcon.Label.Meta.TextAlignment = meta.LabelIcon.Label.Meta.TextAlignment
	}
	if meta.LabelIcon.Label.Meta.TextColor != "" {
		template.LabelIcon.Label.Meta.TextColor = meta.LabelIcon.Label.Meta.TextColor
	}
	if meta.LabelIcon.Label.Meta.TextSize != 0 {
		template.LabelIcon.Label.Meta.TextSize = meta.LabelIcon.Label.Meta.TextSize
	}
	if meta.LabelIcon.Label.Meta.WeightFont != "" {
		template.LabelIcon.Label.Meta.WeightFont = meta.LabelIcon.Label.Meta.WeightFont
	}

	// Type
	if meta.Type != "" {
		template.Type = meta.Type
	}
}
