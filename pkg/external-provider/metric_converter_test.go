/*
Copyright 2026 The Kubernetes Authors.
Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at
    http://www.apache.org/licenses/LICENSE-2.0
Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package provider

import (
	"math"
	"testing"

	"github.com/prometheus/common/model"
	"github.com/stretchr/testify/require"

	"k8s.io/apimachinery/pkg/api/resource"

	"sigs.k8s.io/custom-metrics-apiserver/pkg/provider"

	prom "sigs.k8s.io/prometheus-adapter/pkg/client"
)

func TestConvertValues(t *testing.T) {
	info := provider.ExternalMetricInfo{Metric: "queue_ratio"}

	tests := []struct {
		name  string
		value model.SampleValue
		want  resource.Quantity
	}{
		{name: "regular value", value: 1.5, want: resource.MustParse("1500m")},
		{name: "NaN value", value: model.SampleValue(math.NaN()), want: resource.MustParse("0")},
	}

	for _, tc := range tests {
		t.Run(tc.name+" in vector", func(t *testing.T) {
			vector := model.Vector{&model.Sample{
				Metric: model.Metric{"queue": "a"},
				Value:  tc.value,
			}}
			res, err := NewMetricConverter().Convert(info, prom.QueryResult{Type: model.ValVector, Vector: &vector})
			require.NoError(t, err)
			require.Len(t, res.Items, 1)
			require.Zero(t, tc.want.Cmp(res.Items[0].Value), "got %s, want %s", res.Items[0].Value.String(), tc.want.String())
		})

		t.Run(tc.name+" in scalar", func(t *testing.T) {
			scalar := &model.Scalar{Value: tc.value}
			res, err := NewMetricConverter().Convert(info, prom.QueryResult{Type: model.ValScalar, Scalar: scalar})
			require.NoError(t, err)
			require.Len(t, res.Items, 1)
			require.Zero(t, tc.want.Cmp(res.Items[0].Value), "got %s, want %s", res.Items[0].Value.String(), tc.want.String())
		})
	}
}
