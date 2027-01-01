// Copyright SnapSoft 2026
// SPDX-License-Identifier: MIT

package provider

import (
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/snapsoft/terraform-provider-context/internal/context/ctxevaluator"
	"github.com/snapsoft/terraform-provider-context/internal/context/ctxmodel"
	"github.com/snapsoft/terraform-provider-context/internal/context/ctxschema"
	"github.com/snapsoft/terraform-provider-context/internal/context/ctxvalidator"
	"github.com/snapsoft/terraform-provider-context/internal/utils"
)

var (
	_ datasource.DataSource = &labelDataSource{}
)

func NewLabelDataSource() datasource.DataSource {
	return &labelDataSource{}
}

type labelDataSource struct {
	// providerConfig's fields MUST NOT be mutated since this holds a reference to the provider's configuration, not a deep copy.
	// Mutating providerConfig's fields will affect all data sources managed with that provider instance.
	providerConfig *ctxmodel.ContextProviderConfigModel
}

type labelDataSourceModel struct {
	Name         types.String            `tfsdk:"name"`
	ResourceType types.String            `tfsdk:"resource_type"`
	Context      ctxschema.ContextSchema `tfsdk:"context"`
	Id           types.String            `tfsdk:"id"`
	Tags         types.Map               `tfsdk:"tags"`
}

func (d *labelDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = "context_label"
}

func (d *labelDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Reads the context stack built by one or more context_namespace data sources and produces a canonical resource ID and a tags map.",
		Attributes: map[string]schema.Attribute{
			"name": schema.StringAttribute{
				MarkdownDescription: "The name of this resource label. Included in the generated ID.",
				Required:            true,
			},
			"resource_type": schema.StringAttribute{
				MarkdownDescription: "The type of the resource being labelled (e.g. `s3-bucket`). Included in the ID when `include_resource_type_in_id = true` on the active namespace or provider.",
				Required:            true,
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(2),
				},
			},
			"context": schema.SingleNestedAttribute{
				MarkdownDescription: "The context stack built by one or more `context_namespace` data sources. Must contain at least one namespace entry.",
				Required:            true,
				Attributes: map[string]schema.Attribute{
					"stack": schema.ListNestedAttribute{
						MarkdownDescription: "Ordered list of context stack elements. Must contain at least one `ns` (namespace) entry.",
						Required:            true,
						Validators: []validator.List{
							ctxvalidator.ContextStackOrderValidator(ctxmodel.ContextTypeLabel),
						},
						NestedObject: schema.NestedAttributeObject{
							Attributes: contextStackElementAttributes(),
						},
					},
				},
			},
			"id": schema.StringAttribute{
				MarkdownDescription: "The computed resource identifier, derived from namespace names and shaped by `id_casing`, `id_prefix`, and `include_resource_type_in_id`. Overridden by a mapper that sets `context.outputs.id`.",
				Computed:            true,
			},
			"tags": schema.MapAttribute{
				MarkdownDescription: "Additional tags merged with the computed tags. Explicit values win on key conflicts with mapper-produced tags. When read, contains the computed tags map: defaults to `{ Name = <id> }`, enriched by mapper functions and merged with any explicitly provided `tags`.",
				Computed:            true,
				Optional:            true,
				ElementType:         types.StringType,
			},
		},
	}
}

func (d *labelDataSource) Configure(ctx context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}

	providerConfig, ok := req.ProviderData.(*ctxmodel.ContextProviderConfigModel)
	if !ok {
		resp.Diagnostics.AddError(
			"Unexpected Data Source Configure Type",
			fmt.Sprintf("Expected *ContextProviderConfigModel, but got: %T.", req.ProviderData),
		)

		return
	}

	d.providerConfig = providerConfig
}

