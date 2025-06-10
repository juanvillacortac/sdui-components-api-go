package listpicker

import (
	"bitbucket.org/bakingthecookie/sdui-core-go/pkg/dynpages"
)

type ListPickerTemplate struct {
	ContentFields     []any   `json:"contentFields,omitempty"`
	CustomBorderColor *string `json:"customBorderColor,omitempty"`
	ErrorText         struct {
		Meta struct {
			Text          string `json:"text"`
			TextAlignment string `json:"textAlignment"`
			TextColor     string `json:"textColor"`
			TextSize      int    `json:"textSize"`
			WeightFont    string `json:"weightFont"`
		} `json:"meta"`
	} `json:"errorText"`
	ID        string `json:"id"`
	IsEnable  bool   `json:"isEnable"`
	IsVisible *bool  `json:"isVisible,omitempty"`
	LeftIcon  struct {
		Icon struct {
			ActiveIcon        *string `json:"activeIcon,omitempty"`
			ActiveTintColor   string  `json:"activeTintColor"`
			DefaultIcon       *string `json:"defaultIcon,omitempty"`
			DefaultTintColor  string  `json:"defaultTintColor"`
			InactiveIcon      string  `json:"inactiveIcon"`
			InactiveTintColor string  `json:"inactiveTintColor"`
		} `json:"icon"`
	} `json:"leftIcon"`
	ListPicker struct {
		SearchText *struct {
			Meta struct {
				Text          string `json:"text"`
				TextAlignment string `json:"textAlignment"`
				TextColor     string `json:"textColor"`
				TextSize      int    `json:"textSize"`
				WeightFont    string `json:"weightFont"`
			} `json:"meta"`
			PlaceHolder struct {
				Meta struct {
					Text       string `json:"text"`
					TextColor  string `json:"textColor"`
					TextSize   int    `json:"textSize"`
					WeightFont string `json:"weightFont"`
				} `json:"meta"`
			} `json:"placeHolder"`
		} `json:"searchText,omitempty"`
		ChildID string `json:"childId"`
		Items   []struct {
			ID    int    `json:"id"`
			Value string `json:"value"`
		} `json:"items,omitempty"`
		ParentID      string `json:"parentId"`
		ParentIDs     []int  `json:"parentIds"`
		SelectedValue *struct {
			ID    int    `json:"id"`
			Value string `json:"value"`
		} `json:"selectedValue,omitempty"`
		Title struct {
			Meta struct {
				Text          string `json:"text"`
				TextAlignment string `json:"textAlignment"`
				TextColor     string `json:"textColor"`
				TextSize      int    `json:"textSize"`
				WeightFont    string `json:"weightFont"`
			} `json:"meta"`
		} `json:"title"`
		URL *string `json:"url,omitempty"`
	} `json:"listPicker"`
	OtherField map[string]any `json:"otherField,omitempty"`
	Required   bool           `json:"required"`
	RightIcon  struct {
		Icon struct {
			ActiveIcon        *string `json:"activeIcon,omitempty"`
			ActiveTintColor   string  `json:"activeTintColor"`
			DefaultIcon       string  `json:"defaultIcon"`
			DefaultTintColor  string  `json:"defaultTintColor"`
			InactiveIcon      string  `json:"inactiveIcon"`
			InactiveTintColor string  `json:"inactiveTintColor"`
		} `json:"icon"`
	} `json:"rightIcon"`
	SelectedText struct {
		Meta struct {
			Text          string `json:"text"`
			TextAlignment string `json:"textAlignment"`
			TextColor     string `json:"textColor"`
			TextSize      int    `json:"textSize"`
			WeightFont    string `json:"weightFont"`
		} `json:"meta"`
	} `json:"selectedText"`
	SubTitle struct {
		Meta struct {
			Text          string `json:"text"`
			TextAlignment string `json:"textAlignment"`
			TextColor     string `json:"textColor"`
			TextSize      int    `json:"textSize"`
			WeightFont    string `json:"weightFont"`
		} `json:"meta"`
	} `json:"subTitle"`
	Title struct {
		Meta struct {
			Text          string `json:"text"`
			TextAlignment string `json:"textAlignment"`
			TextColor     string `json:"textColor"`
			TextSize      int    `json:"textSize"`
			WeightFont    string `json:"weightFont"`
		} `json:"meta"`
	} `json:"title"`
	Type string `json:"type"`
}

func (listpicker ListPickerTemplate) ToMap() map[string]any {
	var data map[string]any
	data, err := dynpages.ToMap(listpicker)
	if err != nil {
		return map[string]any{}
	}
	return data
}

func NewListPickerTemplateFromMap(data map[string]any) ListPickerTemplate {
	var listpicker ListPickerTemplate
	if err := dynpages.UnmarshalMap(data, &listpicker); err != nil {
		return ListPickerTemplate{}
	}
	return listpicker
}
