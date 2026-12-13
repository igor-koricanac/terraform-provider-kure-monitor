package provider

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/igor-koricanac/terraform-provider-kure-monitor/internal/client"
)

var _ datasource.DataSource = &TeamDataSource{}

type TeamDataSource struct {
	client *client.Client
}

type TeamDataSourceModel struct {
	ID            types.Int64  `tfsdk:"id"`
	Name          types.String `tfsdk:"name"`
	Description   types.String `tfsdk:"description"`
	AccessLevel   types.String `tfsdk:"access_level"`
	AllNamespaces types.Bool   `tfsdk:"all_namespaces"`
	Namespaces    types.Set    `tfsdk:"namespaces"`
	Tabs          types.Set    `tfsdk:"tabs"`
}

func NewTeamDataSource() datasource.DataSource {
	return &TeamDataSource{}
}

func (d *TeamDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_team"
}

func (d *TeamDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Look up an existing Kure Monitor team by `name`.",
		Attributes: map[string]schema.Attribute{
			"id":             schema.Int64Attribute{Computed: true},
			"name":           schema.StringAttribute{Required: true},
			"description":    schema.StringAttribute{Computed: true},
			"access_level":   schema.StringAttribute{Computed: true},
			"all_namespaces": schema.BoolAttribute{Computed: true},
			"namespaces":     schema.SetAttribute{ElementType: types.StringType, Computed: true},
			"tabs":           schema.SetAttribute{ElementType: types.StringType, Computed: true},
		},
	}
}

func (d *TeamDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}
	c, ok := req.ProviderData.(*client.Client)
	if !ok {
		resp.Diagnostics.AddError("Unexpected DataSource Configure Type", fmt.Sprintf("Expected *client.Client, got %T", req.ProviderData))
		return
	}
	d.client = c
}

func (d *TeamDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data TeamDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	teams, err := d.client.ListTeams(ctx)
	if err != nil {
		resp.Diagnostics.AddError("Error listing teams", err.Error())
		return
	}

	var matched *client.Team
	for i := range teams {
		if teams[i].Name == data.Name.ValueString() {
			matched = &teams[i]
			break
		}
	}
	if matched == nil {
		resp.Diagnostics.AddError("Team not found", fmt.Sprintf("No team named %q was found.", data.Name.ValueString()))
		return
	}

	nsSet, diags := types.SetValueFrom(ctx, types.StringType, matched.Namespaces)
	resp.Diagnostics.Append(diags...)
	tabsSet, diags := types.SetValueFrom(ctx, types.StringType, matched.Tabs)
	resp.Diagnostics.Append(diags...)

	data.ID = types.Int64Value(matched.ID)
	data.Description = types.StringValue(matched.Description)
	data.AccessLevel = types.StringValue(matched.AccessLevel)
	data.AllNamespaces = types.BoolValue(matched.AllNamespaces)
	data.Namespaces = nsSet
	data.Tabs = tabsSet

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
