// Copyright (c) HashiCorp, Inc.
// SPDX-License-Identifier: MPL-2.0

package nightlight

import "github.com/martezr/nightlight-client-go"

// packersdk.Artifact implementation
type Artifact struct {
	builderID        string
	nightlightClient *nightlight.Client
	// StateData should store data such as GeneratedData
	// to be shared with post-processors
	StateData map[string]interface{}
}

func (a *Artifact) BuilderId() string {
	return a.builderID
}

func (a *Artifact) Files() []string {
	return []string{}
}

func (a *Artifact) Id() string {
	return ""
}

func (a *Artifact) String() string {
	return ""
}

func (a *Artifact) State(name string) interface{} {
	return a.StateData[name]
}

func (a *Artifact) Destroy() error {
	a.nightlightClient.DeleteInstance("")
	return nil
}
