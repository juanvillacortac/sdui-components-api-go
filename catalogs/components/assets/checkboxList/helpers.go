package checkboxlist

import (
	"context"
	"log"

	"bitbucket.org/bakingthecookie/sdui-core-go/pkg/dynpages"
)

func (template *CheckboxListTemplate) applyMetaValues(ctx context.Context, meta Meta) error {
	//required
	template.Required = meta.Required
	//type
	if meta.Type != "" {
		template.Type = meta.Type
	}
	// ID
	if meta.ID != "" {
		template.ID = meta.ID
	}
	//title text
	if meta.Title.Meta.Text != "" {
		template.Title.Meta.Text = meta.Title.Meta.Text
	}
	//title textsize
	if meta.Title.Meta.TextSize != 0 {
		template.Title.Meta.TextSize = meta.Title.Meta.TextSize
	}
	//title WeightFont
	if meta.Title.Meta.WeightFont != "" {
		template.Title.Meta.WeightFont = meta.Title.Meta.WeightFont
	}
	//title TextAlignment
	if meta.Title.Meta.TextAlignment != "" {
		template.Title.Meta.TextAlignment = meta.Title.Meta.TextAlignment
	}
	//title TextColor
	if meta.Title.Meta.TextColor != "" {
		template.Title.Meta.TextColor = meta.Title.Meta.TextColor
	}

	//checkboxlist
	helpers := dynpages.NewHandlerHelpers(ctx)
	for _, elementCheck := range meta.CheckboxList {
		switch v := meta.Selected.(type) {
		case string:
			if v != "" && v == elementCheck["id"] {
				elementCheck["selectedValue"] = true
			}
		case []any:
			for _, v := range v {
				switch v := v.(type) {
				case string:
					if v != "" && v == elementCheck["id"] {
						elementCheck["selectedValue"] = true
					}
				case map[string]any:
					var selected SelectedValue
					if err := dynpages.UnmarshalMap(v, &selected); err != nil {
						log.Printf("ERROR: checkboxList %+v \n", err)
					}
					if selected.ID != "" && selected.ID == elementCheck["id"] {
						elementCheck["selectedValue"] = selected.Value
					}
				}
			}
		}
		component, err := helpers.RenderComponent("checkbox", elementCheck)
		if err != nil {
			return err
		}
		if component != nil {
			template.CheckboxList = append(template.CheckboxList, component)
		}
	}
	return nil
}
