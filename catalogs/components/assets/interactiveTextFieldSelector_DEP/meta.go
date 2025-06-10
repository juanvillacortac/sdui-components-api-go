// This component is deprecated because some internal components doesn't work correctly. Use the interactiveTextFieldSelector component insteah this one
package interactivetextfieldselector_dep

import "bitbucket.org/bakingthecookie/sdui-core-go/pkg/dynpages"

// You can define your meta properties here
type Meta struct {
	ID                  string              `json:"id"`
	Type                string              `json:"type"`
	Required            bool                `json:"required"`
	InteractiveSelector InteractiveSelector `json:"interactiveSelector"`
}

type InteractiveSelector struct {
	HasSingleSelection bool        `json:"hasSingleSelection"`
	Items              []ItemsMeta `json:"items"`
}

type MetaText struct {
	Text       string `json:"text"`
	TextColor  string `json:"textColor"`
	TextSize   int    `json:"textSize"`
	WeightFont string `json:"weightFont"`
}

type MetaTextAlignment struct {
	Text          string `json:"text"`
	TextColor     string `json:"textColor"`
	TextSize      int    `json:"textSize"`
	WeightFont    string `json:"weightFont"`
	TextAlignment string `json:"textAlignment"`
}

type SingleValidation struct {
	ID          string `json:"id"`
	RegexInline string `json:"regexInline,omitempty"`
	Text        string `json:"text"`
}

type BottomSheet struct {
	ContentDescription []MetaTextAlignment `json:"contentDescription"`
	Title              MetaTextAlignment   `json:"title"`
}

type InteractiveTextField struct {
	BottomSheet       BottomSheet        `json:"bottomSheet"`
	ErrorLabel        MetaText           `json:"errorLabel"`
	ID                string             `json:"id"`
	CustomBorderColor *string            `json:"customBorderColor,omitempty"`
	IsEnable          bool               `json:"isEnable"`
	KeyboardType      string             `json:"keyboardType"`
	MaxLength         int                `json:"maxLength"`
	MinLength         int                `json:"minLength"`
	Required          bool               `json:"required"`
	SingleValidation  []SingleValidation `json:"singleValidation"`
	TextField         MetaText           `json:"textField"`
	PlaceHolder       MetaText           `json:"placeHolder"`
	Title             MetaText           `json:"title"`
	Type              string             `json:"type"`
}

type Label struct {
	SecondaryText      string `json:"secondaryText"`
	SecondaryTextColor string `json:"secondaryTextColor"`
	Text               string `json:"text"`
	TextAlignment      string `json:"textAlignment"`
	TextColor          string `json:"textColor"`
	TextSize           int    `json:"textSize"`
	WeightFont         string `json:"weightFont"`
}

type ItemsMeta struct {
	Icon                 string                `json:"icon"`
	ID                   string                `json:"id"`
	InteractiveTextField *InteractiveTextField `json:"interactiveTextField,omitempty"`
	IsEnabled            bool                  `json:"isEnabled"`
	IsSelected           bool                  `json:"isSelected"`
	Label                Label                 `json:"label"`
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
