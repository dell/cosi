// Copyright © 2026 Dell Inc. or its subsidiaries. All Rights Reserved.
//
// This software contains the intellectual property of Dell Inc.
// or is licensed to Dell Inc. from third parties. Use of this software
// and the intellectual property contained therein is expressly limited to the
// terms and conditions of the License Agreement under which it is provided by or
// on behalf of Dell Inc. or its subsidiaries.

package steps

import (
	"testing"

	"github.com/dell/goobjectscale/pkg/client/model"
)

func TestIsBucketReady(t *testing.T) {
	tests := map[string]struct {
		bucket *model.Bucket
		want   bool
	}{
		"nil bucket": {
			want: false,
		},
		"bucket without ID": {
			bucket: &model.Bucket{Name: "bucket"},
			want:   false,
		},
		"bucket with ID": {
			bucket: &model.Bucket{Name: "bucket", ID: "cosi-bucket"},
			want:   true,
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			if got := isBucketReady(tt.bucket); got != tt.want {
				t.Errorf("isBucketReady() = %v, want %v", got, tt.want)
			}
		})
	}
}
