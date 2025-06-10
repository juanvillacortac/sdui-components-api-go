package interactivetextfieldselector_dep

func (template *InteractiveTextFieldSelectorTemplate) applyMetaValues(meta Meta) {
	if meta.ID != "" {
		template.ID = meta.ID
	}
	if meta.Type != "" {
		template.Type = meta.Type
	}
	template.Required = meta.Required
	template.InteractiveSelector.HasSingleSelection = meta.InteractiveSelector.HasSingleSelection
	items := make([]TemplateItems, len(meta.InteractiveSelector.Items))
	for i, item := range meta.InteractiveSelector.Items {
		items[i] = TemplateItems{
			ID:         item.ID,
			IsEnabled:  item.IsEnabled,
			IsSelected: item.IsSelected,
			Icon:       item.Icon,
		}
		items[i].Label.Meta = item.Label

		if item.InteractiveTextField == nil {
			continue
		}

		items[i].InteractiveTextField = &InteractiveTextFieldTemplate{}
		if len(item.InteractiveTextField.BottomSheet.ContentDescription) > 0 {
			items[i].InteractiveTextField.BottomSheet.Content = make([]ButtonSheetContent, len(item.InteractiveTextField.BottomSheet.ContentDescription))
			for j, content := range item.InteractiveTextField.BottomSheet.ContentDescription {
				items[i].InteractiveTextField.BottomSheet.Content[j].Description.Meta = content
			}
		}
		items[i].InteractiveTextField.BottomSheet.Title.Meta = item.InteractiveTextField.BottomSheet.Title
		items[i].InteractiveTextField.ErrorLabel.Meta = item.InteractiveTextField.ErrorLabel
		items[i].InteractiveTextField.ID = item.InteractiveTextField.ID
		items[i].InteractiveTextField.IsEnable = item.InteractiveTextField.IsEnable
		items[i].InteractiveTextField.KeyboardType = item.InteractiveTextField.KeyboardType
		items[i].InteractiveTextField.MaxLength = item.InteractiveTextField.MaxLength
		items[i].InteractiveTextField.MinLength = item.InteractiveTextField.MinLength
		items[i].InteractiveTextField.Required = item.InteractiveTextField.Required
		items[i].InteractiveTextField.SingleValidation = item.InteractiveTextField.SingleValidation
		items[i].InteractiveTextField.TextField.Meta = item.InteractiveTextField.TextField
		items[i].InteractiveTextField.TextField.PlaceHolder.Meta = item.InteractiveTextField.PlaceHolder
		items[i].InteractiveTextField.Title.Meta = item.InteractiveTextField.Title
		items[i].InteractiveTextField.Type = item.InteractiveTextField.Type

		if item.InteractiveTextField.CustomBorderColor != nil {
			items[i].InteractiveTextField.CustomBorderColor = item.InteractiveTextField.CustomBorderColor

		}

	}
	template.InteractiveSelector.Items = items
}
