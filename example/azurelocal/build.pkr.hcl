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

data "nightlight-cloud-datastore" "example" {
  url = "http://10.0.0.237"
  name = "nfsdatastore"
}


source "nightlight-cloud-iso" "example" {
  url = "http://10.0.0.237"
  instance_name = "azlocal"
  description   = "Alpine Linux ISO built with Packer"
  boot_type     = "uefi"
  cpu_sockets   = 2
  cpu_cores     = 8
  memory_mb     = 65536
  secure_boot   = true
  tpm           = true
  win_autoattend = file("autoattend.xml")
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
    path       = "${data.nightlight-cloud-datastore.example.local_path}/AzureLocal24H2.26100.1742.LCM.12.2509.0.3051.x64.en-us.iso"
  }
  boot_wait              = "7s"
  boot_keygroup_interval = "500ms"
  boot_command = [
    "t<wait><wait30>",
 //   "<tab><tab><tab><tab><enter><wait5>",
 //   "<enter>",
 //   "<tab><space><enter><wait10>",
 //   "<tab><tab><tab><tab><enter><wait10>",
 //   "<enter><wait10>", // Select disk
 //   "<enter>" // Start installation
  ]
}

build {
  sources = [
    "source.nightlight-cloud-iso.example",
  ]
}