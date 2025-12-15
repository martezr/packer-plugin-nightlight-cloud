package iso

import (
	"context"

	"github.com/hashicorp/hcl/v2/hcldec"
	"github.com/hashicorp/packer-plugin-sdk/multistep"
	"github.com/hashicorp/packer-plugin-sdk/multistep/commonsteps"
	"github.com/hashicorp/packer-plugin-sdk/packer"
	"github.com/hashicorp/packer-plugin-sdk/template/config"
	nightlightcommon "github.com/martezr/packer-plugin-nightlight-cloud/builder/nightlight/common"
)

const BuilderId = "nightlight-iso.builder"

type Builder struct {
	config Config
	runner multistep.Runner
}

func (b *Builder) ConfigSpec() hcldec.ObjectSpec { return b.config.FlatMapstructure().HCL2Spec() }

func (b *Builder) Prepare(raws ...interface{}) (generatedVars []string, warnings []string, err error) {
	err = config.Decode(&b.config, &config.DecodeOpts{
		PluginType:  "packer.builder.scaffolding",
		Interpolate: true,
	}, raws...)
	if err != nil {
		return nil, nil, err
	}
	// Return the placeholder for the generated data that will become available to provisioners and post-processors.
	// If the builder doesn't generate any data, just return an empty slice of string: []string{}
	buildGeneratedData := []string{"GeneratedMockData"}
	return buildGeneratedData, nil, nil
}

func (b *Builder) Run(ctx context.Context, ui packer.Ui, hook packer.Hook) (packer.Artifact, error) {
	state := new(multistep.BasicStateBag)
	state.Put("debug", b.config.PackerDebug)
	state.Put("hook", hook)
	state.Put("ui", ui)

	steps := []multistep.Step{}

	// Set the address for the HTTP server based on the configuration
	// provided by the user.
	if addrs := b.config.HTTPConfig.HTTPAddress; addrs != "" && addrs != DefaultHttpBindAddress {
		// Validate and use the specified HTTPAddress.
		err := ValidateHTTPAddress(addrs)
		if err != nil {
			ui.Errorf("error validating IP address for HTTP server: %s", err)
			return nil, err
		}
		state.Put("http_bind_address", addrs)
	} else if intf := b.config.HTTPConfig.HTTPInterface; intf != "" {
		// Use the specified HTTPInterface.
		state.Put("http_interface", intf)
	}

	steps = append(steps,
		&StepCreateInstance{
			builder: b,
		},
		new(commonsteps.StepProvision),
	)

	steps = append(steps,
		commonsteps.HTTPServerFromHTTPConfig(&b.config.HTTPConfig),
		&StepBootCommand{
			Config: &b.config.BootConfig,
			Ctx:    b.config.Ctx,
		},
	)

	steps = append(steps,
		new(commonsteps.StepProvision),
	)

	// Set the value of the generated data that will become available to provisioners.
	// To share the data with post-processors, use the StateData in the artifact.
	state.Put("generated_data", map[string]interface{}{
		"GeneratedMockData": "mock-build-data",
	})

	// Run!
	b.runner = commonsteps.NewRunner(steps, b.config.PackerConfig, ui)
	b.runner.Run(ctx, state)

	// If there was an error, return that
	if err, ok := state.GetOk("error"); ok {
		return nil, err.(error)
	}

	artifact := &nightlightcommon.Artifact{
		// Add the builder generated data to the artifact StateData so that post-processors
		// can access them.
		StateData: map[string]interface{}{"generated_data": state.Get("generated_data")},
	}
	return artifact, nil
}
