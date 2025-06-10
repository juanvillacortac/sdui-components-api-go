package listpicker

import "bitbucket.org/bakingthecookie/sdui-core-go/pkg/dynpages"

type TextMeta struct {
	Text          string `json:"text"`
	TextSize      *int   `json:"textSize"`
	WeightFont    string `json:"weightFont"`
	TextAlignment string `json:"textAlignment"`
	TextColor     string `json:"textColor"`
}

type IconMeta struct {
	DefaultTintColor  string `json:"defaultTintColor"`
	InactiveTintColor string `json:"inactiveTintColor"`
	ActiveTintColor   string `json:"activeTintColor"`
	DefaultIcon       string `json:"defaultIcon"`
	InactiveIcon      string `json:"inactiveIcon"`
	ActiveIcon        string `json:"activeIcon"`
}

type Item = struct {
	ID    int    `json:"id"`
	Value string `json:"value"`
}

type SearchTextMeta struct {
	Text          string   `json:"text"`
	TextSize      *int     `json:"textSize"`
	WeightFont    string   `json:"weightFont"`
	TextAlignment string   `json:"textAlignment"`
	TextColor     string   `json:"textColor"`
	PlaceHolder   TextMeta `json:"placeHolder"`
}

type TemplateSearchText = struct {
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
}

// You can define your meta properties here
type Meta struct {
	ID        string `json:"id"`
	Type      string `json:"type"`
	Required  *bool  `json:"required"`
	IsEnable  *bool  `json:"isEnable"`
	ParentID  string `json:"parentId"`
	ParentIDs []int  `json:"parentIds"`
	ChildID   string `json:"childId"`
	URL       string `json:"url"`
	Items     []struct {
		ID    *int   `json:"id"`
		Value string `json:"value"`
	} `json:"items"`
	CustomBorderColor *string          `json:"customBorderColor,omitempty"`
	SearchText        *SearchTextMeta  `json:"searchText,omitempty"`
	InternalTitle     TextMeta         `json:"internalTitle"`
	Title             TextMeta         `json:"title"`
	SubTitle          TextMeta         `json:"subTitle"`
	SelectedText      TextMeta         `json:"selectedText"`
	SelectedValue     any              `json:"selectedValue"`
	ErrorText         TextMeta         `json:"errorText"`
	LeftIcon          IconMeta         `json:"leftIcon"`
	RightIcon         IconMeta         `json:"rightIcon"`
	OtherField        map[string]any   `json:"otherField"`
	ContentFields     []map[string]any `json:"contentFields"`
	IsVisible         *bool            `json:"isVisible"`
}

func (meta Meta) ToMap() map[string]any {
	var data map[string]any
	data, err := dynpages.ToMap(meta)
	if err != nil {
		return map[string]any{}
	}
	return data
}

func NewMetaFromMap(data map[string]any) Meta {
	var meta Meta
	if err := dynpages.UnmarshalMap(data, &meta); err != nil {
		return Meta{}
	}
	return meta
}
