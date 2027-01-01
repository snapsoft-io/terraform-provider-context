// Copyright SnapSoft 2027
// SPDX-License-Identifier: MIT

package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/snapsoft/terraform-provider-context/internal/context/ctxmodel"
	"github.com/snapsoft/terraform-provider-context/internal/context/ctxschema"
	"github.com/snapsoft/terraform-provider-context/internal/context/ctxvalidator"
)

var (
	_ datasource.DataSource = &namespaceDataSource{}
)

func NewNamespaceDataSource() datasource.DataSource {
	return &namespaceDataSource{}
}

type namespaceDataSource struct{}

type namespaceDataSourceSchema struct {
	Name                    types.String                             `tfsdk:"name"`
	Context                 ctxschema.ContextSchema                  `tfsdk:"context"`
	Vars                    types.Map                                `tfsdk:"vars"`
	Mappers                 *[]ctxschema.ContextMapperFunctionSchema `tfsdk:"mappers"`
	IdCasing                types.String                             `tfsdk:"id_casing"`
	IdPrefix                types.String                             `tfsdk:"id_prefix"`
	IncludeResourceTypeInId types.Bool                               `tfsdk:"include_resource_type_in_id"`
}

func (d *namespaceDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = "context_namespace"
}

func (d *namespaceDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Adds a namespace entry to the context stack and propagates optional ID-shaping settings (id_casing, id_prefix, include_resource_type_in_id) to downstream context_label data sources.",
		Attributes: map[string]schema.Attribute{
			"name": schema.StringAttribute{
				MarkdownDescription: "The name of this namespace entry. Becomes part of the generated resource ID.",
				Required:            true,
			},
			"context": schema.SingleNestedAttribute{
				MarkdownDescription: "The current context stack. Pass `{ stack = [] }` to start a new stack, or pass the `context` output of a previous `context_namespace` to extend an existing one. When read, contains the updated context stack with this namespace appended. Pass this to the next `context_namespace` or to a `context_label`.",
				Required:            true,
				Attributes: map[string]schema.Attribute{
					"stack": schema.ListNestedAttribute{
						MarkdownDescription: "Ordered list of context stack elements.",
						Required:            true,
						Validators: []validator.List{
							ctxvalidator.ContextStackOrderValidator(ctxmodel.ContextTypeNamespace),
						},
						NestedObject: schema.NestedAttributeObject{
							Attributes: contextStackElementAttributes(),
						},
					},
				},
			},
			"vars": schema.MapAttribute{
				MarkdownDescription: "Variables scoped to this namespace. Available as `.vars` inside mapper functions. Override provider-level vars on key conflicts.",
				Optional:            true,
				ElementType:         types.StringType,
			},
			"mappers": schema.ListNestedAttribute{
				MarkdownDescription: "JQ-based mapper functions attached to this namespace. Applied bottom-up when `context_label` runs.",
				Optional:            true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"name": schema.StringAttribute{
							MarkdownDescription: mapperNameDescription,
							Required:            true,
						},
						"run_condition": schema.StringAttribute{
							MarkdownDescription: mapperRunConditionDescription,
							Optional:            true,
						},
						"function": schema.StringAttribute{
							MarkdownDescription: mapperFunctionDescription,
							Required:            true,
						},
					},
				},
			},
			"id_casing": schema.StringAttribute{
				MarkdownDescription: "Casing style for generated IDs. One of: `kebab-case` (default), `snake_case`, `camelCase`, `PascalCase`. Overrides the provider-level default. The value from the deepest namespace in the stack wins.",
				Optional:            true,
				Validators: []validator.String{
					stringvalidator.OneOf(ctxvalidator.ValidIdCasingValues...),
				},
			},
			"id_prefix": schema.StringAttribute{
				MarkdownDescription: "Fixed string prepended to the generated ID. Overrides the provider-level default. The value from the deepest namespace in the stack wins.",
				Optional:            true,
			},
			"include_resource_type_in_id": schema.BoolAttribute{
				MarkdownDescription: "When `true`, the `resource_type` value from the downstream `context_label` is appended to the generated ID. Overrides the provider-level default. The value from the deepest namespace in the stack wins.",
				Optional:            true,
			},
		},
	}
}

func (d *namespaceDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var dataSource namespaceDataSourceSchema

	diags := req.Config.Get(ctx, &dataSource)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	dataSource.Context.Stack.Add(
		dataSource.Name,
		ctxmodel.ContextTypeNamespace,
		dataSource.Vars,
		dataSource.Mappers,
		dataSource.IdCasing,
		dataSource.IdPrefix,
		dataSource.IncludeResourceTypeInId,
	)

	diags = resp.State.Set(ctx, &dataSource)
	resp.Diagnostics.Append(diags...)
}
