# Terraform Provider for VMware Security Services Platform Installer

[![Latest Release](https://img.shields.io/github/v/tag/vmware/terraform-provider-sspi?label=latest%20release&style=for-the-badge)](https://github.com/vmware/terraform-provider-sspi/releases/latest)

The Terraform Provider for VMware Security Services Platform Installer (SSPI) is a plugin for Terraform that manages the SSPI appliance, including vCenter provider registration, software package management, cluster deployment and lifecycle, identity and access, and appliance backup and restore.

For Day-2 workflows against a deployed Security Services Platform cluster, see the companion [Terraform Provider for VMware SSP][provider-ssp].

Learn more:

* Read the provider [documentation][provider-documentation].

* Join the community [discussions][provider-discussions].

## Requirements

- [Terraform 1.5+][terraform-install]

  For general information about Terraform, visit [HashiCorp Developer][terraform-install] and [the project][terraform-github] on GitHub.

- [Go 1.26.11][golang-install]

  Required, if building the provider.

- VMware Security Services Platform Installer 5.2

  The provider supports versions in accordance with the [Broadcom Product Lifecycle][product-lifecycle].

## Using the Provider

The Terraform Provider for VMware Security Services Platform Installer is a Partner tier provider.

Partner tier providers are owned and maintained by a partner in the HashiCorp Technology Partner Program. HashiCorp verifies the authenticity of the publisher and the provider is listed on the [Terraform Registry][terraform-registry] with a Partner tier label.

To use a released version of the Terraform provider in your environment, run `terraform init` and Terraform will automatically install the provider from the Terraform Registry.

Unless you are contributing to the provider or require a pre-release bugfix or feature, use a released version of the provider.

Documentation about the provider configuration, resources, and data sources can be found on the [Terraform Registry][provider-documentation].

Examples for the provider can be found in the [examples][provider-example] directory.

## Upgrading the Provider

The provider does not upgrade automatically. After each new release, you can run the following command to upgrade the provider:

```shell
terraform init -upgrade
```

## Contributing

The Terraform Provider for VMware Security Services Platform Installer is the work of many contributors and the project team appreciates your help!

If you discover a bug or would like to suggest an enhancement, submit [an issue][provider-issues].

If you would like to submit a pull request, please read the [contribution guidelines][provider-contributing] to get started. In case of enhancement or feature contribution, we kindly ask you to open an issue to discuss it beforehand.

## Support

Because this Terraform provider is developed as an open-source project and follows standard GitHub community practices, we encourage customers to submit bug reports and enhancement requests directly in the project's GitHub repository. However, we recognize that some situations may require formal technical support through our Global Support Services (GSS) process. In those cases, please open a case through the Broadcom support portal, referencing the provider, the provider version, and any related GitHub issue(s). When opening your case, please select VMware ESXi as the Product and choose VCF Terraform from the components drop-down menu.

## License

© Broadcom. All Rights Reserved.
The term "Broadcom" refers to Broadcom Inc. and/or its subsidiaries.

The Terraform Provider for VMware Security Services Platform Installer is available under the [license][provider-license] included in this repository.

[golang-install]: https://golang.org/doc/install
[product-lifecycle]: https://support.broadcom.com/group/ecx/productlifecycle
[provider-contributing]: CONTRIBUTING.md
[provider-discussions]: https://github.com/vmware/terraform-provider-sspi/discussions
[provider-documentation]: https://registry.terraform.io/providers/vmware/sspi/latest/docs
[provider-example]: examples/provider
[provider-issues]: https://github.com/vmware/terraform-provider-sspi/issues/new/choose
[provider-license]: LICENSE.md
[provider-ssp]: https://github.com/vmware/terraform-provider-ssp
[terraform-github]: https://github.com/hashicorp/terraform
[terraform-install]: https://developer.hashicorp.com/terraform/install
[terraform-registry]: https://registry.terraform.io
