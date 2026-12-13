package provider

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/igor-koricanac/terraform-provider-kure-monitor/internal/client"
)

var _ datasource.DataSource = &UserDataSource{}

type UserDataSource struct {
	client *client.Client
}

type UserDataSourceModel struct {
	ID       types.Int64  `tfsdk:"id"`
	Username types.String `tfsdk:"username"`
	Email    types.String `tfsdk:"email"`
	Role     types.String `tfsdk:"role"`
}

func NewUserDataSource() datasource.DataSource {
	return &UserDataSource{}
}

func (d *UserDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_user"
}

func (d *UserDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Look up an existing Kure Monitor user by `email` or `username`.",
		Attributes: map[string]schema.Attribute{
			"id":       schema.Int64Attribute{Computed: true},
			"username": schema.StringAttribute{Optional: true, Computed: true},
			"email":    schema.StringAttribute{Optional: true, Computed: true},
			"role":     schema.StringAttribute{Computed: true},
		},
	}
}

func (d *UserDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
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

func (d *UserDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data UserDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	identifier := ""
	if !data.Email.IsNull() && data.Email.ValueString() != "" {
		identifier = data.Email.ValueString()
	} else if !data.Username.IsNull() && data.Username.ValueString() != "" {
		identifier = data.Username.ValueString()
	} else {
		resp.Diagnostics.AddError("Missing lookup attribute", "Provide either `email` or `username`.")
		return
	}

	users, err := d.client.ListUsers(ctx)
	if err != nil {
		resp.Diagnostics.AddError("Error listing users", err.Error())
		return
	}

	u, ok := client.ResolveUserIdentifier(users, identifier)
	if !ok {
		resp.Diagnostics.AddError("User not found", fmt.Sprintf("No user matching %q was found.", identifier))
		return
	}

	data.ID = types.Int64Value(u.ID)
	data.Username = types.StringValue(u.Username)
	data.Email = types.StringValue(u.Email)
	data.Role = types.StringValue(u.Role)
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
