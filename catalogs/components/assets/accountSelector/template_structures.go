package accountselector

import "bitbucket.org/bakingthecookie/sdui-core-go/pkg/dynpages"

type AccountSelectorTemplateAccountPicker = struct {
	Accounts      []any                                             `json:"accounts" yaml:"accounts"`
	ID            string                                            `json:"id" yaml:"id"`
	LeftIcon      AccountSelectorTemplateAccountPickerLeftIcon      `json:"leftIcon" yaml:"leftIcon"`
	RightIcon     AccountSelectorTemplateAccountPickerRightIcon     `json:"rightIcon" yaml:"rightIcon"`
	SelectedValue AccountSelectorTemplateAccountPickerSelectedValue `json:"selectedValue" yaml:"selectedValue"`
	SubTitle      AccountSelectorTemplateAccountPickerSubTitle      `json:"subTitle" yaml:"subTitle"`
	Title         AccountSelectorTemplateAccountPickerTitle         `json:"title" yaml:"title"`
}

type AccountSelectorTemplateAccountPickerLeftIcon = struct {
	Icon AccountSelectorTemplateAccountPickerLeftIconIcon `json:"icon" yaml:"icon"`
}

type AccountSelectorTemplateAccountPickerLeftIconIcon = struct {
	ActiveIcon        string `json:"activeIcon" yaml:"activeIcon"`
	ActiveTintColor   string `json:"activeTintColor" yaml:"activeTintColor"`
	DefaultIcon       string `json:"defaultIcon" yaml:"defaultIcon"`
	DefaultTintColor  string `json:"defaultTintColor" yaml:"defaultTintColor"`
	InactiveIcon      string `json:"inactiveIcon" yaml:"inactiveIcon"`
	InactiveTintColor string `json:"inactiveTintColor" yaml:"inactiveTintColor"`
}

type AccountSelectorTemplateAccountPickerRightIcon = struct {
	Icon AccountSelectorTemplateAccountPickerRightIconIcon `json:"icon" yaml:"icon"`
}

type AccountSelectorTemplateAccountPickerRightIconIcon = struct {
	ActiveIcon        string `json:"activeIcon" yaml:"activeIcon"`
	ActiveTintColor   string `json:"activeTintColor" yaml:"activeTintColor"`
	DefaultIcon       string `json:"defaultIcon" yaml:"defaultIcon"`
	DefaultTintColor  string `json:"defaultTintColor" yaml:"defaultTintColor"`
	InactiveIcon      string `json:"inactiveIcon" yaml:"inactiveIcon"`
	InactiveTintColor string `json:"inactiveTintColor" yaml:"inactiveTintColor"`
}

type AccountSelectorTemplateAccountPickerSelectedValue = any

type AccountSelectorTemplateAccountPickerSubTitle = struct {
	Meta AccountSelectorTemplateAccountPickerSubTitleMeta `json:"meta" yaml:"meta"`
}

type AccountSelectorTemplateAccountPickerSubTitleMeta = struct {
	Text          string `json:"text" yaml:"text"`
	TextAlignment string `json:"textAlignment" yaml:"textAlignment"`
	TextColor     string `json:"textColor" yaml:"textColor"`
	TextSize      int    `json:"textSize" yaml:"textSize"`
	WeightFont    string `json:"weightFont" yaml:"weightFont"`
}

type AccountSelectorTemplateAccountPickerTitle = struct {
	Meta AccountSelectorTemplateAccountPickerTitleMeta `json:"meta" yaml:"meta"`
}

type AccountSelectorTemplateAccountPickerTitleMeta = struct {
	Text          string `json:"text" yaml:"text"`
	TextAlignment string `json:"textAlignment" yaml:"textAlignment"`
	TextColor     string `json:"textColor" yaml:"textColor"`
	TextSize      int    `json:"textSize" yaml:"textSize"`
	WeightFont    string `json:"weightFont" yaml:"weightFont"`
}

type AccountSelectorTemplateBottomSheet = any

type AccountSelectorTemplateTitle = struct {
	Meta AccountSelectorTemplateTitleMeta `json:"meta" yaml:"meta"`
}

type AccountSelectorTemplateTitleMeta = struct {
	Text          string `json:"text" yaml:"text"`
	TextAlignment string `json:"textAlignment" yaml:"textAlignment"`
	TextColor     string `json:"textColor" yaml:"textColor"`
	TextSize      int    `json:"textSize" yaml:"textSize"`
	WeightFont    string `json:"weightFont" yaml:"weightFont"`
}

type AccountSelectorTemplate struct {
	AccountPicker AccountSelectorTemplateAccountPicker `json:"accountPicker" yaml:"accountPicker"`
	BottomSheet   AccountSelectorTemplateBottomSheet   `json:"bottomSheet" yaml:"bottomSheet"`
	ID            string                               `json:"id" yaml:"id"`
	Required      bool                                 `json:"required" yaml:"required"`
	Title         AccountSelectorTemplateTitle         `json:"title" yaml:"title"`
	Type          string                               `json:"type" yaml:"type"`
}

func (accountselector AccountSelectorTemplate) ToMap() map[string]any {
	var data map[string]any
	data, err := dynpages.ToMap(accountselector)
	if err != nil {
		return map[string]any{}
	}
	return data
}

func NewAccountSelectorTemplateFromMap(data map[string]any) AccountSelectorTemplate {
	var accountselector AccountSelectorTemplate
	if err := dynpages.UnmarshalMap(data, &accountselector); err != nil {
		return AccountSelectorTemplate{}
	}
	return accountselector
}
