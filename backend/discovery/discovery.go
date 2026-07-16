package discovery

import (
	"LocalComm/backend/model"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net"
	"os"
	goruntime "runtime"
	"sync"
	"time"

	"github.com/google/uuid"
	wailsruntime "github.com/wailsapp/wails/v2/pkg/runtime"
)

type Service struct {
	deviceID   string
	deviceName string
	devices    map[string]*model.Device
	mu         sync.RWMutex
	conn       *net.UDPConn
	ctx        context.Context
	cancel     context.CancelFunc
	onDeviceOnline  func(device model.Device)
	onDeviceOffline func(deviceID string)
}

func NewService(deviceName string) *Service {
	return &Service{
		deviceID:   uuid.New().String()[:8],
		deviceName: deviceName,
		devices:    make(map[string]*model.Device),
	}
}

func (s *Service) GetDeviceID() string {
	return s.deviceID
}

func (s *Service) GetDeviceName() string {
	return s.deviceName
}

func (s *Service) Start(ctx context.Context) error {
	s.ctx, s.cancel = context.WithCancel(ctx)

	// 启动 UDP 监听
	addr := &net.UDPAddr{Port: model.UDPPort, IP: net.ParseIP("0.0.0.0")}
	conn, err := net.ListenUDP("udp", addr)
	if err != nil {
		return fmt.Errorf("UDP listen error: %w", err)
	}
	s.conn = conn

	// 启动接收协程
	go s.receiveLoop()
	// 启动广播心跳
	go s.broadcastLoop()
	// 启动超时清理
	go s.cleanupLoop()

	log.Printf("[Discovery] Started. DeviceID=%s, Name=%s", s.deviceID, s.deviceName)
	return nil
}

func (s *Service) Stop() {
	if s.cancel != nil {
		s.cancel()
	}
	if s.conn != nil {
		s.conn.Close()
	}
}

func (s *Service) GetDevices() []model.Device {
	s.mu.RLock()
	defer s.mu.RUnlock()
	result := make([]model.Device, 0, len(s.devices))
	for _, d := range s.devices {
		result = append(result, *d)
	}
	return result
}

func (s *Service) GetDevice(id string) *model.Device {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if d, ok := s.devices[id]; ok {
		return d
	}
	return nil
}

func (s *Service) receiveLoop() {
	buf := make([]byte, 4096)
	for {
		select {
		case <-s.ctx.Done():
			return
		default:
		}
		s.conn.SetReadDeadline(time.Now().Add(1 * time.Second))
		n, remoteAddr, err := s.conn.ReadFromUDP(buf)
		if err != nil {
			if netErr, ok := err.(net.Error); ok && netErr.Timeout() {
				continue
			}
			continue
		}
		var msg model.DiscoveryMessage
		if err := json.Unmarshal(buf[:n], &msg); err != nil {
			continue
		}
		if msg.ID == s.deviceID {
			continue // 忽略自己的广播
		}
		s.handleDiscoveryMessage(msg, remoteAddr)
	}
}

func (s *Service) handleDiscoveryMessage(msg model.DiscoveryMessage, addr *net.UDPAddr) {
	if msg.Type != "announce" {
		return
	}
	s.mu.Lock()
	isNew := false
	if _, exists := s.devices[msg.ID]; !exists {
		isNew = true
	}
	dev := &model.Device{
		ID:         msg.ID,
		DeviceName: msg.DeviceName,
		IP:         addr.IP.String(),
		TCPPort:    msg.TCPPort,
		HTTPPort:   msg.HTTPPort,
		OS:         msg.OS,
		LastSeen:   time.Now(),
	}
	s.devices[msg.ID] = dev
	s.mu.Unlock()

	if isNew {
		log.Printf("[Discovery] Device online: %s (%s)", dev.DeviceName, dev.IP)
		if s.ctx != nil {
			wailsruntime.EventsEmit(s.ctx, "device:online", dev)
		}
	} else {
		// 更新 LastSeen
		if s.ctx != nil {
			wailsruntime.EventsEmit(s.ctx, "device:heartbeat", dev)
		}
	}
}

func (s *Service) broadcastLoop() {
	// 立即广播一次
	s.broadcast()
	ticker := time.NewTicker(time.Duration(model.HeartbeatInterval) * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-s.ctx.Done():
			return
		case <-ticker.C:
			s.broadcast()
		}
	}
}

func (s *Service) broadcast() {
	osType := goruntime.GOOS
	msg := model.DiscoveryMessage{
		Type:       "announce",
		DeviceName: s.deviceName,
		ID:         s.deviceID,
		IP:         s.getLocalIP(),
		TCPPort:    model.TCPPort,
		HTTPPort:   model.HTTPPort,
		OS:         osType,
	}
	data, err := json.Marshal(msg)
	if err != nil {
		return
	}
	addr := &net.UDPAddr{IP: net.IPv4bcast, Port: model.UDPPort}
	s.conn.WriteToUDP(data, addr)
}

func (s *Service) cleanupLoop() {
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-s.ctx.Done():
			return
		case <-ticker.C:
			s.mu.Lock()
			now := time.Now()
			for id, dev := range s.devices {
				if now.Sub(dev.LastSeen) > time.Duration(model.DeviceTimeout)*time.Second {
					delete(s.devices, id)
					log.Printf("[Discovery] Device offline: %s", dev.DeviceName)
					if s.ctx != nil {
						wailsruntime.EventsEmit(s.ctx, "device:offline", id)
					}
				}
			}
			s.mu.Unlock()
		}
	}
}

func (s *Service) getLocalIP() string {
	addrs, err := net.InterfaceAddrs()
	if err != nil {
		return "127.0.0.1"
	}
	for _, addr := range addrs {
		if ipNet, ok := addr.(*net.IPNet); ok && !ipNet.IP.IsLoopback() {
			if ipNet.IP.To4() != nil {
				return ipNet.IP.String()
			}
		}
	}
	return "127.0.0.1"
}

// 获取主机名作为默认设备名
func GetDefaultDeviceName() string {
	name, err := os.Hostname()
	if err != nil {
		return "Unknown"
	}
	return name
}

