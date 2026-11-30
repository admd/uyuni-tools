// SPDX-FileCopyrightText: 2026 SUSE LLC
//
// SPDX-License-Identifier: Apache-2.0

package registry

import (
	"fmt"

	"github.com/uyuni-project/uyuni-tools/mgradm/shared/templates"
	. "github.com/uyuni-project/uyuni-tools/shared/l10n"
	"github.com/uyuni-project/uyuni-tools/shared/podman"
	"github.com/uyuni-project/uyuni-tools/shared/types"
	"github.com/uyuni-project/uyuni-tools/shared/utils"
)

// SetupRegistryContainer prepares the systemd service for the local container registry and starts it.
//
// Unlike the other optional services, the registry is mandatory on every server, like the database:
// it is always set up, there is no enable flag.
func SetupRegistryContainer(
	systemd podman.Systemd,
	authFile string,
	baseImage types.ImageFlags,
) error {
	registryImage, err := utils.ComputeImage(baseImage.Registry.Host, baseImage.Tag, utils.RegistryImage)
	if err != nil {
		return utils.Errorf(err, L("failed to compute image URL"))
	}

	preparedImage, err := podman.PrepareImage(authFile, registryImage, baseImage.PullPolicy, true)
	if err != nil {
		return err
	}

	if err := generateRegistrySystemdService(systemd, preparedImage); err != nil {
		return utils.Errorf(err, L("cannot generate systemd service"))
	}

	if err := systemd.EnableServiceAtBoot(podman.RegistryService); err != nil {
		return err
	}
	return systemd.StartService(podman.RegistryService)
}

// Upgrade updates the systemd service file and restarts the container if needed.
func Upgrade(
	systemd podman.Systemd,
	authFile string,
	baseImage types.ImageFlags,
) error {
	return SetupRegistryContainer(systemd, authFile, baseImage)
}

// generateRegistrySystemdService creates the registry container systemd files.
func generateRegistrySystemdService(systemd podman.Systemd, image string) error {
	registryData := templates.RegistryServiceTemplateData{
		Volumes: utils.RegistryVolumeMounts,
		Ports:   utils.RegistryPorts,
		Network: podman.UyuniNetwork,
	}
	if err := utils.WriteTemplateToFile(
		registryData, podman.GetServicePath(podman.RegistryService), 0444, true,
	); err != nil {
		return utils.Errorf(err, L("failed to generate systemd service unit file"))
	}

	environment := fmt.Sprintf("Environment=UYUNI_REGISTRY_IMAGE=%s", image)
	if err := podman.GenerateSystemdConfFile(
		podman.RegistryService, podman.GeneratedConf, environment, true,
	); err != nil {
		return utils.Errorf(err, L("cannot generate systemd conf file"))
	}

	return systemd.ReloadDaemon(false)
}
