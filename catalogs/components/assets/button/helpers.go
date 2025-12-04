package button

import (
	"path"
	"strings"

	"bitbucket.org/bakingthecookie/sdui-core-go/pkg/api"
)

func (template *ButtonTemplate) applyMetaValues(generalParams api.GeneralParams, meta Meta) {
	if meta.BorderColor != nil {
		template.BorderColor = meta.BorderColor
	}
	if meta.ID != "" {
		template.ID = meta.ID
	}
	if meta.EnableBackgroundColor != "" {
		template.EnableBackgroundColor = meta.EnableBackgroundColor
	}
	if meta.DisableBackgroundColor != "" {
		template.DisableBackgroundColor = meta.DisableBackgroundColor
	}
	if meta.Text.Value != "" {
		template.Title.Meta.Text = meta.Text.Value
	}
	if meta.Text.Size != nil {
		template.Title.Meta.TextSize = *meta.Text.Size
	}
	if meta.Text.Color != "" {
		template.Title.Meta.TextColor = meta.Text.Color
	}
	if meta.Text.WeightFont != "" {
		template.Title.Meta.WeightFont = meta.Text.WeightFont
	}
	if meta.Text.Alignment != "" {
		template.Title.Meta.TextAlignment = meta.Text.Alignment
	}
	if meta.Action != nil {
		action := Action{
			Type: "navigate",
		}
		if meta.Action.Endpoint != "" {
			action.Endpoint = &meta.Action.Endpoint
		}
		if meta.Action.Type != "" {
			action.Type = meta.Action.Type
		}
		if action.Type == "flow" {
			destination := "__flow_" + meta.CurrentPage
			if event := meta.Action.Event; event != "" {
				destination = destination + "__dispatch_" + strings.TrimSpace(event)
			}
			action.Destination = &destination
			action.Type = "navigate"
		}
		if meta.Action.Destination != "" {
			action.Destination = &meta.Action.Destination
			switch generalParams.Platform {
			case api.PlatformWeb:
			default:
				destination := path.Join("/api/flows/renderer/v1/render_page", *action.Destination)
				action.Destination = &destination
			}
		}

		if meta.Action.Message != nil {
			action.Message = meta.Action.Message
		}
		if meta.Action.Title != nil {
			action.Title = meta.Action.Title
		}

		template.Action = &action
	}
	if meta.AlwaysActive != nil {
		template.AlwaysActive = *meta.AlwaysActive
	}
}
