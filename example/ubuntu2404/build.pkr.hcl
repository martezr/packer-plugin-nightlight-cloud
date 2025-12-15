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
  instance_name = "azlocal"
  description   = "Alpine Linux ISO built with Packer"
  boot_type     = "uefi"
  cpu_sockets   = 2
  cpu_cores     = 8
  memory_mb     = 24576
  secure_boot   = true
  tpm           = true
//  win_autoattend = file("autoattend.xml")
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
    path       = "/opt/nightlight/volumes/datastore-xdguot76cr/AzureLocal24H2.26100.1742.LCM.12.2509.0.3051.x64.en-us.iso"
  }
  http_interface          = "en0"
  http_directory          = "${path.root}/http"
 // http_template_directory = "${path.root}/http_templates"
  http_port_max           = 8030
  http_port_min           = 8020

  boot_command = [
        "<esc /><wait /><esc /><wait />",
        "<f6 /><wait /><esc /><wait />",
        "<bs /><bs /><bs /><bs /><bs />",
        "autoinstall ds=nocloud-net;s=http://{{ .HTTPIP }}:{{ .HTTPPort }}/ ",
        "--- <enter />"
  ]
      boot_wait = "15s"

}

build {
  sources = [
    "source.nightlight-cloud-iso.example",
  ]
}