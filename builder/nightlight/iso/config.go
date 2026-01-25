//go:generate packer-sdc struct-markdown
//go:generate packer-sdc mapstructure-to-hcl2 -type Config,NetworkInterface,StorageVolume,CDROM

package iso

import (
	"time"

	packerCommon "github.com/hashicorp/packer-plugin-sdk/common"
	"github.com/hashicorp/packer-plugin-sdk/communicator"
	"github.com/hashicorp/packer-plugin-sdk/multistep/commonsteps"
	packersdk "github.com/hashicorp/packer-plugin-sdk/packer"
	"github.com/hashicorp/packer-plugin-sdk/template/config"
	"github.com/hashicorp/packer-plugin-sdk/template/interpolate"
)

type Config struct {
	packerCommon.PackerConfig `mapstructure:",squash"`
	commonsteps.HTTPConfig    `mapstructure:",squash"`
	//bootcommand.BootConfig    `mapstructure:",squash"`
	BootConfig BootConfig          `mapstructure:",squash"`
	Comm       communicator.Config `mapstructure:",squash"`
	URL        string              `mapstructure:"url"`

	// Amount of time to wait for VM's IP, similar to 'ssh_timeout'.
	// Defaults to 30m (30 minutes). See the Golang
	// [ParseDuration](https://golang.org/pkg/time/#ParseDuration) documentation
	// for full details.
	IPWaitTimeout         time.Duration `mapstructure:"ip_wait_timeout"`
	HTTPTemplateDirectory string        `mapstructure:"http_template_directory"`
	// Whether to convert the instance to a virtual image
	ConvertToTemplate bool `mapstructure:"convert_to_template"`
	// The name of the instance to provision.
	InstanceName string `mapstructure:"instance_name" required:"true"`
	// The name of the virtual image to create.
	TemplateName string `mapstructure:"template_name"`
	// The description of the instance to provision.
	Description       string              `mapstructure:"description"`
	BootType          string              `mapstructure:"boot_type" required:"true"`
	CPUSockets        int                 `mapstructure:"cpu_sockets" required:"true"`
	CPUCores          int                 `mapstructure:"cpu_cores" required:"true"`
	MemoryMB          int                 `mapstructure:"memory_mb" required:"true"`
	SecureBoot        bool                `mapstructure:"secure_boot"`
	TPM               bool                `mapstructure:"tpm"`
	DatastoreID       string              `mapstructure:"datastore_id" required:"true"`
	WinAutoattend     string              `mapstructure:"win_autoattend"`
	CDROMs            []CDROM             `mapstructure:"cdrom"`
	NetworkInterfaces []NetworkInterface  `mapstructure:"network_interface" required:"true"`
	StorageVolumes    []StorageVolume     `mapstructure:"storage_volume" required:"true"`
	Ctx               interpolate.Context `mapstructure-to-hcl2:",skip"`
}

type CDROM struct {
	// The boot order of the CDROM device.
	BootOrder int64 `mapstructure:"boot_order"`
	// Whether the CDROM is connected.
	Connected bool `mapstructure:"connected"`
	// The path to the ISO file.
	Path string `mapstructure:"path"`
}

type NetworkInterface struct {
	// The boot order of the network interface.
	BootOrder int64 `mapstructure:"boot_order"`
	// Whether the network interface is connected.
	Connected bool `mapstructure:"connected"`
	// The model of the network interface.
	Model string `mapstructure:"model"`
	// The bridge name of the network interface.
	BridgeName string `mapstructure:"bridge_name"`
}

type StorageVolume struct {
	// The size of the storage volume in GB.
	SizeGB int64 `mapstructure:"size_gb"`
	// The boot order of the storage volume.
	BootOrder int64 `mapstructure:"boot_order"`
	// The bus type of the storage volume.
	BusType string `mapstructure:"bus_type"`
	// The datastore ID where the storage volume will be created.
	DatastoreId string `mapstructure:"datastore_id"`
}

func (c *Config) Prepare(raws ...interface{}) (generatedVars []string, warnings []string, err error) {
	err = config.Decode(c, &config.DecodeOpts{
		PluginType:         "nightlight",
		Interpolate:        true,
		InterpolateContext: &c.Ctx,
		InterpolateFilter:  &interpolate.RenderFilter{},
	}, raws...)
	if err != nil {
		return nil, nil, err
	}

	var errs *packersdk.MultiError

	errs = packersdk.MultiErrorAppend(errs, c.Comm.Prepare(&c.Ctx)...)
	//errs = packersdk.MultiErrorAppend(errs, c.BootConfig.Prepare(&c.Ctx)...)
	//errs = packersdk.MultiErrorAppend(errs, c.HTTPConfig.Prepare(&c.Ctx)...)
	//errs = packersdk.MultiErrorAppend(errs, c.ConnectConfiguration.Prepare()...)

	if errs != nil && len(errs.Errors) > 0 {
		return nil, warnings, errs
	}
	return nil, warnings, nil
}
