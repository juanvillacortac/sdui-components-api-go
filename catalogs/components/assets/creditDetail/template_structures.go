package creditdetail

import (
	"bitbucket.org/bakingthecookie/sdui-core-go/pkg/dynpages"
)

type Collection struct {
	Description struct {
		Meta TemplateMetaText `json:"meta"`
	} `json:"description"`
	Title struct {
		Meta TemplateMetaText `json:"meta"`
	} `json:"title"`
}

type TemplateMetaText struct {
	Text          string `json:"text"`
	TextAlignment string `json:"textAlignment"`
	TextColor     string `json:"textColor"`
	TextSize      int    `json:"textSize"`
	WeightFont    string `json:"weightFont"`
}

type Summary struct {
	SummaryLine struct {
		BottomSheet any `json:"bottomSheet,omitempty"`
		Description *struct {
			Meta TemplateMetaText `json:"meta"`
		} `json:"description,omitempty"`
		Separator *struct {
			ForegroundColor string `json:"foregroundColor"`
			Height          int    `json:"height"`
		} `json:"separator,omitempty"`
		Title struct {
			Meta TemplateMetaText `json:"meta"`
		} `json:"title"`
	} `json:"summaryLine"`
}

type CreditDetailTemplate struct {
	Summary    []Summary      `json:"summary,omitempty"`
	Collection [][]Collection `json:"collection"`
	Header     struct {
		Amount struct {
			Meta struct {
				Text          string `json:"text"`
				TextAlignment string `json:"textAlignment"`
				TextColor     string `json:"textColor"`
				TextSize      int    `json:"textSize"`
				WeightFont    string `json:"weightFont"`
			} `json:"meta"`
		} `json:"amount"`
		Options struct {
			Download struct {
				Action string  `json:"action"`
				Icon   string  `json:"icon"`
				URL    *string `json:"url,omitempty"`
			} `json:"download"`
			Share struct {
				Action string  `json:"action"`
				Icon   string  `json:"icon"`
				URL    *string `json:"url,omitempty"`
			} `json:"share"`
		} `json:"options"`
		Status struct {
			Color    string `json:"color"`
			DotColor string `json:"dotColor"`
			Text     string `json:"text"`
		} `json:"status"`
		Title struct {
			Meta struct {
				Text          string `json:"text"`
				TextAlignment string `json:"textAlignment"`
				TextColor     string `json:"textColor"`
				TextSize      int    `json:"textSize"`
				WeightFont    string `json:"weightFont"`
			} `json:"meta"`
		} `json:"title"`
	} `json:"header"`
	ID              string `json:"id"`
	Checked         bool   `json:"checked"`
	ShowRadioButton bool   `json:"showRadioButton"`
	Required        bool   `json:"required"`
	IDSummary       int    `json:"idSummary"`
	LabelIconList   []any  `json:"labelIconList,omitempty"`
	Type            string `json:"type"`
}

func (creditdetail CreditDetailTemplate) ToMap() map[string]any {
	var data map[string]any
	data, err := dynpages.ToMap(creditdetail)
	if err != nil {
		return map[string]any{}
	}
	return data
}

func NewCreditDetailTemplateFromMap(data map[string]any) CreditDetailTemplate {
	var creditdetail CreditDetailTemplate
	if err := dynpages.UnmarshalMap(data, &creditdetail); err != nil {
		return CreditDetailTemplate{}
	}
	return creditdetail
}
