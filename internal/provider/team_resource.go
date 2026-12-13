package provider

import (
	"context"
	"fmt"
	"strconv"

	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/setdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/igor-koricanac/terraform-provider-kure-monitor/internal/client"
)

var (
	_ resource.Resource                = &TeamResource{}
	_ resource.ResourceWithImportState = &TeamResource{}
)

type TeamResource struct {
	client *client.Client
}

type TeamResourceModel struct {
	ID            types.Int64  `tfsdk:"id"`
	Name          types.String `tfsdk:"name"`
	Description   types.String `tfsdk:"description"`
	AccessLevel   types.String `tfsdk:"access_level"`
	AllNamespaces types.Bool   `tfsdk:"all_namespaces"`
	Namespaces    types.Set    `tfsdk:"namespaces"`
	Tabs          types.Set    `tfsdk:"tabs"`
}

func NewTeamResource() resource.Resource {
	return &TeamResource{}
}

func (r *TeamResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_team"
}

func (r *TeamResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	defaultTabs, _ := types.SetValue(types.StringType, []attr.Value{
		types.StringValue("pod_monitoring"),
		types.StringValue("security_scanner"),
		types.StringValue("diagram"),
		types.StringValue("ai_advice"),
	})
	emptySet, _ := types.SetValue(types.StringType, []attr.Value{})

	resp.Schema = schema.Schema{
		MarkdownDescription: "Manages a Kure Monitor RBAC team, including its namespace scope, access level, and visible UI tabs.",
		Attributes: map[string]schema.Attribute{
			"id": schema.Int64Attribute{
				MarkdownDescription: "Numeric ID of the team.",
				Computed:            true,
				PlanModifiers: []planmodifier.Int64{
					int64planmodifier.UseStateForUnknown(),
				},
			},
			"name": schema.StringAttribute{
				MarkdownDescription: "Unique name of the team.",
				Required:            true,
			},
			"description": schema.StringAttribute{
				MarkdownDescription: "Optional description of the team.",
				Optional:            true,
				Computed:            true,
				Default:             stringdefault.StaticString(""),
			},
			"access_level": schema.StringAttribute{
				MarkdownDescription: "Permission level for the team: `read` or `write`.",
				Optional:            true,
				Computed:            true,
				Default:             stringdefault.StaticString("read"),
				Validators: []validator.String{
					stringvalidator.OneOf("read", "write"),
				},
			},
			"all_namespaces": schema.BoolAttribute{
				MarkdownDescription: "When `true`, grants the team access to all Kubernetes namespaces.",
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(false),
			},
			"namespaces": schema.SetAttribute{
				MarkdownDescription: "Set of Kubernetes namespaces the team can access (ignored when `all_namespaces = true`).",
				ElementType:         types.StringType,
				Optional:            true,
				Computed:            true,
				Default:             setdefault.StaticValue(emptySet),
			},
			"tabs": schema.SetAttribute{
				MarkdownDescription: "Set of UI tabs visible to the team (e.g. `pod_monitoring`, `security_scanner`, `diagram`, `ai_advice`).",
				ElementType:         types.StringType,
				Optional:            true,
				Computed:            true,
				Default:             setdefault.StaticValue(defaultTabs),
			},
		},
	}
}

func (r *TeamResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}
	c, ok := req.ProviderData.(*client.Client)
	if !ok {
		resp.Diagnostics.AddError("Unexpected Resource Configure Type", fmt.Sprintf("Expected *client.Client, got %T", req.ProviderData))
		return
	}
	r.client = c
}

func (r *TeamResource) modelToRequest(ctx context.Context, m TeamResourceModel) (client.TeamRequest, diag.Diagnostics) {
	var diags diag.Diagnostics
	var namespaces, tabs []string
	if !m.Namespaces.IsNull() && !m.Namespaces.IsUnknown() {
		diags.Append(m.Namespaces.ElementsAs(ctx, &namespaces, false)...)
	}
	if namespaces == nil {
		namespaces = []string{}
	}
	if !m.Tabs.IsNull() && !m.Tabs.IsUnknown() {
		diags.Append(m.Tabs.ElementsAs(ctx, &tabs, false)...)
	}
	if tabs == nil {
		tabs = []string{}
	}
	return client.TeamRequest{
		Name:          m.Name.ValueString(),
		Description:   m.Description.ValueString(),
		AccessLevel:   m.AccessLevel.ValueString(),
		AllNamespaces: m.AllNamespaces.ValueBool(),
		Namespaces:    namespaces,
		Tabs:          tabs,
	}, diags
}

func teamToModel(ctx context.Context, t *client.Team) (TeamResourceModel, diag.Diagnostics) {
	var diags diag.Diagnostics
	ns := t.Namespaces
	if ns == nil {
		ns = []string{}
	}
	nsSet, d := types.SetValueFrom(ctx, types.StringType, ns)
	diags.Append(d...)

	tabs := t.Tabs
	if tabs == nil {
		tabs = []string{}
	}
	tabsSet, d := types.SetValueFrom(ctx, types.StringType, tabs)
	diags.Append(d...)

	return TeamResourceModel{
		ID:            types.Int64Value(t.ID),
		Name:          types.StringValue(t.Name),
		Description:   types.StringValue(t.Description),
		AccessLevel:   types.StringValue(t.AccessLevel),
		AllNamespaces: types.BoolValue(t.AllNamespaces),
		Namespaces:    nsSet,
		Tabs:          tabsSet,
	}, diags
}

func (r *TeamResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan TeamResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	apiReq, diags := r.modelToRequest(ctx, plan)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	created, err := r.client.CreateTeam(ctx, apiReq)
	if err != nil {
		resp.Diagnostics.AddError("Error creating team", err.Error())
		return
	}

	state, diags := teamToModel(ctx, created)
	resp.Diagnostics.Append(diags...)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *TeamResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state TeamResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	team, err := r.client.GetTeam(ctx, state.ID.ValueInt64())
	if err != nil {
		if client.IsNotFound(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Error reading team", err.Error())
		return
	}

	newState, diags := teamToModel(ctx, team)
	resp.Diagnostics.Append(diags...)
	resp.Diagnostics.Append(resp.State.Set(ctx, &newState)...)
}

func (r *TeamResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan TeamResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	apiReq, diags := r.modelToRequest(ctx, plan)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	updated, err := r.client.UpdateTeam(ctx, plan.ID.ValueInt64(), apiReq)
	if err != nil {
		resp.Diagnostics.AddError("Error updating team", err.Error())
		return
	}

	state, diags := teamToModel(ctx, updated)
	resp.Diagnostics.Append(diags...)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *TeamResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state TeamResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if err := r.client.DeleteTeam(ctx, state.ID.ValueInt64()); err != nil && !client.IsNotFound(err) {
		resp.Diagnostics.AddError("Error deleting team", err.Error())
	}
}

func (r *TeamResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	id, err := strconv.ParseInt(req.ID, 10, 64)
	if err != nil {
		resp.Diagnostics.AddError("Invalid Team ID", fmt.Sprintf("Expected numeric team ID, got %q: %s", req.ID, err))
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), id)...)
}
