package provider

import (
	"context"
	"os"
	"strconv"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/igor-koricanac/terraform-provider-kure-monitor/internal/client"
)

var _ provider.Provider = &KureMonitorProvider{}

type KureMonitorProvider struct {
	version string
}

type KureMonitorProviderModel struct {
	Endpoint types.String `tfsdk:"endpoint"`
	Token    types.String `tfsdk:"token"`
	Insecure types.Bool   `tfsdk:"insecure"`
}

func New(version string) func() provider.Provider {
	return func() provider.Provider {
		return &KureMonitorProvider{version: version}
	}
}

func (p *KureMonitorProvider) Metadata(_ context.Context, _ provider.MetadataRequest, resp *provider.MetadataResponse) {
	resp.TypeName = "kure_monitor"
	resp.Version = p.version
}

func (p *KureMonitorProvider) Schema(_ context.Context, _ provider.SchemaRequest, resp *provider.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Manage Kure Monitor RBAC (teams, team memberships, and users) via Terraform.",
		Attributes: map[string]schema.Attribute{
			"endpoint": schema.StringAttribute{
				MarkdownDescription: "Base URL of the Kure Monitor API (e.g. `https://kure.example.com`). Can also be set via `KURE_MONITOR_ENDPOINT`.",
				Optional:            true,
			},
			"token": schema.StringAttribute{
				MarkdownDescription: "Admin bearer token (`KURE_SERVICE_TOKEN`). Can also be set via `KURE_MONITOR_TOKEN`.",
				Optional:            true,
				Sensitive:           true,
			},
			"insecure": schema.BoolAttribute{
				MarkdownDescription: "Skip TLS certificate verification. Can also be set via `KURE_MONITOR_INSECURE`.",
				Optional:            true,
			},
		},
	}
}

func (p *KureMonitorProvider) Configure(ctx context.Context, req provider.ConfigureRequest, resp *provider.ConfigureResponse) {
	var data KureMonitorProviderModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	endpoint := os.Getenv("KURE_MONITOR_ENDPOINT")
	if !data.Endpoint.IsNull() && !data.Endpoint.IsUnknown() {
		endpoint = data.Endpoint.ValueString()
	}

	token := os.Getenv("KURE_MONITOR_TOKEN")
	if !data.Token.IsNull() && !data.Token.IsUnknown() {
		token = data.Token.ValueString()
	}

	insecure := false
	if envIns := os.Getenv("KURE_MONITOR_INSECURE"); envIns != "" {
		if b, err := strconv.ParseBool(envIns); err == nil {
			insecure = b
		}
	}
	if !data.Insecure.IsNull() && !data.Insecure.IsUnknown() {
		insecure = data.Insecure.ValueBool()
	}

	if endpoint == "" {
		resp.Diagnostics.AddError("Missing Kure Monitor Endpoint", "Set `endpoint` in the provider block or `KURE_MONITOR_ENDPOINT` environment variable.")
		return
	}
	if token == "" {
		resp.Diagnostics.AddError("Missing Kure Monitor Token", "Set `token` in the provider block or `KURE_MONITOR_TOKEN` environment variable.")
		return
	}

	c := client.New(endpoint, token, insecure)
	resp.DataSourceData = c
	resp.ResourceData = c
}

func (p *KureMonitorProvider) Resources(_ context.Context) []func() resource.Resource {
	return []func() resource.Resource{
		NewTeamResource,
		NewTeamMembershipResource,
		NewUserResource,
	}
}

func (p *KureMonitorProvider) DataSources(_ context.Context) []func() datasource.DataSource {
	return []func() datasource.DataSource{
		NewTeamDataSource,
		NewUserDataSource,
	}
}
