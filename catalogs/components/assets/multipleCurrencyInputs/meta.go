package multiplecurrencyinputs

import "bitbucket.org/bakingthecookie/sdui-core-go/pkg/dynpages"

type TextMeta struct {
	Text          string `json:"text"`
	TextSize      *int   `json:"textSize"`
	WeightFont    string `json:"weightFont"`
	TextAlignment string `json:"textAlignment"`
	TextColor     string `json:"textColor"`
}

type Item struct {
	ID    string `json:"id"`
	Value string `json:"value"`
}

type SingleValidation struct {
	ID          string `json:"id"`
	Text        string `json:"text"`
	RegexInline string `json:"regexInline,omitempty"`
}

type ContentHelper struct {
	Title       TextMeta `json:"title"`
	Description TextMeta `json:"description"`
}

type ListPickerHelper struct {
	Title TextMeta `json:"title"`
	Items []struct {
		ID    int    `json:"id"`
		Value string `json:"value"`
	} `json:"items"`
}

type TemplateValidationError = struct {
	ID          string "json:\"id\""
	RegexInline string "json:\"regexInline,omitempty\""
	Text        string "json:\"text\""
}

type TemplateContentHelper = struct {
	Description struct {
		Meta struct {
			Text          string "json:\"text\""
			TextAlignment string "json:\"textAlignment\""
			TextColor     string "json:\"textColor\""
			TextSize      int    "json:\"textSize\""
			WeightFont    string "json:\"weightFont\""
		} "json:\"meta\""
	} "json:\"description\""
	Title struct {
		Meta struct {
			Text          string "json:\"text\""
			TextAlignment string "json:\"textAlignment\""
			TextColor     string "json:\"textColor\""
			TextSize      int    "json:\"textSize\""
			WeightFont    string "json:\"weightFont\""
		} "json:\"meta\""
	} "json:\"title\""
}

type CurrencyInputTemplate = struct {
	AmountValue   string `json:"amountValue"`
	CurrencyValue string `json:"currencyValue"`
}

type ItemTemplate = struct {
	ID    int    "json:\"id\""
	Value string "json:\"value\""
}

// You can define your meta properties here
type Meta struct {
	ID               string           `json:"id"`
	Title            TextMeta         `json:"title"`
	ListPicker       ListPickerHelper `json:"listPicker"`
	BottomSheetTitle TextMeta         `json:"bottomSheetTitle"`
	Content          []ContentHelper  `json:"content"`
	TextField        TextMeta         `json:"textField"`
	Placeholder      TextMeta         `json:"placeholder"`
	Value            string           `json:"value"`
	MinLength        *int             `json:"minLength"`
	MaxLength        *int             `json:"maxLength"`
	KeyboardType     string           `json:"keyboardType"`
	Regex            string           `json:"regex"`
	RegexInline      string           `json:"regexInline"`
	CurrencyValues   []struct {
		AmountValue   string `json:"amountValue"`
		CurrencyValue string `json:"currencyValue"`
	} `json:"currencyValues"`
	AddButton        TextMeta `json:"addButton"`
	ErrorLabel       TextMeta `json:"errorLabel"`
	ValidationErrors []struct {
		ID          string `json:"id"`
		RegexInline string `json:"regexInline,omitempty"`
		Text        string `json:"text"`
	} `json:"validationErrors"`
	LimitComponent int `json:"limitComponent"`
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
