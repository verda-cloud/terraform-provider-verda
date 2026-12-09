// Copyright 2026 Verda Cloud Oy
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package provider

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework-validators/boolvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/datasourcevalidator"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/verda-cloud/verdacloud-sdk-go/pkg/verda"
)

var _ datasource.DataSource = &SubnetDataSource{}
var _ datasource.DataSourceWithConfigValidators = &SubnetDataSource{}
var _ datasource.DataSourceWithValidateConfig = &SubnetDataSource{}

func NewSubnetDataSource() datasource.DataSource {
	return &SubnetDataSource{}
}

type SubnetDataSource struct {
	client *verda.Client
}

type SubnetDataSourceModel struct {
	ID                     types.String `tfsdk:"id"`
	PrivateNetworkID       types.String `tfsdk:"private_network_id"`
	Location               types.String `tfsdk:"location"`
	Name                   types.String `tfsdk:"name"`
	Default                types.Bool   `tfsdk:"default"`
	CIDR                   types.String `tfsdk:"cidr"`
	IsDefault              types.Bool   `tfsdk:"is_default"`
	CreatedAt              types.String `tfsdk:"created_at"`
	UsedIPCount            types.Int64  `tfsdk:"used_ip_count"`
	TotalIPCount           types.Int64  `tfsdk:"total_ip_count"`
	DefaultRouteInstanceID types.String `tfsdk:"default_route_instance_id"`
}

func (d *SubnetDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_subnet"
}

func (d *SubnetDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Looks up a subnet of a Verda private network by ID, by name, or as the private network's default " +
			"subnet in a location. Set exactly one of `id`, `name` or `default` (`default` also needs `location`). " +
			"`private_network_id` is required with `name` and `default`; with `id` it is optional, and the provider " +
			"searches the project's private networks for the subnet when it is left out.",

		Attributes: map[string]schema.Attribute{
			"private_network_id": schema.StringAttribute{
				Optional: true,
				Computed: true,
				MarkdownDescription: "ID of the private network to search. Required with `name` and `default`. " +
					"With `id` it can be left out: the provider then finds the subnet's private network and sets this attribute.",
			},
			"id": schema.StringAttribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "Subnet identifier (`sn_…`) to look up. Set from the result for other lookups.",
			},
			"name": schema.StringAttribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "Name of the subnet to look up. Set from the result for other lookups.",
			},
			"location": schema.StringAttribute{
				Optional: true,
				Computed: true,
				MarkdownDescription: "Location code, e.g. `FIN-03`. Required with `default`; " +
					"with `id` or `name` it narrows the search.",
			},
			"default": schema.BoolAttribute{
				Optional:            true,
				MarkdownDescription: "Set to `true` to look up the private network's default subnet in `location`",
				Validators: []validator.Bool{
					boolvalidator.AlsoRequires(path.MatchRoot("location")),
				},
			},
			"cidr": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "IPv4 range of the subnet",
			},
			"is_default": schema.BoolAttribute{
				Computed:            true,
				MarkdownDescription: "Whether this is the private network's default subnet in its location",
			},
			"created_at": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Creation timestamp",
			},
			"used_ip_count": schema.Int64Attribute{
				Computed:            true,
				MarkdownDescription: "Number of addresses in use",
			},
			"total_ip_count": schema.Int64Attribute{
				Computed:            true,
				MarkdownDescription: "Number of usable addresses",
			},
			"default_route_instance_id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "ID of the instance the subnet's default route (`0.0.0.0/0`) points at, if any",
			},
		},
	}
}

func (d *SubnetDataSource) ConfigValidators(ctx context.Context) []datasource.ConfigValidator {
	return []datasource.ConfigValidator{
		datasourcevalidator.ExactlyOneOf(
			path.MatchRoot("id"),
			path.MatchRoot("name"),
			path.MatchRoot("default"),
		),
	}
}

