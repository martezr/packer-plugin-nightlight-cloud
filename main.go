// Copyright (c) HashiCorp, Inc.
// SPDX-License-Identifier: MPL-2.0

package main

import (
	"fmt"
	"os"

	nightlightiso "github.com/martezr/packer-plugin-nightlight-cloud/builder/nightlight/iso"
	nightlightDatastoreSource "github.com/martezr/packer-plugin-nightlight-cloud/datasource/datastore"
	nightlightVersion "github.com/martezr/packer-plugin-nightlight-cloud/version"

	"github.com/hashicorp/packer-plugin-sdk/plugin"
)

func main() {
	pps := plugin.NewSet()
	pps.RegisterBuilder("iso", new(nightlightiso.Builder))
	pps.RegisterDatasource("datastore", new(nightlightDatastoreSource.Datasource))
	//pps.RegisterProvisioner("my-provisioner", new(scaffoldingProv.Provisioner))
	//pps.RegisterPostProcessor("my-post-processor", new(scaffoldingPP.PostProcessor))
	//pps.RegisterDatasource("my-datasource", new(scaffoldingData.Datasource))
	pps.SetVersion(nightlightVersion.PluginVersion)
	err := pps.Run()
	if err != nil {
		fmt.Fprintln(os.Stderr, err.Error())
		os.Exit(1)
	}
}
