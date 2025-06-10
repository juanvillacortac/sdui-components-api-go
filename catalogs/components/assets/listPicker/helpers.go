package listpicker

import (
	"context"
	"strconv"
	"strings"

	"bitbucket.org/bakingthecookie/sdui-core-go/pkg/dynpages"
)

func (template *ListPickerTemplate) applySearchTextMetaValues(meta *SearchTextMeta) {
	if meta == nil {
		template.ListPicker.SearchText = nil
		return
	}
	if template.ListPicker.SearchText == nil {
		template.ListPicker.SearchText = &TemplateSearchText{}
	}
	if meta.Text != "" {
		template.ListPicker.SearchText.Meta.Text = meta.Text
	}
	if meta.TextSize != nil {
		template.ListPicker.SearchText.Meta.TextSize = *meta.TextSize
	}
	if meta.WeightFont != "" {
		template.ListPicker.SearchText.Meta.WeightFont = meta.WeightFont
	}
	if meta.TextAlignment != "" {
		template.ListPicker.SearchText.Meta.TextAlignment = meta.TextAlignment
	}
	if meta.TextColor != "" {
		template.ListPicker.SearchText.Meta.TextColor = meta.TextColor
	}
	if meta.PlaceHolder.Text != "" {
		template.ListPicker.SearchText.PlaceHolder.Meta.Text = meta.PlaceHolder.Text
	}
	if meta.PlaceHolder.TextSize != nil {
		template.ListPicker.SearchText.PlaceHolder.Meta.TextSize = *meta.PlaceHolder.TextSize
	}
	if meta.PlaceHolder.WeightFont != "" {
		template.ListPicker.SearchText.PlaceHolder.Meta.WeightFont = meta.PlaceHolder.WeightFont
	}
	if meta.PlaceHolder.TextColor != "" {
		template.ListPicker.SearchText.PlaceHolder.Meta.TextColor = meta.PlaceHolder.TextColor
	}
}

func (template *ListPickerTemplate) applyTitleMetaValues(meta TextMeta) {
	if meta.Text != "" {
		template.Title.Meta.Text = meta.Text
	}
	if meta.TextSize != nil {
		template.Title.Meta.TextSize = *meta.TextSize
	}
	if meta.WeightFont != "" {
		template.Title.Meta.WeightFont = meta.WeightFont
	}
	if meta.TextAlignment != "" {
		template.Title.Meta.TextAlignment = meta.TextAlignment
	}
	if meta.TextColor != "" {
		template.Title.Meta.TextColor = meta.TextColor
	}
}

func (template *ListPickerTemplate) applyInternalTitleMetaValues(meta TextMeta) {
	if meta.Text != "" {
		template.ListPicker.Title.Meta.Text = meta.Text
	}
	if meta.TextSize != nil {
		template.ListPicker.Title.Meta.TextSize = *meta.TextSize
	}
	if meta.WeightFont != "" {
		template.ListPicker.Title.Meta.WeightFont = meta.WeightFont
	}
	if meta.TextAlignment != "" {
		template.ListPicker.Title.Meta.TextAlignment = meta.TextAlignment
	}
	if meta.TextColor != "" {
		template.ListPicker.Title.Meta.TextColor = meta.TextColor
	}
}

func (template *ListPickerTemplate) applySubTitleMetaValues(meta TextMeta) {
	if meta.Text != "" {
		template.SubTitle.Meta.Text = meta.Text
	}
	if meta.TextSize != nil {
		template.SubTitle.Meta.TextSize = *meta.TextSize
	}
	if meta.WeightFont != "" {
		template.SubTitle.Meta.WeightFont = meta.WeightFont
	}
	if meta.TextAlignment != "" {
		template.SubTitle.Meta.TextAlignment = meta.TextAlignment
	}
	if meta.TextColor != "" {
		template.SubTitle.Meta.TextColor = meta.TextColor
	}
}

func (template *ListPickerTemplate) applySelectedTextMetaValues(meta TextMeta) {
	if meta.Text != "" {
		template.SelectedText.Meta.Text = meta.Text
	}
	if meta.TextSize != nil {
		template.SelectedText.Meta.TextSize = *meta.TextSize
	}
	if meta.WeightFont != "" {
		template.SelectedText.Meta.WeightFont = meta.WeightFont
	}
	if meta.TextAlignment != "" {
		template.SelectedText.Meta.TextAlignment = meta.TextAlignment
	}
	if meta.TextColor != "" {
		template.SelectedText.Meta.TextColor = meta.TextColor
	}
}

func (template *ListPickerTemplate) applyErrorTextMetaValues(meta TextMeta) {
	if meta.Text != "" {
		template.ErrorText.Meta.Text = meta.Text
	}
	if meta.TextSize != nil {
		template.ErrorText.Meta.TextSize = *meta.TextSize
	}
	if meta.WeightFont != "" {
		template.ErrorText.Meta.WeightFont = meta.WeightFont
	}
	if meta.TextAlignment != "" {
		template.ErrorText.Meta.TextAlignment = meta.TextAlignment
	}
	if meta.TextColor != "" {
		template.ErrorText.Meta.TextColor = meta.TextColor
	}
}

