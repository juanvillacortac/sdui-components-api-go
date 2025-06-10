package creditdetail

import "bitbucket.org/bakingthecookie/sdui-core-go/pkg/dynpages"

// You can define your meta properties here
type Meta struct {
	Collection [][]struct {
		Description *struct {
			Meta struct {
				Text          string `json:"text"`
				TextAlignment string `json:"textAlignment"`
				TextColor     string `json:"textColor"`
				TextSize      *int   `json:"textSize"`
				WeightFont    string `json:"weightFont"`
			} `json:"meta"`
		} `json:"description"`
		Title *struct {
			Meta struct {
				Text          string `json:"text"`
				TextAlignment string `json:"textAlignment"`
				TextColor     string `json:"textColor"`
				TextSize      *int   `json:"textSize"`
				WeightFont    string `json:"weightFont"`
			} `json:"meta"`
		} `json:"title"`
	} `json:"collection"`
	Header struct {
		Amount *struct {
			Meta struct {
				Text          string `json:"text"`
				TextAlignment string `json:"textAlignment"`
				TextColor     string `json:"textColor"`
				TextSize      *int   `json:"textSize"`
				WeightFont    string `json:"weightFont"`
			} `json:"meta"`
		} `json:"amount"`
		Options *struct {
			Download *struct {
				Action string  `json:"action"`
				Icon   string  `json:"icon"`
				URL    *string `json:"url,omitempty"`
			} `json:"download"`
			Share *struct {
				Action string  `json:"action"`
				Icon   string  `json:"icon"`
				URL    *string `json:"url,omitempty"`
			} `json:"share"`
		} `json:"options"`
		Status *struct {
			Color    string `json:"color"`
			DotColor string `json:"dotColor"`
			Text     string `json:"text"`
		} `json:"status"`
		Title *struct {
			Meta struct {
				Text          string `json:"text"`
				TextAlignment string `json:"textAlignment"`
				TextColor     string `json:"textColor"`
				TextSize      int    `json:"textSize"`
				WeightFont    string `json:"weightFont"`
			} `json:"meta"`
		} `json:"title"`
	} `json:"header"`
	ID                 string                `json:"id"`
	Checked            bool                  `json:"checked"`
	FlaggPreautorizado bool                  `json:"flaggPreautorizado"`
	LabelIconList      []dynpages.PageComponent `json:"labelIconList"`
	ShowRadioButton    bool                  `json:"showRadioButton"`
	Required           bool                  `json:"required"`
	IdSummary          *int                  `json:"idSummary"`
	Summary            []struct {
		SummaryLine struct {
			BottomSheet *dynpages.PageComponent `json:"bottomSheet,omitempty"`
			Description *struct {
				Meta struct {
					Text          string `json:"text"`
					TextAlignment string `json:"textAlignment"`
					TextColor     string `json:"textColor"`
					TextSize      int    `json:"textSize"`
					WeightFont    string `json:"weightFont"`
				} `json:"meta"`
			} `json:"description,omitempty"`
			Separator *struct {
				ForegroundColor string `json:"foregroundColor"`
				Height          int    `json:"height"`
			} `json:"separator,omitempty"`
			Title struct {
				Meta struct {
					Text          string `json:"text"`
					TextAlignment string `json:"textAlignment"`
					TextColor     string `json:"textColor"`
					TextSize      int    `json:"textSize"`
					WeightFont    string `json:"weightFont"`
				} `json:"meta"`
			} `json:"title"`
		} `json:"summaryLine"`
	} `json:"summary,omitempty"`
	Type string `json:"type"`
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
