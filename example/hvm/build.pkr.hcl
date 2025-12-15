# Copyright (c) HashiCorp, Inc.
# SPDX-License-Identifier: MPL-2.0

#packer {
#  required_plugins {
#    nightlight = {
#      version = ">=v0.0.1"
#      source  = "github.com/martezr/nightlight-cloud"
#    }
#  }
#}


source "nightlight-cloud-iso" "example" {
  instance_name = "hvminstance"
  description   = "Alpine Linux ISO built with Packer"
  boot_type     = "uefi"
  cpu_sockets   = 2
  cpu_cores     = 8
  memory_mb     = 24576
  secure_boot   = false
  tpm           = false

  network_interface {
    boot_order  = 3
    model       = "e1000"
    bridge_name = "nightlight"
    connected   = true
  }
  storage_volume {
    size_gb      = 100
    boot_order   = 1
    bus_type     = "sata"
    datastore_id = "defaultdatastore"
  }
  cdrom {
    boot_order = 2
    connected  = true
    path       = "/opt/nightlight/volumes/datastore-55mkw8wly2/HVM_Install_24.04.ISO_S5Q83-11031.iso"
  }

  # Boot settings
  boot_wait = "5s"
  boot_command = [
    "e<wait2>",                   # Enter edit mode
    "<down><down><down><wait2>",  # Navigate to the kernel command line
    "<end><wait>",                # Go to the end of the kernel line
    " autoinstall ds=nocloud-net\\;s=http://{{ .HTTPIP }}:{{ .HTTPPort }}/amd64/<wait>",
    "<f10>" # Boot with the changes
  ]
//  http_directory = "http"


  http_bind_address = "10.0.0.52"
  http_interface          = "en0"
  http_directory          = "${path.root}/http"
 // http_template_directory = "${path.root}/http_templates"
  http_port_max           = 8030
  http_port_min           = 8020
}

build {
  sources = [
    "source.nightlight-cloud-iso.example",
  ]
}