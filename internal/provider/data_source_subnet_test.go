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
	"errors"
	"strings"
	"testing"

	"github.com/verda-cloud/verdacloud-sdk-go/pkg/verda"
)

type fakeSubnetLister struct {
	networks    []verda.PrivateNetwork
	subnets     map[string][]verda.Subnet
	listErr     error
	subnetsErr  error
	subnetCalls []string
}

func (f *fakeSubnetLister) Get(context.Context) ([]verda.PrivateNetwork, error) {
	return f.networks, f.listErr
}

func (f *fakeSubnetLister) GetSubnets(_ context.Context, networkID string) ([]verda.Subnet, error) {
	f.subnetCalls = append(f.subnetCalls, networkID)
	return f.subnets[networkID], f.subnetsErr
}

func TestFindSubnetByID(t *testing.T) {
	newFake := func() *fakeSubnetLister {
		return &fakeSubnetLister{
			networks: []verda.PrivateNetwork{{ID: "pn_a"}, {ID: "pn_b"}, {ID: "pn_c"}},
			subnets: map[string][]verda.Subnet{
				"pn_a": {{ID: "sn_1", Location: verda.Location{Code: "FIN-03"}}},
				"pn_b": {
					{ID: "sn_2", Location: verda.Location{Code: "FIN-03"}},
					{ID: "sn_3", Name: "app", CIDR: "10.10.0.0/24", Location: verda.Location{Code: "FIN-03"}},
				},
				"pn_c": {{ID: "sn_4", Location: verda.Location{Code: "FIN-03"}}},
			},
		}
	}

	t.Run("finds the subnet and its private network", func(t *testing.T) {
		f := newFake()
		networkID, subnet, err := findSubnetByID(context.Background(), f, "sn_3")
		if err != nil {
			t.Fatalf("err = %v", err)
		}
		if networkID != "pn_b" || subnet.ID != "sn_3" || subnet.Name != "app" || subnet.Location.Code != "FIN-03" {
			t.Fatalf("got network %q, subnet %+v", networkID, subnet)
		}
		if got := strings.Join(f.subnetCalls, ","); got != "pn_a,pn_b" {
			t.Fatalf("searched %q, want to stop after pn_b", got)
		}
	})

	t.Run("unknown subnet", func(t *testing.T) {
		_, _, err := findSubnetByID(context.Background(), newFake(), "sn_9")
		if err == nil || !strings.Contains(err.Error(), "no subnet sn_9") {
			t.Fatalf("err = %v", err)
		}
	})

	t.Run("no private networks", func(t *testing.T) {
		_, _, err := findSubnetByID(context.Background(), &fakeSubnetLister{}, "sn_1")
		if err == nil {
			t.Fatal("expected an error")
		}
	})

	t.Run("listing networks fails", func(t *testing.T) {
		want := &verda.APIError{StatusCode: 500}
		f := newFake()
		f.listErr = want
		_, _, err := findSubnetByID(context.Background(), f, "sn_1")
		if !errors.Is(err, want) {
			t.Fatalf("err = %v", err)
		}
	})

	t.Run("listing subnets fails", func(t *testing.T) {
		want := &verda.APIError{StatusCode: 403}
		f := newFake()
		f.subnetsErr = want
		_, _, err := findSubnetByID(context.Background(), f, "sn_1")
		if !errors.Is(err, want) || !strings.Contains(err.Error(), "pn_a") {
			t.Fatalf("err = %v", err)
		}
	})
}
