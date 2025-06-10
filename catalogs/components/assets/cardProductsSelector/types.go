package cardproductsselector

type TextTemplateValues = struct {
	Text          string `json:"text"`
	TextAlignment string `json:"textAlignment"`
	TextColor     string `json:"textColor"`
	TextSize      int    `json:"textSize"`
	WeightFont    string `json:"weightFont"`
}

type LabelItem = struct {
	ID    string `json:"id"`
	Label struct {
		Meta TextTemplateValues `json:"meta"`
	} `json:"label"`
	Type string `json:"type"`
}

type OptionItem = struct {
	BodyDescription struct {
		Meta TextTemplateValues `json:"meta"`
	} `json:"bodyDescription"`
	BodySubtitle struct {
		Meta TextTemplateValues `json:"meta"`
	} `json:"bodySubtitle"`
	BodyTitle struct {
		Meta TextTemplateValues `json:"meta"`
	} `json:"bodyTitle"`
	HeaderSubtitle struct {
		Meta TextTemplateValues `json:"meta"`
	} `json:"headerSubtitle"`
	HeaderSubtitleSelected struct {
		Meta TextTemplateValues `json:"meta"`
	} `json:"headerSubtitleSelected"`
	HeaderTitle struct {
		Meta TextTemplateValues `json:"meta"`
	} `json:"headerTitle"`
	HeaderTitleSelected struct {
		Meta TextTemplateValues `json:"meta"`
	} `json:"headerTitleSelected"`
	Icon struct {
		Meta struct {
			Icon string `json:"icon"`
		} `json:"meta"`
	} `json:"icon"`
	ID                  string `json:"id"`
	InformativeHeadband struct {
		Content struct {
			LabelList struct {
				Labels      []LabelItem `json:"labels"`
				Symbol      string      `json:"symbol"`
				SymbolColor string      `json:"symbolColor"`
			} `json:"labelList"`
			Subtitle struct {
				Meta TextTemplateValues `json:"meta"`
			} `json:"subtitle"`
			Title struct {
				Meta TextTemplateValues `json:"meta"`
			} `json:"title"`
		} `json:"content"`
		Icon struct {
			Meta struct {
				Icon string `json:"icon"`
			} `json:"meta"`
		} `json:"icon"`
		Label struct {
			Meta TextTemplateValues `json:"meta"`
		} `json:"label"`
	} `json:"informativeHeadband"`
	IsSelected bool `json:"isSelected"`
}
