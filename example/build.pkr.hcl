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
  instance_name = "packer-alpine-iso"
  description   = "Alpine Linux ISO built with Packer"
  cpu_sockets   = 1
  cpu_cores     = 2
  memory_mb     = 1024
#  network_interface {
#    network_id = "default-network"
#    type       = "virtio"
#  }
#  storage_volume {
#    size_gb      = 10
#    storage_type = "thin"
#    datastore_id = "defaultdatastore"
#  }
  cdrom {
    boot_order = 2
    connected  = true
    path       = "${data.nightlight-cloud-datastore.example.local_path}/alpine-virt-3.22.1-x86_64.iso"
  }

  storage_volume {
    size_gb      = 10
    boot_order   = 1
    bus_type     = "virtio"
    datastore_id = "defaultdatastore"
  }

  boot_wait = "30s"
  boot_keygroup_interval = "500ms"
  boot_command = [
    "root<enter><wait>",
    "setup-alpine<enter><wait>", // Start Alpine Linux installation
    "us<enter><wait>",           // Enter keyboard
    "us<enter><wait5>",          // Enter keyboard variant
    "alpinetemp<enter><wait>", // Enter virtual machine hostname
    "eth0<enter><wait>",
    "dhcp<enter><wait>",
    "n<enter><wait5>",
    "password123<enter><wait>", // Enter Password
    "password123<enter><wait>", // Confirm Password
    "<enter><wait>",            // Timezone - Lowercase doesn't register properly
    "none<enter><wait5>",        // Proxy
    "r<enter><wait5>",           // APK Mirror
    "no<enter><wait>",          // Create user
    "openssh<enter><wait5>",     // SSH Server
    "yes<enter><wait>",         // Allow root login
    "none<enter><wait>",        // SSH Key
    "vda<enter><wait>",         // Install DISK
    "sys<enter><wait10>",         // Install DISK
    "y<enter><wait30>",           // Wipe Disk
    # "mount /dev/vda3 /mnt<enter>",
    # "chroot /mnt<enter>",
    # "sed -i -e 's/#//g' /etc/apk/repositories<enter>",
    # "apk update<enter>",
    # "apk -U add qemu-guest-agent && rc-service qemu-guest-agent start<enter>",
    # "rc-update add qemu-guest-agent default<enter>",
    # "exit<enter>",
    # "umount /mnt<enter>",
    "reboot<enter>" // Reboot System
  ]
  network_interface {
    boot_order  = 3
    model       = "e1000"
    bridge_name = "nightlight"
    connected   = true
  }

}

build {
  sources = [
    "source.nightlight-cloud-iso.example",
  ]
}