func (template *ListPickerTemplate) applyLeftIconMetaValues(meta IconMeta) {
	if meta.DefaultTintColor != "" {
		template.LeftIcon.Icon.DefaultTintColor = meta.DefaultTintColor
	}
	if meta.InactiveTintColor != "" {
		template.LeftIcon.Icon.InactiveTintColor = meta.InactiveTintColor
	}
	if meta.ActiveTintColor != "" {
		template.LeftIcon.Icon.ActiveTintColor = meta.ActiveTintColor
	}
	if meta.DefaultIcon != "" {
		template.LeftIcon.Icon.DefaultIcon = &meta.DefaultIcon
	}
	if meta.InactiveIcon != "" {
		template.LeftIcon.Icon.InactiveIcon = meta.InactiveIcon
	}
	if meta.ActiveIcon != "" {
		template.LeftIcon.Icon.ActiveIcon = &meta.ActiveIcon
	}
}

func (template *ListPickerTemplate) applyRightIconMetaValues(meta IconMeta) {
	if meta.DefaultTintColor != "" {
		template.RightIcon.Icon.DefaultTintColor = meta.DefaultTintColor
	}
	if meta.InactiveTintColor != "" {
		template.RightIcon.Icon.InactiveTintColor = meta.InactiveTintColor
	}
	if meta.ActiveTintColor != "" {
		template.RightIcon.Icon.ActiveTintColor = meta.ActiveTintColor
	}
	if meta.DefaultIcon != "" {
		template.RightIcon.Icon.DefaultIcon = meta.DefaultIcon
	}
	if meta.InactiveIcon != "" {
		template.RightIcon.Icon.InactiveIcon = meta.InactiveIcon
	}
	if meta.ActiveIcon != "" {
		template.RightIcon.Icon.ActiveIcon = &meta.ActiveIcon
	}
}

func (template *ListPickerTemplate) applyMetaValues(ctx context.Context, meta Meta) error {
	if meta.ID != "" {
		template.ID = meta.ID
	}
	if meta.Type != "" {
		template.Type = meta.Type
	}
	if meta.Required != nil {
		template.Required = *meta.Required
	}
	if meta.IsEnable != nil {
		template.IsEnable = *meta.IsEnable
	}
	if meta.ParentID != "" {
		template.ListPicker.ParentID = meta.ParentID
	}
	if meta.ChildID != "" {
		template.ListPicker.ChildID = meta.ChildID
	}
	if meta.URL != "" {
		template.ListPicker.URL = &meta.URL
	}
	if meta.CustomBorderColor != nil {
		template.CustomBorderColor = meta.CustomBorderColor
	}

	template.applySearchTextMetaValues(meta.SearchText)

	if meta.SelectedValue != nil {
		switch selectedValue := meta.SelectedValue.(type) {
		case []any:
			for _, v := range selectedValue {
				m, _ := v.(map[string]any)
				if m != nil {
					idStr, _ := m["id"].(string)
					value, _ := m["value"].(string)
					var item Item
					id, err := strconv.Atoi(idStr)
					if err == nil {
						item.ID = id
						item.Value = value
						template.ListPicker.SelectedValue = &item
						break
					}
				}
			}
		case map[string]any:
			var item Item
			if err := dynpages.UnmarshalMap(selectedValue, &item); err != nil {
				return err
			}
			template.ListPicker.SelectedValue = &item
			if (meta.Type == "" || strings.EqualFold(meta.Type, "listPicker")) && item.ID == 0 && item.Value == "" {
				template.ListPicker.SelectedValue = nil
			}
		}
	}

	for idx, item := range meta.Items {
		if item.ID == nil {
			newId := idx + 1
			item.ID = &newId
		}
		template.ListPicker.Items = append(template.ListPicker.Items, struct {
			ID    int    "json:\"id\""
			Value string "json:\"value\""
		}{
			ID:    *item.ID,
			Value: item.Value,
		})
	}

	template.applyInternalTitleMetaValues(meta.InternalTitle)
	template.applyTitleMetaValues(meta.Title)
	template.applySubTitleMetaValues(meta.SubTitle)
	template.applySelectedTextMetaValues(meta.SelectedText)
	template.applyErrorTextMetaValues(meta.ErrorText)
	template.applyLeftIconMetaValues(meta.LeftIcon)
	template.applyRightIconMetaValues(meta.RightIcon)

	helpers := dynpages.NewHandlerHelpers(ctx)
	if meta.OtherField != nil {
		rendered, err := helpers.RenderComponent("interactiveTextField", meta.OtherField)
		if err != nil {
			return err
		}
		m, err := dynpages.ToMap(rendered)
		if err != nil {
			return err
		}
		if parentId, ok := meta.OtherField["parentId"].(float64); ok {
			m["parentId"] = strconv.Itoa(int(parentId))
		}
		if parentIds, ok := meta.OtherField["parentIds"]; ok {
			m["parentIds"] = parentIds
		}
		template.OtherField = map[string]any{
			"interactiveTextField": m,
		}
	}
	for _, meta := range meta.ContentFields {
		rendered, err := helpers.RenderComponent("interactiveTextField", meta)
		if err != nil {
			return err
		}
		m, err := dynpages.ToMap(rendered)
		if err != nil {
			return err
		}
		if parentId, ok := meta["parentId"].(float64); ok {
			m["parentId"] = strconv.Itoa(int(parentId))
		}
		textField := map[string]any{
			"interactiveTextField": m,
		}
		template.ContentFields = append(template.ContentFields, textField)
	}

	if meta.IsVisible != nil {
		template.IsVisible = meta.IsVisible
	}

	return nil
}
