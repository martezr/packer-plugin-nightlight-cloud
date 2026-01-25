// Copyright (c) HashiCorp, Inc.
// SPDX-License-Identifier: MPL-2.0

package iso

import (
	"context"
	"fmt"

	"github.com/hashicorp/packer-plugin-sdk/multistep"
	packersdk "github.com/hashicorp/packer-plugin-sdk/packer"
	"github.com/martezr/nightlight-client-go"
)

// This is a definition of a builder step and should implement multistep.Step
type StepCreateInstance struct {
	builder *Builder
}

// Run should execute the purpose of this step
func (s *StepCreateInstance) Run(_ context.Context, state multistep.StateBag) multistep.StepAction {
	ui := state.Get("ui").(packersdk.Ui)

	ui.Say("Creating Nightlight instance...")

	host := s.builder.config.URL
	client, err := nightlight.NewClient(&host)
	if err != nil {
		ui.Error(fmt.Sprintf("Error creating Nightlight client: %s", err))
		state.Put("error", err)
		return multistep.ActionHalt
	}
	state.Put("client", client)
	instance := nightlight.Instance{
		Name:          s.builder.config.InstanceName,
		Description:   s.builder.config.Description,
		BootType:      s.builder.config.BootType,
		SecureBoot:    s.builder.config.SecureBoot,
		TPM:           s.builder.config.TPM,
		CPUSockets:    s.builder.config.CPUSockets,
		CPUCores:      s.builder.config.CPUCores,
		MemoryMB:      s.builder.config.MemoryMB,
		WinAutoattend: s.builder.config.WinAutoattend,
		DatastoreId:   "defaultdatastore",
	}

	if s.builder.config.NetworkInterfaces != nil {
		instance.Devices.NetworkInterfaces = []nightlight.NetworkInterface{}
		for _, net := range s.builder.config.NetworkInterfaces {
			instance.Devices.NetworkInterfaces = append(instance.Devices.NetworkInterfaces, nightlight.NetworkInterface{
				BootOrder:  int(net.BootOrder),
				Model:      net.Model,
				BridgeName: net.BridgeName,
				Connected:  net.Connected,
			})
		}
	}

	if s.builder.config.StorageVolumes != nil {
		instance.Devices.StorageDisks = []nightlight.StorageDisk{}
		for _, vol := range s.builder.config.StorageVolumes {
			instance.Devices.StorageDisks = append(instance.Devices.StorageDisks, nightlight.StorageDisk{
				SizeGB:      int(vol.SizeGB),
				BootOrder:   int(vol.BootOrder),
				BusType:     vol.BusType,
				DatastoreId: vol.DatastoreId,
			})
		}
	}

	if s.builder.config.CDROMs != nil {
		instance.Devices.CDROMs = []nightlight.CDROM{}
		for _, cdrom := range s.builder.config.CDROMs {
			instance.Devices.CDROMs = append(instance.Devices.CDROMs, nightlight.CDROM{
				BootOrder: int(cdrom.BootOrder),
				Connected: cdrom.Connected,
				Path:      cdrom.Path,
			})
		}
	}

	outInstance, err := client.CreateInstance(instance)

	if err != nil {
		ui.Error(fmt.Sprintf("Error creating Nightlight instance: %s", err))
		state.Put("error", err)
		return multistep.ActionHalt
	}

	state.Put("instance", outInstance.ID)
	state.Put("instance_id", outInstance.ID)

	ui.Sayf("Instance ID: (%s)", outInstance.ID)

	// Determines that should continue to the next step
	return multistep.ActionContinue
}

// Cleanup can be used to clean up any artifact created by the step.
// A step's clean up always run at the end of a build, regardless of whether provisioning succeeds or fails.
func (s *StepCreateInstance) Cleanup(_ multistep.StateBag) {
	// Nothing to clean
}