func (d *SubnetDataSource) ValidateConfig(ctx context.Context, req datasource.ValidateConfigRequest, resp *datasource.ValidateConfigResponse) {
	var data SubnetDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}
	// Unknown values are checked once they are known.
	byNameOrDefault := !data.Name.IsNull() || !data.Default.IsNull()
	if data.PrivateNetworkID.IsNull() && byNameOrDefault {
		resp.Diagnostics.AddAttributeError(path.Root("private_network_id"), "Missing private_network_id",
			"private_network_id is required to look up a subnet by name or as the default subnet. "+
				"Only a lookup by id can leave it out.")
	}
}

func (d *SubnetDataSource) Configure(ctx context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}

	client, ok := req.ProviderData.(*verda.Client)
	if !ok {
		resp.Diagnostics.AddError(
			"Unexpected Data Source Configure Type",
			fmt.Sprintf("Expected *verda.Client, got: %T. Please report this issue to the provider developers.", req.ProviderData),
		)
		return
	}

	d.client = client
}

func (d *SubnetDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data SubnetDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if !data.Default.IsNull() && !data.Default.ValueBool() {
		resp.Diagnostics.AddAttributeError(path.Root("default"), "Invalid default",
			"default can only be set to true; to look up another subnet, set id or name instead")
		return
	}

	privateNetworkID := data.PrivateNetworkID.ValueString()
	location := data.Location.ValueString()

	var subnet *verda.Subnet
	var err error
	if !data.ID.IsNull() {
		if privateNetworkID == "" {
			privateNetworkID, subnet, err = findSubnetByID(ctx, d.client.PrivateNetworks, data.ID.ValueString())
		} else {
			subnet, err = d.client.PrivateNetworks.GetSubnetByID(ctx, privateNetworkID, data.ID.ValueString())
		}
		if err == nil && location != "" && subnet.Location.Code != location {
			err = fmt.Errorf("subnet %s is in %s, not %s", subnet.ID, subnet.Location.Code, location)
		}
	} else {
		var subnets []verda.Subnet
		subnets, err = d.client.PrivateNetworks.GetSubnets(ctx, privateNetworkID)
		if err == nil {
			subnet, err = findSubnet(subnets, data.Name.ValueString(), location)
		}
	}
	if err != nil {
		resp.Diagnostics.AddError("Unable to find private network subnet", err.Error())
		return
	}

	data.ID = types.StringValue(subnet.ID)
	data.PrivateNetworkID = types.StringValue(privateNetworkID)
	data.Location = types.StringValue(subnet.Location.Code)
	data.Name = types.StringValue(subnet.Name)
	data.CIDR = types.StringValue(subnet.CIDR)
	data.IsDefault = types.BoolValue(subnet.IsDefault)
	data.CreatedAt = types.StringValue(formatTimestamp(subnet.CreatedAt))
	data.UsedIPCount = types.Int64Value(int64(subnet.UsedIPCount))
	data.TotalIPCount = types.Int64Value(int64(subnet.TotalIPCount))
	data.DefaultRouteInstanceID = types.StringNull()
	if subnet.DefaultRouteInstance != nil {
		data.DefaultRouteInstanceID = types.StringValue(subnet.DefaultRouteInstance.ID)
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

// subnetLister is the part of the private network API that findSubnetByID needs.
type subnetLister interface {
	Get(ctx context.Context) ([]verda.PrivateNetwork, error)
	GetSubnets(ctx context.Context, networkID string) ([]verda.Subnet, error)
}

// findSubnetByID finds a subnet by ID in any of the project's private networks and returns
// the ID of the private network it belongs to. The API only serves subnets under their
// private network, so this lists the networks and searches their subnets.
func findSubnetByID(ctx context.Context, api subnetLister, subnetID string) (string, *verda.Subnet, error) {
	networks, err := api.Get(ctx)
	if err != nil {
		return "", nil, fmt.Errorf("listing private networks: %w", err)
	}
	for _, network := range networks {
		subnets, err := api.GetSubnets(ctx, network.ID)
		if err != nil {
			return "", nil, fmt.Errorf("listing subnets of private network %s: %w", network.ID, err)
		}
		for i := range subnets {
			if subnets[i].ID == subnetID {
				return network.ID, &subnets[i], nil
			}
		}
	}
	return "", nil, fmt.Errorf("no subnet %s in any private network of the project", subnetID)
}
