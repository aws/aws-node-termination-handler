// Copyright 2016-2017 Amazon.com, Inc. or its affiliates. All Rights Reserved.
//
// Licensed under the Apache License, Version 2.0 (the "License"). You may
// not use this file except in compliance with the License. A copy of the
// License is located at
//
//     http://aws.amazon.com/apache2.0/
//
// or in the "license" file accompanying this file. This file is distributed
// on an "AS IS" BASIS, WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either
// express or implied. See the License for the specific language governing
// permissions and limitations under the License.

package main

import (
	"testing"

	h "github.com/aws/aws-node-termination-handler/pkg/test"
)

func TestGetRegionFromQueueURL(t *testing.T) {
	tests := map[string]struct {
		queueURL string
		expected string
	}{
		"region known to the SDK":             {"https://sqs.us-east-1.amazonaws.com/0123456789/my-term-queue", "us-east-1"},
		"region not known to the SDK":         {"https://sqs.ap-southeast-6.amazonaws.com/0123456789/my-term-queue", "ap-southeast-6"},
		"other region in the queue name":      {"https://sqs.ap-southeast-7.amazonaws.com/0123456789/nth-us-east-1", "ap-southeast-7"},
		"VPC endpoint":                        {"https://vpce-0a1b-2c3d.sqs.ap-east-2.vpce.amazonaws.com/0123456789/my-term-queue", "ap-east-2"},
		"dual-stack endpoint":                 {"https://sqs.mx-central-1.api.aws/0123456789/my-term-queue", "mx-central-1"},
		"China":                               {"https://sqs.cn-north-1.amazonaws.com.cn/0123456789/nth-us-east-1", "cn-north-1"},
		"China, dual-stack endpoint":          {"https://sqs.cn-north-1.api.amazonwebservices.com.cn/0123456789/nth-us-east-1", "cn-north-1"},
		"legacy endpoint":                     {"https://us-west-2.queue.amazonaws.com/0123456789/my-term-queue", "us-west-2"},
		"host outside AWS":                    {"http://sqs.my-dev-1.svc.cluster.local:4566/queue/us-east-1/000000000000/my-term-queue", "us-east-1"},
		"host that starts like amazonaws.com": {"http://sqs.dev.amazonaws.com.localhost:4566/queue/eu-west-1/000000000000/my-term-queue", "eu-west-1"},
		"host that starts like api.aws":       {"http://sqs.dev.api.aws.test:9324/queue/eu-west-1/000000000000/my-term-queue", "eu-west-1"},
		"AWS domain without a region":         {"http://sqs.dev.amazonaws.com:4566/queue/eu-west-1/000000000000/my-term-queue", "eu-west-1"},
		"FIPS endpoint":                       {"https://sqs-fips.ca-west-1.amazonaws.com/0123456789/nth-us-east-1", "ca-west-1"},
		"explicit port":                       {"https://sqs.ap-southeast-6.amazonaws.com:443/0123456789/my-term-queue", "ap-southeast-6"},
		"uppercase host":                      {"https://SQS.AP-SOUTHEAST-6.AMAZONAWS.COM/0123456789/my-term-queue", "ap-southeast-6"},
		"query string":                        {"https://sqs.ap-southeast-6.amazonaws.com/0123456789/my-term-queue?name=nth-us-east-1", "ap-southeast-6"},
		"user name, known region":             {"https://user@sqs.us-east-1.amazonaws.com/0123456789/my-term-queue", "us-east-1"},
		"user name, new region":               {"https://user@sqs.ap-southeast-6.amazonaws.com/0123456789/my-term-queue", ""},
		"trailing dot, known region":          {"https://sqs.us-east-1.amazonaws.com./0123456789/my-term-queue", "us-east-1"},
		"trailing dot, new region":            {"https://sqs.ap-southeast-6.amazonaws.com./0123456789/my-term-queue", ""},
		"isolated region known to the SDK":    {"https://sqs.us-iso-east-1.c2s.ic.gov/0123456789/my-term-queue", "us-iso-east-1"},
		"no region":                           {"http://localstack.default:4566/000000000000/my-term-queue", ""},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			h.Equals(t, tt.expected, getRegionFromQueueURL(tt.queueURL))
		})
	}
}
