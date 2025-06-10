package checkboxtermsandconditions

func (template *CheckboxTermsAndConditionsTemplate) applyMetaValues(meta Meta) {
	// BottomSheet Content

	if !meta.BottomSheet.ReplaceContent {
		for i, content := range meta.BottomSheet.Content {
			if len(template.BottomSheet.Content) > i {
				if content.Description != nil && content.Description.Meta.Text != "" {
					if template.BottomSheet.Content[i].Description == nil {
						template.BottomSheet.Content[i].Description = new(struct {
							Meta struct {
								Text          string `json:"text"`
								TextAlignment string `json:"textAlignment"`
								TextColor     string `json:"textColor"`
								TextSize      int    `json:"textSize"`
								WeightFont    string `json:"weightFont"`
							} `json:"meta"`
						})
					}
					template.BottomSheet.Content[i].Description.Meta.Text = content.Description.Meta.Text
					template.BottomSheet.Content[i].Description.Meta.TextAlignment = content.Description.Meta.TextAlignment
					template.BottomSheet.Content[i].Description.Meta.TextColor = content.Description.Meta.TextColor
					template.BottomSheet.Content[i].Description.Meta.TextSize = content.Description.Meta.TextSize
					template.BottomSheet.Content[i].Description.Meta.WeightFont = content.Description.Meta.WeightFont
				}
				if content.Title != nil && content.Title.Meta.Text != "" {
					if template.BottomSheet.Content[i].Title == nil {
						template.BottomSheet.Content[i].Title = new(struct {
							Meta struct {
								Text          string `json:"text"`
								TextAlignment string `json:"textAlignment"`
								TextColor     string `json:"textColor"`
								TextSize      int    `json:"textSize"`
								Underline     bool   `json:"underline,omitempty"`
								URL           string `json:"url,omitempty"`
								WeightFont    string `json:"weightFont"`
							} `json:"meta"`
						})
					}
					template.BottomSheet.Content[i].Title.Meta.Text = content.Title.Meta.Text
					template.BottomSheet.Content[i].Title.Meta.TextAlignment = content.Title.Meta.TextAlignment
					template.BottomSheet.Content[i].Title.Meta.TextColor = content.Title.Meta.TextColor
					template.BottomSheet.Content[i].Title.Meta.TextSize = content.Title.Meta.TextSize
					template.BottomSheet.Content[i].Title.Meta.Underline = content.Title.Meta.Underline
					template.BottomSheet.Content[i].Title.Meta.URL = content.Title.Meta.URL
					template.BottomSheet.Content[i].Title.Meta.WeightFont = content.Title.Meta.WeightFont
				}
			}
		}
	} else {
		template.BottomSheet.Content = make([]struct {
			Description *struct {
				Meta struct {
					Text          string "json:\"text\""
					TextAlignment string "json:\"textAlignment\""
					TextColor     string "json:\"textColor\""
					TextSize      int    "json:\"textSize\""
					WeightFont    string "json:\"weightFont\""
				} "json:\"meta\""
			} "json:\"description,omitempty\""
			Title *struct {
				Meta struct {
					Text          string "json:\"text\""
					TextAlignment string "json:\"textAlignment\""
					TextColor     string "json:\"textColor\""
					TextSize      int    "json:\"textSize\""
					Underline     bool   "json:\"underline,omitempty\""
					URL           string "json:\"url,omitempty\""
					WeightFont    string "json:\"weightFont\""
				} "json:\"meta\""
			} "json:\"title,omitempty\""
		}, 0)

		for _, content := range meta.BottomSheet.Content {
			templateContent := struct {
				Description *struct {
					Meta struct {
						Text          string "json:\"text\""
						TextAlignment string "json:\"textAlignment\""
						TextColor     string "json:\"textColor\""
						TextSize      int    "json:\"textSize\""
						WeightFont    string "json:\"weightFont\""
					} "json:\"meta\""
				} "json:\"description,omitempty\""
				Title *struct {
					Meta struct {
						Text          string "json:\"text\""
						TextAlignment string "json:\"textAlignment\""
						TextColor     string "json:\"textColor\""
						TextSize      int    "json:\"textSize\""
						Underline     bool   "json:\"underline,omitempty\""
						URL           string "json:\"url,omitempty\""
						WeightFont    string "json:\"weightFont\""
					} "json:\"meta\""
				} "json:\"title,omitempty\""
			}{}
			if content.Description != nil && content.Description.Meta.Text != "" {
				templateContent.Description = new(struct {
					Meta struct {
						Text          string `json:"text"`
						TextAlignment string `json:"textAlignment"`
						TextColor     string `json:"textColor"`
						TextSize      int    `json:"textSize"`
						WeightFont    string `json:"weightFont"`
					} `json:"meta"`
				})
				templateContent.Description.Meta.Text = content.Description.Meta.Text
				templateContent.Description.Meta.TextAlignment = content.Description.Meta.TextAlignment
				templateContent.Description.Meta.TextColor = content.Description.Meta.TextColor
				templateContent.Description.Meta.TextSize = content.Description.Meta.TextSize
				templateContent.Description.Meta.WeightFont = content.Description.Meta.WeightFont
			}
			if content.Title != nil && content.Title.Meta.Text != "" {
				templateContent.Title = new(struct {
					Meta struct {
						Text          string `json:"text"`
						TextAlignment string `json:"textAlignment"`
						TextColor     string `json:"textColor"`
						TextSize      int    `json:"textSize"`
						Underline     bool   `json:"underline,omitempty"`
						URL           string `json:"url,omitempty"`
						WeightFont    string `json:"weightFont"`
					} `json:"meta"`
				})
				templateContent.Title.Meta.Text = content.Title.Meta.Text
				templateContent.Title.Meta.TextAlignment = content.Title.Meta.TextAlignment
				templateContent.Title.Meta.TextColor = content.Title.Meta.TextColor
				templateContent.Title.Meta.TextSize = content.Title.Meta.TextSize
				templateContent.Title.Meta.Underline = content.Title.Meta.Underline
				templateContent.Title.Meta.URL = content.Title.Meta.URL
				templateContent.Title.Meta.WeightFont = content.Title.Meta.WeightFont
			}
			template.BottomSheet.Content = append(template.BottomSheet.Content, templateContent)
		}
	}

	// BottomSheet Title Meta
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

	// DefaultValue
	template.DefaultValue = meta.DefaultValue

	// ID
	if meta.ID != "" {
		template.ID = meta.ID
	}

	// IsEnabled
	template.IsEnabled = meta.IsEnabled

	// Required
	template.Required = meta.Required

	// SelectedValue
	template.SelectedValue = meta.SelectedValue

	// TitleWithLink Meta
	if meta.TitleWithLink.Meta.Text != "" {
		template.TitleWithLink.Meta.Text = meta.TitleWithLink.Meta.Text
	}
	if meta.TitleWithLink.Meta.LinkText != "" {
		template.TitleWithLink.Meta.LinkText = meta.TitleWithLink.Meta.LinkText
	}
	if meta.TitleWithLink.Meta.TextAlignment != "" {
		template.TitleWithLink.Meta.TextAlignment = meta.TitleWithLink.Meta.TextAlignment
	}
	if meta.TitleWithLink.Meta.TextColor != "" {
		template.TitleWithLink.Meta.TextColor = meta.TitleWithLink.Meta.TextColor
	}
	if meta.TitleWithLink.Meta.TextSize != 0 {
		template.TitleWithLink.Meta.TextSize = meta.TitleWithLink.Meta.TextSize
	}
	if meta.TitleWithLink.Meta.URL != "" {
		template.TitleWithLink.Meta.URL = meta.TitleWithLink.Meta.URL
	}
	if meta.TitleWithLink.Meta.WeightFont != "" {
		template.TitleWithLink.Meta.WeightFont = meta.TitleWithLink.Meta.WeightFont
	}
	if meta.TitleWithLink.Meta.LinkColor != nil {
		template.TitleWithLink.Meta.LinkColor = meta.TitleWithLink.Meta.LinkColor
	}

	// Type
	if meta.Type != "" {
		template.Type = meta.Type
	}
}
