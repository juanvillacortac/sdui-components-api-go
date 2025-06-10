package interactiveflowselector

import "context"

func (template *InteractiveFlowSelectorTemplate) applyMetaValues(ctx context.Context, meta Meta) {
	if meta.ID != "" {
		template.ID = meta.ID
	}

	template.Required = meta.Required

	items := make([]Items, len(meta.InteractiveSelector.Items))
	for i, item := range meta.InteractiveSelector.Items {
		items[i] = Items{
			ID:         item.ID,
			IsEnabled:  item.IsEnabled,
			IsSelected: item.IsSelected,
			Icon:       item.Icon,
		}
		items[i].Label = item.Label

		items[i].ID = item.ID
		items[i].Icon = item.Icon
		items[i].IsEnabled = item.IsEnabled
		items[i].IsSelected = item.IsSelected
		items[i].Label = item.Label
		items[i].Label.Meta.SecondaryText = item.Label.Meta.SecondaryText
		items[i].Label.Meta.SecondaryTextColor = item.Label.Meta.SecondaryTextColor
		items[i].Label.Meta.Text = item.Label.Meta.Text
		items[i].Label.Meta.TextAlignment = item.Label.Meta.TextAlignment
		items[i].Label.Meta.TextSize = item.Label.Meta.TextSize
		items[i].Label.Meta.WeightFont = item.Label.Meta.WeightFont
		items[i].Label.Meta.TextColor = item.Label.Meta.TextColor
		items[i].Label.Meta.DisabledTextColor = item.Label.Meta.DisabledTextColor

		if item.DisabledColor != "" {
			items[i].DisabledColor = item.DisabledColor
		} else {
			// default color
			items[i].DisabledColor = "#D3D5D5"
		}
	}

	template.InteractiveSelector.Items = items

	template.InteractiveSelector.HasSingleSelection = meta.InteractiveSelector.HasSingleSelection
}