func (d *labelDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var dataSource labelDataSourceModel

	diags := req.Config.Get(ctx, &dataSource)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	// Add resource_type as variable to the item stack element
	itemVars, diags := types.MapValue(types.StringType, map[string]attr.Value{"resource_type": dataSource.ResourceType})
	resp.Diagnostics.Append(diags...)
	if diags.HasError() {
		return
	}
	dataSource.Context.Stack.AddWithNameLabelVars(dataSource.Name, ctxmodel.ContextTypeLabel, itemVars)

	// Collect context data and evaluate the mappers on it
	stack := dataSource.Context.Stack.ToAnyGoType(ctx)
	vars := dataSource.Context.Stack.GetStackVarsInTopDownOrder(ctx)
	vars = utils.MergeMaps(d.providerConfig.Vars, vars)
	extraJqParams := map[string]any{
		"stack": stack,
		"vars":  utils.ToAnyMap(vars),
	}
	mappers := dataSource.Context.Stack.GetStackMappersInBottomUpOrder()
	*mappers = append(*mappers, *d.providerConfig.MapperFunctions...)
	evaluatedContextMain, err := ctxevaluator.EvaluateJqMappers(*mappers, extraJqParams)
	if err != nil {
		diags.AddError("Failed to evaluate the context with the given mappers", err.Error())
		resp.Diagnostics.Append(diags...)
		return
	}

	// Extract id and tags from evaluated context outputs section
	contextOutput, err := ctxevaluator.EvaluateContextOutput(evaluatedContextMain)
	if err != nil {
		diags.AddError("Failed to retrieve required output values from the 'context.main' data structure", err.Error())
		resp.Diagnostics.Append(diags...)
		return
	}

	// Apply default id: computed from namespace names with casing and prefix.
	// Only used when no mapper has set the id.
	if contextOutput.Id == "" {
		contextOutput.Id = d.computeDefaultId(dataSource)
	}

	// If tags were not set by any mapper, default to {"Name": <id>}
	if contextOutput.Tags == nil {
		contextOutput.Tags = map[string]string{"Name": contextOutput.Id}
	}

	tagMap, err := utils.ConvertGoMapToTfMap(contextOutput.Tags)
	if err != nil {
		diags.AddError("Failed to convert go map to terraform map value", err.Error())
		resp.Diagnostics.Append(diags...)
		return
	}
	dataSource.Id = types.StringValue(contextOutput.Id)
	// NOTE (CSLB-25): fix discovered while writing acceptance tests. The documented contract for the
	// `tags` argument is that explicitly provided values win on key conflicts with computed/mapper tags,
	// but the arguments were previously passed in the opposite order (computed tags won).
	dataSource.Tags, err = utils.MergeTfMaps(tagMap, dataSource.Tags)
	if err != nil {
		diags.AddError("Failed to merge context tags with currently given tags", err.Error())
		resp.Diagnostics.Append(diags...)
		return
	}

	// Return the full context if TF_LOG value is DEBUG
	tfLogEnv := strings.ToUpper(os.Getenv("TF_LOG"))
	if tfLogEnv != "DEBUG" {
		dataSource.Context = *ctxschema.NewEmptyContextModel()
	}

	diags = resp.State.Set(ctx, &dataSource)
	resp.Diagnostics.Append(diags...)
}

// computeDefaultId builds the default id from namespace names, applying casing and prefix.
// Namespace-level settings take precedence over provider-level settings.
// If include_resource_type_in_id is true, the resource_type is appended.
// Falls back to the label name if no parts are available.
func (d *labelDataSource) computeDefaultId(dataSource labelDataSourceModel) string {
	// Resolve effective id_casing (last namespace with a value wins, then provider config)
	idCasing := d.providerConfig.IdCasing
	if effectiveCasing, ok := dataSource.Context.Stack.GetEffectiveIdCasing(); ok {
		idCasing = effectiveCasing
	}

	// Resolve effective id_prefix
	idPrefix := d.providerConfig.IdPrefix
	if effectivePrefix, ok := dataSource.Context.Stack.GetEffectiveIdPrefix(); ok {
		idPrefix = effectivePrefix
	}

	// Resolve effective include_resource_type_in_id
	includeResourceType := d.providerConfig.IncludeResourceTypeInId
	if effectiveInclude, ok := dataSource.Context.Stack.GetEffectiveIncludeResourceTypeInId(); ok {
		includeResourceType = effectiveInclude
	}

	// Build the parts list
	parts := make([]string, 0)
	if idPrefix != "" {
		parts = append(parts, idPrefix)
	}
	parts = append(parts, dataSource.Context.Stack.GetNamespaceNames()...)
	parts = append(parts, dataSource.Name.ValueString())
	if includeResourceType {
		parts = append(parts, dataSource.ResourceType.ValueString())
	}

	computed := utils.ApplyCasing(parts, idCasing)
	if computed == "" {
		// Fall back to name when no parts are available
		return dataSource.Name.ValueString()
	}
	return computed
}
