terraform {
  required_providers {
    sspi = {
      source  = "registry.terraform.io/vmware/sspi"
      version = "1.0.0"
    }
  }
}

provider "sspi" {
  host                = "https://sspi.corp.local"
  username            = "admin"
  password            = var.sspi_password
  ca_certificate_file = "/path/to/sspi-ca.pem"
}

resource "sspi_vsphere_provider" "vc01" {
  server      = "vc01.corp.local"
  user        = "administrator@vsphere.local"
  password    = var.vc_password
  certificate = var.vc_certificate
}

resource "sspi_installer_bundle_local" "ssp_pkg" {
  file_path = "/tmp/ssp-platform-5.2.0.tar.gz"
}

resource "sspi_platform" "ssp_cluster" {
  provider_id              = sspi_vsphere_provider.vc01.id
  display_name             = "Production-SSP-Cluster"
  ssp_type                 = "ATP"
  form_factor              = "MEDIUM" # real enum: SMALL | MEDIUM | LARGE | EXTRA_LARGE
  worker_count             = 3
  domain                   = "corp.local"
  datacenter_id            = "datacenter-1"
  cluster_id               = "domain-c1"
  content_datastore_id     = "datastore-1"
  network_id               = "dvportgroup-1"
  storage_policy_id        = var.vsan_storage_policy_id
  platform_default_gateway = "10.0.0.1"
  platform_subnet          = "10.0.0.0/24"
  dns_servers              = ["10.0.0.10"]
  ntp_server               = "ntp.corp.local"
  node_ip_pool             = ["172.16.111.50-172.16.111.60"]
  service_ip_pool          = ["172.16.111.70-172.16.111.80"]
  ingress_fqdn             = "ssp-cluster.corp.local"
  kafka_fqdn               = "ssp-cluster-kafka.corp.local"
  ssp_bundle_id            = sspi_installer_bundle_local.ssp_pkg.id
  admin_password           = var.ssp_admin_password
  audit_password           = var.ssp_audit_password
}
