package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/docker/docker/api/types"
	containertypes "github.com/docker/docker/api/types/container"
	"github.com/docker/docker/client"
	"github.com/gin-gonic/gin"
)

// DockerContainer represents a simplified container info
type DockerContainer struct {
	ID      string            `json:"id"`
	Name    string            `json:"name"`
	Image   string            `json:"image"`
	State   string            `json:"state"`
	Status  string            `json:"status"`
	Created int64             `json:"created"`
	Ports   []string          `json:"ports"`
	Labels  map[string]string `json:"labels"`
}

// DockerStats represents container statistics
type DockerStats struct {
	CPUPercentage    float64 `json:"cpuPercentage"`
	MemoryUsage      uint64  `json:"memoryUsage"`
	MemoryLimit      uint64  `json:"memoryLimit"`
	MemoryPercentage float64 `json:"memoryPercentage"`
	NetworkRx        uint64  `json:"networkRx"`
	NetworkTx        uint64  `json:"networkTx"`
}

// getDockerClient creates a new Docker client
func getDockerClient() (*client.Client, error) {
	return client.NewClientWithOpts(client.FromEnv, client.WithAPIVersionNegotiation())
}

// listContainers lists all Docker containers
func listContainers(c *gin.Context) {
	cli, err := getDockerClient()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to connect to Docker"})
		return
	}
	defer cli.Close()

	containers, err := cli.ContainerList(context.Background(), containertypes.ListOptions{All: true})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to list containers"})
		return
	}

	var result []DockerContainer
	for _, container := range containers {
		ports := []string{}
		for _, port := range container.Ports {
			if port.PublicPort > 0 {
				ports = append(ports, formatPort(port))
			}
		}

		name := ""
		if len(container.Names) > 0 {
			name = container.Names[0][1:] // Remove leading '/'
		}

		result = append(result, DockerContainer{
			ID:      container.ID[:12],
			Name:    name,
			Image:   container.Image,
			State:   container.State,
			Status:  container.Status,
			Created: container.Created,
			Ports:   ports,
			Labels:  container.Labels,
		})
	}

	c.JSON(http.StatusOK, result)
}

// formatPort formats port information
func formatPort(port types.Port) string {
	if port.IP != "" {
		return port.IP + ":" + fmt.Sprintf("%d", port.PublicPort) + "->" + fmt.Sprintf("%d", port.PrivatePort) + "/" + port.Type
	}
	return fmt.Sprintf("%d", port.PrivatePort) + "/" + port.Type
}

// getContainerStats gets statistics for a specific container
func getContainerStats(c *gin.Context) {
	containerID := c.Query("id")
	if containerID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Container ID is required"})
		return
	}

	cli, err := getDockerClient()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to connect to Docker"})
		return
	}
	defer cli.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	stats, err := cli.ContainerStats(ctx, containerID, false)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get container stats"})
		return
	}
	defer stats.Body.Close()

	var v types.StatsJSON
	if err := json.NewDecoder(stats.Body).Decode(&v); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to decode stats"})
		return
	}

	cpuPercent := calculateCPUPercentage(&v)
	memPercent := float64(v.MemoryStats.Usage) / float64(v.MemoryStats.Limit) * 100.0

	result := DockerStats{
		CPUPercentage:    cpuPercent,
		MemoryUsage:      v.MemoryStats.Usage,
		MemoryLimit:      v.MemoryStats.Limit,
		MemoryPercentage: memPercent,
	}

	// Network stats
	for _, network := range v.Networks {
		result.NetworkRx += network.RxBytes
		result.NetworkTx += network.TxBytes
	}

	c.JSON(http.StatusOK, result)
}

// calculateCPUPercentage calculates CPU usage percentage
func calculateCPUPercentage(stats *types.StatsJSON) float64 {
	cpuDelta := float64(stats.CPUStats.CPUUsage.TotalUsage - stats.PreCPUStats.CPUUsage.TotalUsage)
	systemDelta := float64(stats.CPUStats.SystemUsage - stats.PreCPUStats.SystemUsage)
	
	if systemDelta > 0.0 && cpuDelta > 0.0 {
		cpuPercent := (cpuDelta / systemDelta) * float64(len(stats.CPUStats.CPUUsage.PercpuUsage)) * 100.0
		return cpuPercent
	}
	return 0.0
}

// startContainer starts a stopped container
func startContainer(c *gin.Context) {
	containerID := c.Query("id")
	if containerID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Container ID is required"})
		return
	}

	cli, err := getDockerClient()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to connect to Docker"})
		return
	}
	defer cli.Close()

	if err := cli.ContainerStart(context.Background(), containerID, containertypes.StartOptions{}); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to start container"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Container started successfully"})
}

// stopContainer stops a running container
func stopContainer(c *gin.Context) {
	containerID := c.Query("id")
	if containerID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Container ID is required"})
		return
	}

	cli, err := getDockerClient()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to connect to Docker"})
		return
	}
	defer cli.Close()

	timeout := 10
	stopOptions := containertypes.StopOptions{
		Timeout: &timeout,
	}
	if err := cli.ContainerStop(context.Background(), containerID, stopOptions); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to stop container"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Container stopped successfully"})
}

// restartContainer restarts a container
func restartContainer(c *gin.Context) {
	containerID := c.Query("id")
	if containerID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Container ID is required"})
		return
	}

	cli, err := getDockerClient()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to connect to Docker"})
		return
	}
	defer cli.Close()

	timeout := 10
	stopOptions := containertypes.StopOptions{
		Timeout: &timeout,
	}
	if err := cli.ContainerRestart(context.Background(), containerID, stopOptions); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to restart container"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Container restarted successfully"})
}

// getContainerLogs gets logs from a container
func getContainerLogs(c *gin.Context) {
	containerID := c.Query("id")
	if containerID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Container ID is required"})
		return
	}

	lines := c.DefaultQuery("lines", "100")

	cli, err := getDockerClient()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to connect to Docker"})
		return
	}
	defer cli.Close()

	options := containertypes.LogsOptions{
		ShowStdout: true,
		ShowStderr: true,
		Tail:       lines,
	}

	logs, err := cli.ContainerLogs(context.Background(), containerID, options)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get container logs"})
		return
	}
	defer logs.Close()

	// Read all logs
	logContent, err := io.ReadAll(logs)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to read container logs"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"logs": string(logContent)})
}
