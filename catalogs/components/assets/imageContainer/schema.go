package imagecontainer

import "bitbucket.org/bakingthecookie/sdui-core-go/pkg/dynpages/engine/componentinput"

var Schema = componentinput.ComponentInputSchema{
	Properties: []componentinput.InputPropertyDefinition{
		{
			Type:        componentinput.PropertyTypeObject,
			Key:         "image",
			Description: "Propiedades de la imagen",
			Label:       "Contenedor de imagen",
			Required:    true,
			ObjectProperties: []componentinput.InputPropertyDefinition{
				{
					Key:          "icon",
					Type:         componentinput.PropertyTypeString,
					DefaultValue: "https://wallpapers.com/images/hd/placeholder-image-icon-xnza9huzqnpnrpyd.png",
					Label:        "URL de la imagen",
					Required:     true,
				},
				{
					Key:          "width",
					Type:         componentinput.PropertyTypeNumber,
					DefaultValue: 320,
					Required:     true,
					Label:        "Ancho en pixeles de la imagen",
				},
				{
					Key:          "height",
					Type:         componentinput.PropertyTypeNumber,
					DefaultValue: 320,
					Required:     true,
					Label:        "Alto en pixeles de la imagen",
				},
				{
					Type:         componentinput.PropertyTypeSelect,
					Key:          "alignment",
					Label:        "Alineación",
					Description:  "Alinceación de la imagen",
					DefaultValue: "center",
					Required:     true,
					SelectOptions: []componentinput.SelectOption{
						{
							Label: "Izquierda",
							Value: "left",
						},
						{
							Label: "Centro",
							Value: "center",
						},
						{
							Label: "Derecha",
							Value: "right",
						},
					},
					Bindable: false,
				},
				{
					Type:         componentinput.PropertyTypeSelect,
					Key:          "scaleType",
					Label:        "Alineación",
					Description:  "Scalado de la imagen",
					DefaultValue: "fit",
					SelectOptions: []componentinput.SelectOption{
						{
							Label: "Ajustar",
							Value: "fit",
						},
						{
							Label: "Llenar",
							Value: "fill",
						},
						{
							Label: "Cortar",
							Value: "crop",
						},
					},
					Bindable: false,
				},
			},
		},
	},
}
