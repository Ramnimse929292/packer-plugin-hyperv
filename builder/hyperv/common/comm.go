package common

import (
	"github.com/hashicorp/packer-plugin-sdk/multistep"
)

// CommHost returns a function that returns the host for the communicator.
func CommHost(host string) func(multistep.StateBag) (string, error) {
	return func(state multistep.StateBag) (string, error) {
		if host != "" {
			return host, nil
		}

		// Try to get the IP address from state
		ipAddress, ok := state.GetOk("ip_address")
		if ok {
			return ipAddress.(string), nil
		}

		// Try to get it from the driver
		driver := state.Get("driver").(Driver)
		vmName := state.Get("vm_name").(string)
		return driver.GetVMIPAddress(vmName)
	}
}
