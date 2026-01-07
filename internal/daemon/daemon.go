package daemon

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/yourusername/ads-recycletokend/internal/api"
	"github.com/yourusername/ads-recycletokend/internal/config"
	"github.com/yourusername/ads-recycletokend/internal/token"
)

type Daemon struct {
	config       *config.Config
	tokenManager *token.Manager
	apiServer    *api.Server
	logger       *log.Logger
}

func New(cfg *config.Config) (*Daemon, error) {
	logger := log.New(os.Stdout, "[ads-recycletokend] ", log.LstdFlags)

	if cfg.LogFile != "" {
		logFile, err := os.OpenFile(cfg.LogFile, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
		if err == nil {
			logger = log.New(logFile, "[ads-recycletokend] ", log.LstdFlags)
		}
	}

	tm := token.NewManager(cfg, logger)
	apiSrv := api.NewServer(cfg, tm, logger)

	return &Daemon{
		config:       cfg,
		tokenManager: tm,
		apiServer:    apiSrv,
		logger:       logger,
	}, nil
}

func (d *Daemon) Start(background bool) error {
	if background {
		return d.startBackground()
	}
	return d.startForeground()
}

func (d *Daemon) startForeground() error {
	d.logger.Println("Starting ADS RecycleTokenD in foreground mode")

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		<-sigCh
		d.logger.Println("Received shutdown signal")
		cancel()
	}()

	if err := d.apiServer.Start(); err != nil {
		return fmt.Errorf("failed to start API server: %w", err)
	}

	d.logger.Printf("API server listening on %s:%d", d.config.HTTPHost, d.config.HTTPPort)

	go d.tokenManager.Run(ctx)

	<-ctx.Done()

	d.logger.Println("Shutting down...")
	d.apiServer.Stop()

	return nil
}

func (d *Daemon) startBackground() error {
	d.logger.Println("Starting ADS RecycleTokenD in background mode")

	if err := os.MkdirAll(filepath.Dir(d.config.PIDFile), 0755); err != nil {
		return fmt.Errorf("failed to create PID directory: %w", err)
	}

	if IsRunning(d.config.PIDFile) {
		return fmt.Errorf("daemon is already running")
	}

	pid := os.Getpid()
	if err := os.WriteFile(d.config.PIDFile, []byte(strconv.Itoa(pid)), 0644); err != nil {
		return fmt.Errorf("failed to write PID file: %w", err)
	}
	defer os.Remove(d.config.PIDFile)

	return d.startForeground()
}

func (d *Daemon) Stop() error {
	d.logger.Println("Stopping daemon")
	if err := d.apiServer.Stop(); err != nil {
		return err
	}
	return nil
}

func IsRunning(pidFile string) bool {
	data, err := os.ReadFile(pidFile)
	if err != nil {
		return false
	}

	pid, err := strconv.Atoi(strings.TrimSpace(string(data)))
	if err != nil {
		return false
	}

	process, err := os.FindProcess(pid)
	if err != nil {
		return false
	}

	err = process.Signal(syscall.Signal(0))
	return err == nil
}

func GetPID(pidFile string) (int, error) {
	data, err := os.ReadFile(pidFile)
	if err != nil {
		return 0, err
	}

	return strconv.Atoi(strings.TrimSpace(string(data)))
}

func StopDaemon(pidFile string) error {
	pid, err := GetPID(pidFile)
	if err != nil {
		return fmt.Errorf("daemon is not running")
	}

	process, err := os.FindProcess(pid)
	if err != nil {
		return err
	}

	if err := process.Signal(syscall.SIGTERM); err != nil {
		return err
	}

	timeout := time.After(10 * time.Second)
	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()

	for {
		select {
		case <-timeout:
			process.Signal(syscall.SIGKILL)
			return fmt.Errorf("daemon did not stop gracefully, killed")
		case <-ticker.C:
			if !IsRunning(pidFile) {
				os.Remove(pidFile)
				return nil
			}
		}
	}
}
