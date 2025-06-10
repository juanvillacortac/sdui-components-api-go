package radiobuttonscardv2

import "bitbucket.org/bakingthecookie/sdui-core-go/pkg/dynpages"

type TextMeta struct {
	Text          string `json:"text"`
	TextSize      *int   `json:"textSize"`
	WeightFont    string `json:"weightFont"`
	TextAlignment string `json:"textAlignment,omitempty"`
	TextColor     string `json:"textColor"`
}

type LabelMeta struct {
	Id         string         `json:"id,omitempty"`
	IsSelected *bool          `json:"isSelected"`
	Label      TextMeta       `json:"label"`
	TextField  map[string]any `json:"textField"`
}

type LabelListMeta struct {
	Symbol      string                `json:"symbol"`
	SymbolColor string                `json:"symbolColor"`
	Labels      []dynpages.PageComponent `json:"labels"`
}

type CardMeta struct {
	Title     *TextMeta      `json:"title,omitempty"`
	LabelList *LabelListMeta `json:"labelList,omitempty"`
	Options   []LabelMeta    `json:"options"`
}

type DescriptionHelper struct {
	Text                string `json:"text"`
	TextSize            *int   `json:"textSize"`
	WeightFont          string `json:"weightFont"`
	TextAlignment       string `json:"textAlignment,omitempty"`
	TextColor           string `json:"textColor"`
	SecondaryText       string `json:"secondaryText"`
	SecondaryWeightFont string `json:"secondaryWeightFont"`
	SecondaryTextColor  string `json:"secondaryTextColor"`
}

type DescriptionMeta struct {
	Description DescriptionHelper `json:"description"`
}

type BottomSheetMeta struct {
	Title   TextMeta          `json:"title"`
	Content []DescriptionMeta `json:"content"`
}

type TemplateLabel = struct {
	Label struct {
		Meta struct {
			Text       string "json:\"text\""
			TextColor  string "json:\"textColor\""
			TextSize   int    "json:\"textSize\""
			WeightFont string "json:\"weightFont\""
		} "json:\"meta\""
	} "json:\"label\""
}

type TemplateOption = struct {
	ID         string "json:\"id\""
	IsSelected bool   "json:\"isSelected\""
	Label      struct {
		Meta struct {
			Text          string "json:\"text\""
			TextAlignment string "json:\"textAlignment\""
			TextColor     string "json:\"textColor\""
			TextSize      int    "json:\"textSize\""
			WeightFont    string "json:\"weightFont\""
		} "json:\"meta\""
	} "json:\"label\""
	TextFieldOptionCard map[string]any `json:"textFieldOptionCard,omitempty"`
}

type TemplateDescription = struct {
	Description struct {
		Meta struct {
			SecondaryText       string "json:\"secondaryText\""
			SecondaryWeightFont string "json:\"secondaryWeightFont\""
			SecondaryTextColor  string "json:\"secondaryTextColor\""
			Text                string "json:\"text\""
			TextAlignment       string "json:\"textAlignment\""
			TextColor           string "json:\"textColor\""
			TextSize            int    "json:\"textSize\""
			WeightFont          string "json:\"weightFont\""
		} "json:\"meta\""
	} "json:\"description\""
}

type TemplateTitle = struct {
	Meta struct {
		Text          string `json:"text"`
		TextAlignment string `json:"textAlignment"`
		TextColor     string `json:"textColor"`
		TextSize      int    `json:"textSize"`
		WeightFont    string `json:"weightFont"`
	} "json:\"meta\""
}

type TemplateLabelList = struct {
	Labels      []any  "json:\"labels\""
	Symbol      string "json:\"symbol\""
	SymbolColor string "json:\"symbolColor\""
}

type Meta struct {
	ID          string           `json:"id"`
	Required    *bool            `json:"required"`
	Title       TextMeta         `json:"title"`
	Icon        string           `json:"icon,omitempty"`
	IconColor   string           `json:"iconColor,omitempty"`
	Card        CardMeta         `json:"card"`
	BottomSheet *BottomSheetMeta `json:"bottomSheet,omitempty"`
	Value       any              `json:"option"`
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
