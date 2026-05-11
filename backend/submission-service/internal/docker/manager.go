package docker

import (
	"context"
	"fmt"
	"io"
	"os"

	"github.com/docker/docker/api/types"
	"github.com/docker/docker/api/types/container"
	"github.com/docker/docker/api/types/image"
	"github.com/docker/docker/client"
	"github.com/docker/go-units"
	"github.com/rs/zerolog"
)

type Manager struct {
	client *client.Client
	log    zerolog.Logger
}

func NewManager(ctx context.Context, apiVersion string, log zerolog.Logger) (*Manager, error) {
	cl, err := client.NewClientWithOpts(client.WithAPIVersionNegotiation())
	if err != nil {
		return nil, fmt.Errorf("docker client: %w", err)
	}

	return &Manager{
		client: cl,
		log:    log,
	}, nil
}

func (m *Manager) BuildImage(ctx context.Context, dockerfile, tag string) error {
	tar, err := createTarFromFile(dockerfile)
	if err != nil {
		return fmt.Errorf("create tar: %w", err)
	}
	defer tar.Close()

	opts := image.BuildOptions{
		Dockerfile: "Dockerfile",
		Tags:       []string{tag},
		Remove:     true,
	}

	resp, err := m.client.ImageBuild(ctx, tar, opts)
	if err != nil {
		return fmt.Errorf("build image: %w", err)
	}
	defer resp.Body.Close()

	// Read build output
	if _, err := io.ReadAll(resp.Body); err != nil {
		return fmt.Errorf("read build output: %w", err)
	}

	m.log.Info().Str("tag", tag).Msg("image built")
	return nil
}

type ContainerConfig struct {
	Image       string
	Name        string
	Port        string // e.g., "8000"
	CPU         string // e.g., "1"
	Memory      string // e.g., "512m"
	NetworkName string
}

func (m *Manager) RunContainer(ctx context.Context, cfg ContainerConfig) (string, error) {
	// Parse memory limit
	memBytes, err := units.RAMInBytes(cfg.Memory)
	if err != nil {
		return "", fmt.Errorf("parse memory: %w", err)
	}

	// CPU shares (1 CPU = 1024 shares)
	cpuShares, err := parseCPU(cfg.CPU)
	if err != nil {
		return "", fmt.Errorf("parse cpu: %w", err)
	}

	hostConfig := &container.HostConfig{
		Memory:       memBytes,
		MemorySwap:   memBytes, // Disable swap
		CPUShares:    cpuShares,
		PortBindings: make(map[types.Port][]types.PortBinding),
		NetworkMode:  container.NetworkMode(cfg.NetworkName),
		ReadonlyRootfs: false,
		Privileged:    false,
		CapDrop:       []string{"ALL"},
		CapAdd:        []string{"NET_BIND_SERVICE"},
		SecurityOpt:   []string{"no-new-privileges:true"},
		Sysctls:       map[string]string{},
	}

	// Bind container port
	port := types.Port(cfg.Port + "/tcp")
	hostConfig.PortBindings[port] = []types.PortBinding{
		{
			HostIP:   "0.0.0.0",
			HostPort: cfg.Port,
		},
	}

	config := &container.Config{
		Image:        cfg.Image,
		ExposedPorts: map[types.Port]struct{}{port: {}},
	}

	resp, err := m.client.ContainerCreate(ctx, config, hostConfig, nil, nil, cfg.Name)
	if err != nil {
		return "", fmt.Errorf("create container: %w", err)
	}

	if err := m.client.ContainerStart(ctx, resp.ID, types.ContainerStartOptions{}); err != nil {
		m.client.ContainerRemove(ctx, resp.ID, types.ContainerRemoveOptions{Force: true})
		return "", fmt.Errorf("start container: %w", err)
	}

	m.log.Info().
		Str("container_id", resp.ID).
		Str("name", cfg.Name).
		Str("memory", cfg.Memory).
		Str("cpu", cfg.CPU).
		Msg("container started")

	return resp.ID, nil
}

func (m *Manager) StopContainer(ctx context.Context, containerID string) error {
	timeout := 15
	if err := m.client.ContainerStop(ctx, containerID, container.StopOptions{Timeout: &timeout}); err != nil {
		return fmt.Errorf("stop container: %w", err)
	}

	if err := m.client.ContainerRemove(ctx, containerID, types.ContainerRemoveOptions{Force: true}); err != nil {
		return fmt.Errorf("remove container: %w", err)
	}

	m.log.Info().Str("container_id", containerID).Msg("container stopped")
	return nil
}

func (m *Manager) GetContainerStatus(ctx context.Context, containerID string) (string, error) {
	inspect, err := m.client.ContainerInspect(ctx, containerID)
	if err != nil {
		return "", fmt.Errorf("inspect container: %w", err)
	}

	if inspect.State.Running {
		return "running", nil
	}
	if inspect.State.Paused {
		return "paused", nil
	}
	if inspect.State.ExitCode == 0 {
		return "exited", nil
	}
	return "error", nil
}

func (m *Manager) Close() error {
	return m.client.Close()
}

// Helper functions
func parseCPU(cpu string) (int64, error) {
	// Simple parser: "0.5" -> 512, "1" -> 1024, "2" -> 2048
	var f float64
	_, err := fmt.Sscanf(cpu, "%f", &f)
	if err != nil {
		return 1024, err
	}
	return int64(f * 1024), nil
}

func createTarFromFile(filepath string) (io.ReadCloser, error) {
	// TODO: implement tar creation from source directory
	// For now, this is a placeholder
	file, err := os.Open(filepath)
	if err != nil {
		return nil, err
	}
	return file, nil
}
