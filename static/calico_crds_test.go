// SPDX-FileCopyrightText: 2026 k0s authors
// SPDX-License-Identifier: Apache-2.0

package static

import (
	"io/fs"
	"path"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"sigs.k8s.io/yaml"
)

// The CRDs written to calico_init must carry the schema of the Calico release
// the cluster runs; an older schema prunes these fields on every controller
// start until something re-applies the newer CRDs.
func TestCalicoCRDsCarryRunningCalicoSchema(t *testing.T) {
	for _, tc := range []struct {
		crd   string
		field []string
	}{
		{"ipamblocks", []string{"spec", "attributes", "[]", "releasedAt"}},
		{"ipamconfigs", []string{"spec", "ipCooldownSeconds"}},
		{"felixconfigurations", []string{"spec", "ipv6ServiceFallthroughMasqCIDR"}},
		{"felixconfigurations", []string{"spec", "localSubnetL2Reachability"}},
		{"ippools", []string{"status", "conditions"}},
		{"tiers", []string{"status", "conditions"}},
		{"kubecontrollersconfigurations", []string{"spec", "controllers", "migration"}},
	} {
		t.Run(tc.crd+"/"+strings.Join(tc.field, "."), func(t *testing.T) {
			raw, err := fs.ReadFile(CalicoManifests, path.Join("CustomResourceDefinition", tc.crd+".crd.projectcalico.org.yaml"))
			require.NoError(t, err)
			var crd struct {
				Spec struct {
					Versions []struct {
						Schema struct {
							OpenAPIV3Schema map[string]any `json:"openAPIV3Schema"`
						} `json:"schema"`
					} `json:"versions"`
				} `json:"spec"`
			}
			require.NoError(t, yaml.Unmarshal(raw, &crd))
			require.NotEmpty(t, crd.Spec.Versions)
			node := crd.Spec.Versions[0].Schema.OpenAPIV3Schema
			for _, segment := range tc.field {
				if segment == "[]" {
					items, ok := node["items"].(map[string]any)
					require.True(t, ok, "no items schema at %s", segment)
					node = items
					continue
				}
				props, ok := node["properties"].(map[string]any)
				require.True(t, ok, "no properties before %s", segment)
				next, ok := props[segment].(map[string]any)
				if !assert.True(t, ok, "%s missing", segment) {
					return
				}
				node = next
			}
		})
	}
}
