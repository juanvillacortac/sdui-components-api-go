package bottomsheetv2

import (
	"bitbucket.org/bakingthecookie/sdui-core-go/pkg/dynpages"
	"context"
	"errors"
	"fmt"
)

func getComponentValues(ctx context.Context, component string, meta map[string]any) (map[string]any, error) {
	helper := dynpages.NewHandlerHelpers(ctx)

	fmt.Println("applyLabelsComponent: Meta", meta)
	rendered, err := helper.RenderComponent(component, meta)
	if err != nil {
		return nil, err
	}
	if renderedMap, ok := rendered.(map[string]any); ok {
		if labelMeta, ok := renderedMap["label"]; ok {
			return labelMeta.(map[string]any), nil
		}
		return nil, errors.New("applyLabelsComponent: Error meta component")
	}
	return nil, errors.New("applyLabelsComponent: Error rendering component")
}

func (template *BottomsheetV2Template) applyMetaValues(ctx context.Context, meta Meta) {
	if meta.ID != "" {
		template.ID = meta.ID
	}
	template.BottomSheet.IconAction.Meta.Icon = defaultIcon
	if meta.Icon != "" {
		template.BottomSheet.IconAction.Meta.Icon = meta.Icon
	}

	titleComponent, err := getComponentValues(ctx, meta.Title.Component, meta.Title.Meta)
	if err != nil {
		return
	}
	template.BottomSheet.Title = titleComponent

	if meta.Label.Component != "" {
		labelComponent, err := getComponentValues(ctx, meta.Label.Component, meta.Label.Meta)
		if err != nil {
			return
		}
		template.BottomSheet.TitleAction = labelComponent
	}

	items := []contentTemplate{}
	for _, contentItem := range meta.Content {
		item := contentTemplate{}
		if contentItem.Title != nil {
			contentItemComponent, err := getComponentValues(ctx, contentItem.Title.Component, contentItem.Title.Meta)
			if err != nil {
				return
			}
			item.Title = contentItemComponent
		}

		if contentItem.Description != nil {
			contentItemComponent, err := getComponentValues(ctx, contentItem.Description.Component, contentItem.Description.Meta)
			if err != nil {
				return
			}
			item.Description = contentItemComponent
		}
		items = append(items, item)
	}
	template.BottomSheet.Content = items
}
