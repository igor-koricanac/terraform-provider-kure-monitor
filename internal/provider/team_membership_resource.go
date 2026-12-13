package provider

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/igor-koricanac/terraform-provider-kure-monitor/internal/client"
)

var (
	_ resource.Resource                = &TeamMembershipResource{}
	_ resource.ResourceWithImportState = &TeamMembershipResource{}
)

type TeamMembershipResource struct {
	client *client.Client
}

type TeamMembershipResourceModel struct {
	TeamID  types.Int64 `tfsdk:"team_id"`
	Members types.Set   `tfsdk:"members"`
}

func NewTeamMembershipResource() resource.Resource {
	return &TeamMembershipResource{}
}

func (r *TeamMembershipResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_team_membership"
}

func (r *TeamMembershipResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Authoritatively manages the members of a Kure Monitor team. Pass user **emails** or **usernames** directly — no `data` blocks required.",
		Attributes: map[string]schema.Attribute{
			"team_id": schema.Int64Attribute{
				MarkdownDescription: "ID of the team (`kure_monitor_team.example.id`).",
				Required:            true,
				PlanModifiers: []planmodifier.Int64{
					int64planmodifier.RequiresReplace(),
				},
			},
			"members": schema.SetAttribute{
				MarkdownDescription: "Set of user emails (case-insensitive) or usernames to assign to the team.",
				ElementType:         types.StringType,
				Required:            true,
			},
		},
	}
}

func (r *TeamMembershipResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

// syncMembers reconciles the team's current members in Kure Monitor to match desiredIdentifiers.
func (r *TeamMembershipResource) syncMembers(ctx context.Context, teamID int64, desiredIdentifiers []string) error {
	users, err := r.client.ListUsers(ctx)
	if err != nil {
		return fmt.Errorf("list users: %w", err)
	}

	desiredIDs := make(map[int64]bool, len(desiredIdentifiers))
	for _, ident := range desiredIdentifiers {
		u, ok := client.ResolveUserIdentifier(users, ident)
		if !ok {
			return fmt.Errorf("user %q not found on Kure Monitor (checked email and username)", ident)
		}
		desiredIDs[u.ID] = true
	}

	team, err := r.client.GetTeam(ctx, teamID)
	if err != nil {
		return fmt.Errorf("get team %d: %w", teamID, err)
	}

	currentIDs := make(map[int64]bool, len(team.Members))
	for _, m := range team.Members {
		currentIDs[m.ID] = true
	}

	for uid := range desiredIDs {
		if !currentIDs[uid] {
			if err := r.client.AddTeamMember(ctx, teamID, uid); err != nil {
				return fmt.Errorf("add member %d to team %d: %w", uid, teamID, err)
			}
		}
	}

	for uid := range currentIDs {
		if !desiredIDs[uid] {
			if err := r.client.RemoveTeamMember(ctx, teamID, uid); err != nil && !client.IsNotFound(err) {
				return fmt.Errorf("remove member %d from team %d: %w", uid, teamID, err)
			}
		}
	}

	return nil
}

func (r *TeamMembershipResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan TeamMembershipResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	var desired []string
	resp.Diagnostics.Append(plan.Members.ElementsAs(ctx, &desired, false)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if err := r.syncMembers(ctx, plan.TeamID.ValueInt64(), desired); err != nil {
		resp.Diagnostics.AddError("Error syncing team members", err.Error())
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *TeamMembershipResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state TeamMembershipResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	team, err := r.client.GetTeam(ctx, state.TeamID.ValueInt64())
	if err != nil {
		if client.IsNotFound(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Error reading team", err.Error())
		return
	}

	// Preserve whether the user configured an email or username for each existing member.
	var prev []string
	if !state.Members.IsNull() && !state.Members.IsUnknown() {
		_ = state.Members.ElementsAs(ctx, &prev, false)
	}
	prevByLower := make(map[string]string, len(prev))
	for _, p := range prev {
		prevByLower[strings.ToLower(strings.TrimSpace(p))] = p
	}

	actual := make([]string, 0, len(team.Members))
	for _, m := range team.Members {
		if m.Email != "" {
			if orig, ok := prevByLower[strings.ToLower(m.Email)]; ok {
				actual = append(actual, orig)
				continue
			}
		}
		if orig, ok := prevByLower[strings.ToLower(m.Username)]; ok {
			actual = append(actual, orig)
			continue
		}
		if m.Email != "" {
			actual = append(actual, m.Email)
		} else {
			actual = append(actual, m.Username)
		}
	}

	membersSet, diags := types.SetValueFrom(ctx, types.StringType, actual)
	resp.Diagnostics.Append(diags...)
	state.Members = membersSet
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *TeamMembershipResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan TeamMembershipResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	var desired []string
	resp.Diagnostics.Append(plan.Members.ElementsAs(ctx, &desired, false)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if err := r.syncMembers(ctx, plan.TeamID.ValueInt64(), desired); err != nil {
		resp.Diagnostics.AddError("Error updating team members", err.Error())
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *TeamMembershipResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state TeamMembershipResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if err := r.syncMembers(ctx, state.TeamID.ValueInt64(), []string{}); err != nil && !client.IsNotFound(err) {
		resp.Diagnostics.AddError("Error clearing team members", err.Error())
	}
}

func (r *TeamMembershipResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	id, err := strconv.ParseInt(req.ID, 10, 64)
	if err != nil {
		resp.Diagnostics.AddError("Invalid Team ID", fmt.Sprintf("Expected numeric team ID, got %q: %s", req.ID, err))
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("team_id"), id)...)
}
