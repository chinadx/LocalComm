package messaging

import (
	"LocalComm/backend/model"
	"context"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net"
	"sync"
	"time"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

type MessageHandler func(msg model.TCPMessage, fromIP string)

type Service struct {
	listener    net.Listener
	connections map[string]net.Conn // deviceID -> conn
	mu          sync.RWMutex
	ctx         context.Context
	cancel      context.CancelFunc
	msgHandler  MessageHandler
}

func NewService() *Service {
	return &Service{
		connections: make(map[string]net.Conn),
	}
}

func (s *Service) SetMessageHandler(handler MessageHandler) {
	s.msgHandler = handler
}

func (s *Service) Start(ctx context.Context) error {
	s.ctx, s.cancel = context.WithCancel(ctx)

	var err error
	s.listener, err = net.Listen("tcp", fmt.Sprintf(":%d", model.TCPPort))
	if err != nil {
		return fmt.Errorf("TCP listen error: %w", err)
	}

	go s.acceptLoop()
	log.Printf("[Messaging] TCP server started on port %d", model.TCPPort)
	return nil
}

func (s *Service) Stop() {
	if s.cancel != nil {
		s.cancel()
	}
	if s.listener != nil {
		s.listener.Close()
	}
	s.mu.Lock()
	for _, conn := range s.connections {
		conn.Close()
	}
	s.connections = make(map[string]net.Conn)
	s.mu.Unlock()
}

func (s *Service) acceptLoop() {
	for {
		select {
		case <-s.ctx.Done():
			return
		default:
		}
		if tcpListener, ok := s.listener.(*net.TCPListener); ok {
			tcpListener.SetDeadline(time.Now().Add(1 * time.Second))
		}
		conn, err := s.listener.Accept()
		if err != nil {
			if netErr, ok := err.(net.Error); ok && netErr.Timeout() {
				continue
			}
			continue
		}
		go s.handleConnection(conn)
	}
}

func (s *Service) handleConnection(conn net.Conn) {
	remoteAddr := conn.RemoteAddr().(*net.TCPAddr)
	log.Printf("[Messaging] New connection from %s", remoteAddr)

	for {
		select {
		case <-s.ctx.Done():
			return
		default:
		}

		// 读取4字节长度头
		header := make([]byte, 4)
		conn.SetReadDeadline(time.Now().Add(30 * time.Second))
		_, err := io.ReadFull(conn, header)
		if err != nil {
			log.Printf("[Messaging] Read header error from %s: %v", remoteAddr, err)
			conn.Close()
			return
		}

		msgLen := binary.BigEndian.Uint32(header)
		if msgLen > 10*1024*1024 { // 最大10MB
			log.Printf("[Messaging] Message too large: %d bytes", msgLen)
			conn.Close()
			return
		}

		// 读取消息体
		payload := make([]byte, msgLen)
		_, err = io.ReadFull(conn, payload)
		if err != nil {
			log.Printf("[Messaging] Read payload error from %s: %v", remoteAddr, err)
			conn.Close()
			return
		}

		var msg model.TCPMessage
		if err := json.Unmarshal(payload, &msg); err != nil {
			log.Printf("[Messaging] Unmarshal error: %v", err)
			continue
		}

		// 注册连接
		if msg.From != "" {
			s.mu.Lock()
			s.connections[msg.From] = conn
			s.mu.Unlock()
		}

		// 处理消息
		if s.msgHandler != nil {
			s.msgHandler(msg, remoteAddr.IP.String())
		}

		// 转发到前端
		if s.ctx != nil {
			runtime.EventsEmit(s.ctx, "message:received", msg)
		}
	}
}

// ConnectToPeer 连接到对端设备
func (s *Service) ConnectToPeer(device *model.Device) (net.Conn, error) {
	s.mu.RLock()
	if conn, ok := s.connections[device.ID]; ok {
		s.mu.RUnlock()
		return conn, nil
	}
	s.mu.RUnlock()

	addr := fmt.Sprintf("%s:%d", device.IP, model.TCPPort)
	conn, err := net.DialTimeout("tcp", addr, 5*time.Second)
	if err != nil {
		return nil, fmt.Errorf("connect to %s error: %w", addr, err)
	}

	s.mu.Lock()
	s.connections[device.ID] = conn
	s.mu.Unlock()

	return conn, nil
}

// SendMessage 发送消息到指定设备
func (s *Service) SendMessage(device *model.Device, msg model.TCPMessage) error {
	conn, err := s.ConnectToPeer(device)
	if err != nil {
		return err
	}

	data, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("marshal error: %w", err)
	}

	// 写入4字节长度头 + 消息体
	header := make([]byte, 4)
	binary.BigEndian.PutUint32(header, uint32(len(data)))

	conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
	if _, err := conn.Write(header); err != nil {
		return fmt.Errorf("write header error: %w", err)
	}
	if _, err := conn.Write(data); err != nil {
		return fmt.Errorf("write payload error: %w", err)
	}

	return nil
}

// SendTextMessage 发送文本消息
func (s *Service) SendTextMessage(device *model.Device, fromID, fromName, content string) error {
	msg := model.TCPMessage{
		Type:     model.MsgTypeText,
		From:     fromID,
		FromName: fromName,
		Payload:  content,
	}
	return s.SendMessage(device, msg)
}

// SendFileOffer 发送文件提供消息
func (s *Service) SendFileOffer(device *model.Device, fromID, fromName string, offer model.FileOffer) error {
	payload, err := json.Marshal(offer)
	if err != nil {
		return err
	}
	msg := model.TCPMessage{
		Type:    model.MsgTypeFileOffer,
		From:    fromID,
		FromName: fromName,
		Payload: string(payload),
	}
	return s.SendMessage(device, msg)
}

// SendFileResponse 发送文件接受/拒绝响应
func (s *Service) SendFileResponse(device *model.Device, fromID, fromName string, fileID string, accept bool) error {
	msgType := model.MsgTypeFileReject
	if accept {
		msgType = model.MsgTypeFileAccept
	}
	msg := model.TCPMessage{
		Type:    msgType,
		From:    fromID,
		FromName: fromName,
		Payload: fileID,
	}
	return s.SendMessage(device, msg)
}
