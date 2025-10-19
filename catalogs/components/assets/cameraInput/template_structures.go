package camerainput

import "bitbucket.org/bakingthecookie/sdui-core-go/pkg/dynpages"

type CameraInputTemplateExpandableCard = struct {
	HelpIcon           CameraInputTemplateExpandableCardHelpIcon           `json:"helpIcon" yaml:"helpIcon"`
	SubtitleCollapsed  CameraInputTemplateExpandableCardSubtitleCollapsed  `json:"subtitleCollapsed" yaml:"subtitleCollapsed"`
	SubtitleExpandable CameraInputTemplateExpandableCardSubtitleExpandable `json:"subtitleExpandable" yaml:"subtitleExpandable"`
	SuccessSubtitle    CameraInputTemplateExpandableCardSuccessSubtitle    `json:"successSubtitle" yaml:"successSubtitle"`
	SuccessTitle       CameraInputTemplateExpandableCardSuccessTitle       `json:"successTitle" yaml:"successTitle"`
	Title              CameraInputTemplateExpandableCardTitle              `json:"title" yaml:"title"`
}

type CameraInputTemplateExpandableCardHelpIcon = struct {
	SubtitleInfo CameraInputTemplateExpandableCardHelpIconSubtitleInfo `json:"subtitleInfo" yaml:"subtitleInfo"`
}

type CameraInputTemplateExpandableCardHelpIconSubtitleInfo = struct {
	Meta CameraInputTemplateExpandableCardHelpIconSubtitleInfoMeta `json:"meta" yaml:"meta"`
}

type CameraInputTemplateExpandableCardHelpIconSubtitleInfoMeta = struct {
	Text       string `json:"text" yaml:"text"`
	TextColor  string `json:"textColor" yaml:"textColor"`
	TextSize   int    `json:"textSize" yaml:"textSize"`
	WeightFont string `json:"weightFont" yaml:"weightFont"`
}

type CameraInputTemplateExpandableCardSubtitleCollapsed = struct {
	Meta CameraInputTemplateExpandableCardSubtitleCollapsedMeta `json:"meta" yaml:"meta"`
}

type CameraInputTemplateExpandableCardSubtitleCollapsedMeta = struct {
	Text       string `json:"text" yaml:"text"`
	TextColor  string `json:"textColor" yaml:"textColor"`
	TextSize   int    `json:"textSize" yaml:"textSize"`
	WeightFont string `json:"weightFont" yaml:"weightFont"`
}

type CameraInputTemplateExpandableCardSubtitleExpandable = struct {
	Meta CameraInputTemplateExpandableCardSubtitleExpandableMeta `json:"meta" yaml:"meta"`
}

type CameraInputTemplateExpandableCardSubtitleExpandableMeta = struct {
	Text       string `json:"text" yaml:"text"`
	TextColor  string `json:"textColor" yaml:"textColor"`
	TextSize   int    `json:"textSize" yaml:"textSize"`
	WeightFont string `json:"weightFont" yaml:"weightFont"`
}

type CameraInputTemplateExpandableCardSuccessSubtitle = struct {
	Meta CameraInputTemplateExpandableCardSuccessSubtitleMeta `json:"meta" yaml:"meta"`
}

type CameraInputTemplateExpandableCardSuccessSubtitleMeta = struct {
	Text       string `json:"text" yaml:"text"`
	TextColor  string `json:"textColor" yaml:"textColor"`
	TextSize   int    `json:"textSize" yaml:"textSize"`
	WeightFont string `json:"weightFont" yaml:"weightFont"`
}

type CameraInputTemplateExpandableCardSuccessTitle = struct {
	Meta CameraInputTemplateExpandableCardSuccessTitleMeta `json:"meta" yaml:"meta"`
}

type CameraInputTemplateExpandableCardSuccessTitleMeta = struct {
	Text       string `json:"text" yaml:"text"`
	TextColor  string `json:"textColor" yaml:"textColor"`
	TextSize   int    `json:"textSize" yaml:"textSize"`
	WeightFont string `json:"weightFont" yaml:"weightFont"`
}

type CameraInputTemplateExpandableCardTitle = struct {
	Meta CameraInputTemplateExpandableCardTitleMeta `json:"meta" yaml:"meta"`
}

type CameraInputTemplateExpandableCardTitleMeta = struct {
	Text       string `json:"text" yaml:"text"`
	TextColor  string `json:"textColor" yaml:"textColor"`
	TextSize   int    `json:"textSize" yaml:"textSize"`
	WeightFont string `json:"weightFont" yaml:"weightFont"`
}

type CameraInputTemplate struct {
	ExpandableCard CameraInputTemplateExpandableCard `json:"expandableCard" yaml:"expandableCard"`
	ID             string                            `json:"id" yaml:"id"`
	IsEnable       bool                              `json:"isEnable" yaml:"isEnable"`
	Required       bool                              `json:"required" yaml:"required"`
	Type           string                            `json:"type" yaml:"type"`
}

func (camerainput CameraInputTemplate) ToMap() map[string]any {
	var data map[string]any
	data, err := dynpages.ToMap(camerainput)
	if err != nil {
		return map[string]any{}
	}
	return data
}

func NewCameraInputTemplateFromMap(data map[string]any) CameraInputTemplate {
	var camerainput CameraInputTemplate
	if err := dynpages.UnmarshalMap(data, &camerainput); err != nil {
		return CameraInputTemplate{}
	}
	return camerainput
}
