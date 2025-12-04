package button

import "bitbucket.org/bakingthecookie/sdui-core-go/pkg/dynpages"

type Action = struct {
	Destination *string "json:\"destination,omitempty\""
	Endpoint    *string "json:\"endpoint,omitempty\""
	Message     *string `json:"message,omitempty"`
	Title       *string `json:"title,omitempty"`
	Type        string  "json:\"type\""
}

// You can define your meta properties here
type Meta struct {
	ID          string `json:"id"`
	CurrentPage string `json:"@currentPage"`
	Text        struct {
		Value      string `json:"value"`
		Alignment  string `json:"alignment"`
		Color      string `json:"color"`
		Size       *int   `json:"size,omitempty"`
		WeightFont string `json:"weightFont"`
	} `json:"text"`
	Action *struct {
		Destination string  `json:"destination"`
		Event       string  `json:"event"`
		Endpoint    string  `json:"endpoint"`
		Message     *string `json:"message,omitempty"`
		Title       *string `json:"title,omitempty"`
		Type        string  `json:"type"`
	} `json:"action"`
	DisableBackgroundColor string  `json:"disableBackgroundColor"`
	EnableBackgroundColor  string  `json:"enableBackgroundColor"`
	BorderColor            *string `json:"borderColor,omitempty"`
	AlwaysActive           *bool   `json:"alwaysActive"`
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
