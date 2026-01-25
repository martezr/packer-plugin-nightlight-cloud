//go:generate packer-sdc struct-markdown
//go:generate packer-sdc mapstructure-to-hcl2 -type DatasourceOutput,Config
package datastore

import (
	"fmt"

	"github.com/hashicorp/hcl/v2/hcldec"
	"github.com/hashicorp/packer-plugin-sdk/common"
	"github.com/hashicorp/packer-plugin-sdk/hcl2helper"
	"github.com/hashicorp/packer-plugin-sdk/template/config"
	"github.com/martezr/nightlight-client-go"
	"github.com/zclconf/go-cty/cty"
)

type Config struct {
	common.PackerConfig `mapstructure:",squash"`
	URL                 string `mapstructure:"url"`
	Name                string `mapstructure:"name"`
}

type Datasource struct {
	config Config
}

type DatasourceOutput struct {
	Name      string `mapstructure:"name"`
	Type      string `mapstructure:"type"`
	ID        string `mapstructure:"id"`
	Path      string `mapstructure:"path"`
	LocalPath string `mapstructure:"local_path"`
}

func (d *Datasource) ConfigSpec() hcldec.ObjectSpec {
	return d.config.FlatMapstructure().HCL2Spec()
}

func (d *Datasource) Configure(raws ...interface{}) error {
	err := config.Decode(&d.config, nil, raws...)
	if err != nil {
		return err
	}
	return nil
}

func (d *Datasource) OutputSpec() hcldec.ObjectSpec {
	return (&DatasourceOutput{}).FlatMapstructure().HCL2Spec()
}

func (d *Datasource) Execute() (cty.Value, error) {
	client, err := nightlight.NewClient(&d.config.URL)
	if err != nil {
		return cty.NilVal, err
	}

	datastore, err := client.FindDatastoreByName(d.config.Name)
	if err != nil {
		return cty.NilVal, err
	}

	fmt.Println("Found datastore:", datastore.ID)

	//	output := DatasourceOutput{
	//		Name:      datastore.Name,
	//		ID:        datastore.ID,
	//		Type:      datastore.DatastoreType,
	//		Path:      datastore.Path,
	//		LocalPath: datastore.LocalPath,
	//	}

	output := DatasourceOutput{
		Name:      datastore.Name,
		ID:        datastore.ID,
		Type:      datastore.DatastoreType,
		Path:      datastore.Path,
		LocalPath: datastore.LocalPath,
	}

	return hcl2helper.HCL2ValueFromConfig(output, d.OutputSpec()), nil
}
