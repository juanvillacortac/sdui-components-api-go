package cardproductsselectorv2

type TextTemplateValues = struct {
	Text          string `json:"text"`
	TextAlignment string `json:"textAlignment"`
	TextColor     string `json:"textColor"`
	TextSize      int    `json:"textSize"`
	WeightFont    string `json:"weightFont"`
}

type LabelItem = struct {
	ID        string `json:"id"`
	LabelIcon struct {
		Icon struct {
			Meta struct {
				ForegroundColor string `json:"foregroundColor"`
				Gravity         string `json:"gravity"`
				Icon            string `json:"icon"`
			} `json:"meta"`
		} `json:"icon"`
		Label struct {
			Meta struct {
				Text          string `json:"text"`
				TextAlignment string `json:"textAlignment"`
				TextColor     string `json:"textColor"`
				TextSize      int    `json:"textSize"`
				WeightFont    string `json:"weightFont"`
			} `json:"meta"`
		} `json:"label"`
	} `json:"labelIcon"`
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
		BottomSheetLabelList map[string]any `json:"bottomSheetLabelList"`
		Icon                 struct {
			Meta struct {
				Icon            string `json:"icon"`
				Gravity         string `json:"gravity"`
				ForegroundColor string `json:"foregroundColor"`
			} `json:"meta"`
		} `json:"icon"`
		Label struct {
			Meta struct {
				Text          string `json:"text"`
				TextAlignment string `json:"textAlignment"`
				TextColor     string `json:"textColor"`
				TextSize      int    `json:"textSize"`
				WeightFont    string `json:"weightFont"`
			} `json:"meta"`
		} `json:"label"`
	} `json:"informativeHeadband"`
	IsSelected bool `json:"isSelected"`
}
