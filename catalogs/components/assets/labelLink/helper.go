package labellink

import "fmt"

func (template *LabelLinkTemplate) applyMetaValues(meta Meta) {
	// ID
	if meta.ID != "" {
		template.ID = meta.ID
	}
	// Type
	if meta.Type != "" {
		template.Type = meta.Type
	}

	fmt.Println("Meta", meta)

	template.IsInternalDisplay = meta.IsInternalDisplay
	// Meta
	if meta.Meta.LinkColor != "" {
		template.Meta.LinkColor = meta.Meta.LinkColor
	}
	if meta.Meta.LinkText != "" {
		template.Meta.LinkText = meta.Meta.LinkText
	}
	if meta.Meta.Text != "" {
		template.Meta.Text = meta.Meta.Text
	}
	if meta.Meta.TextAlignment != "" {
		template.Meta.TextAlignment = meta.Meta.TextAlignment
	}
	if meta.Meta.TextColor != "" {
		template.Meta.TextColor = meta.Meta.TextColor
	}
	if meta.Meta.TextSize != 0 {
		template.Meta.TextSize = meta.Meta.TextSize
	}
	if meta.Meta.URL != "" {
		template.Meta.URL = meta.Meta.URL
	}
	if meta.Meta.WeightFont != "" {
		template.Meta.WeightFont = meta.Meta.WeightFont
	}
}
