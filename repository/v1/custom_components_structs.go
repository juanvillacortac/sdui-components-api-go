package repositoryv1

import (
	"time"

	"bitbucket.org/bakingthecookie/sdui-components-api-go/catalogs"
	componentscatalogv1 "bitbucket.org/bakingthecookie/sdui-components-api-go/proto/generated/services/componentscatalog/v1"
	"bitbucket.org/bakingthecookie/sdui-core-go/pkg/dynpages"
	"bitbucket.org/bakingthecookie/sdui-core-go/pkg/dynpages/engine/componentinput"
	"google.golang.org/protobuf/types/known/structpb"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// CreateCustomComponentData define los datos para crear un nuevo componente personalizado.
// InputData y TemplateData son map[string]any para representar la estructura JSON.
type CreateCustomComponentData struct {
	ComponentKey string                              `json:"component_key"`
	Name         string                              `json:"name"`
	Description  string                              `json:"description,omitempty"`
	InputData    componentinput.ComponentInputSchema `json:"input_data"`
	TemplateData CustomComponentTemplate             `json:"template_data"`
}

type CustomComponentTemplate struct {
	HTMLCode string `json:"html"`
	CSSCode  string `json:"css"`
}

// UpdateCustomComponentData define los datos para actualizar un componente personalizado.
// ComponentKey identifica el componente a actualizar.
type UpdateCustomComponentData struct {
	ComponentKey string                               `json:"component_key"`
	Name         *string                              `json:"name"`
	Description  *string                              `json:"description,omitempty"`
	Active       *bool                                `json:"active"`
	InputData    *componentinput.ComponentInputSchema `json:"input_data"`
	TemplateData *CustomComponentTemplate             `json:"template_data"`
}

// CustomComponent representa un componente personalizado en la base de datos.
type CustomComponent struct {
	OrganizationID string                              `db:"organization_id" json:"organization_id"`
	ComponentKey   string                              `db:"component_key" json:"component_key"`
	Name           string                              `db:"name" json:"name"`
	Description    string                              `db:"description" json:"description,omitempty"`
	Active         bool                                `db:"active" json:"active"`
	InputData      componentinput.ComponentInputSchema `db:"input_data" json:"input_data"`       // Para JSONB
	TemplateData   CustomComponentTemplate             `db:"template_data" json:"template_data"` // Para JSONB
	CreatedAt      time.Time                           `db:"created_at" json:"created_at"`
	UpdatedAt      time.Time                           `db:"updated_at" json:"updated_at"`
}

func (component CustomComponent) ToProtoMessage(addPrefix bool) *componentscatalogv1.Component {
	inputSchema, _ := dynpages.ToMap(component.InputData)
	templateData, _ := dynpages.ToMap(component.TemplateData)
	inputSchemaStruct, _ := structpb.NewStruct(inputSchema)
	templateDataStruct, _ := structpb.NewStruct(templateData)
	key := component.ComponentKey
	if addPrefix {
		key = catalogs.CustomComponentsKeyPrefix + component.ComponentKey
	}
	exampleMeta, _ := structpb.NewStruct(component.InputData.ToMeta(true))
	msg := &componentscatalogv1.Component{
		OrganizationId: component.OrganizationID,
		ComponentKey:   key,
		Name:           component.Name,
		Description:    component.Description,
		Active:         component.Active,
		IsCustom:       true,
		InputSchema:    inputSchemaStruct,
		TemplateData:   templateDataStruct,
		ExampleMeta:    exampleMeta,
		CreatedAt:      timestamppb.New(component.CreatedAt),
		UpdatedAt:      timestamppb.New(component.UpdatedAt),
	}

	return msg
}

func (component CustomComponent) ToSlimProtoMessage(addPrefix bool) *componentscatalogv1.SlimComponent {
	key := component.ComponentKey
	if addPrefix {
		key = catalogs.CustomComponentsKeyPrefix + component.ComponentKey
	}
	msg := &componentscatalogv1.SlimComponent{
		OrganizationId: component.OrganizationID,
		ComponentKey:   key,
		Name:           component.Name,
		Description:    component.Description,
		Active:         component.Active,
		IsCustom:       true,
		CreatedAt:      timestamppb.New(component.CreatedAt),
		UpdatedAt:      timestamppb.New(component.UpdatedAt),
	}
	if len(component.InputData.Properties) > 0 {
		inputSchemaMap, _ := dynpages.ToMap(component.InputData)
		exampleMetaMap := component.InputData.ToMeta(true)
		msg.InputSchema, _ = structpb.NewStruct(inputSchemaMap)
		msg.ExampleMeta, _ = structpb.NewStruct(exampleMetaMap)
	}

	return msg
}
