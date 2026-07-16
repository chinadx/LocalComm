package main

import (
	"LocalComm/backend/discovery"
	"LocalComm/backend/filetransfer"
	"LocalComm/backend/messaging"
	"LocalComm/backend/model"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"

	wailsruntime "github.com/wailsapp/wails/v2/pkg/runtime"
)

// App 结构体，暴露方法给前端
type App struct {
	ctx          context.Context
	discovery    *discovery.Service
	messaging    *messaging.Service
	filetransfer *filetransfer.Service
	deviceName   string
}

func NewApp() *App {
	deviceName := discovery.GetDefaultDeviceName()

	// 接收目录: 用户桌面/LocalComm
	homeDir, _ := os.UserHomeDir()
	recvDir := filepath.Join(homeDir, "Desktop", "LocalComm")

	return &App{
		discovery:    discovery.NewService(deviceName),
		messaging:    messaging.NewService(),
		filetransfer: filetransfer.NewService(recvDir),
		deviceName:   deviceName,
	}
}

// startup 是 Wails 生命周期回调
func (a *App) startup(ctx context.Context) {
	a.ctx = ctx

	// 设置消息处理器
	a.messaging.SetMessageHandler(func(msg model.TCPMessage, fromIP string) {
		a.handleTCPMessage(msg, fromIP)
	})

	// 启动各服务
	if err := a.discovery.Start(ctx); err != nil {
		log.Printf("[App] Discovery start error: %v", err)
	}
	if err := a.messaging.Start(ctx); err != nil {
		log.Printf("[App] Messaging start error: %v", err)
	}
	if err := a.filetransfer.Start(ctx); err != nil {
		log.Printf("[App] FileTransfer start error: %v", err)
	}

	log.Printf("[App] All services started. DeviceID=%s, Name=%s", a.discovery.GetDeviceID(), a.deviceName)
}

// shutdown 是 Wails 关闭回调
func (a *App) shutdown(ctx context.Context) {
	a.discovery.Stop()
	a.messaging.Stop()
	a.filetransfer.Stop()
	log.Println("[App] All services stopped.")
}

// ============ 暴露给前端的方法 ============

// GetDeviceInfo 获取本机设备信息
func (a *App) GetDeviceInfo() map[string]string {
	return map[string]string{
		"id":   a.discovery.GetDeviceID(),
		"name": a.discovery.GetDeviceName(),
	}
}

// GetDevices 获取在线设备列表
func (a *App) GetDevices() []model.Device {
	return a.discovery.GetDevices()
}

// SendMessage 发送文本消息
func (a *App) SendMessage(peerID string, content string) error {
	device := a.discovery.GetDevice(peerID)
	if device == nil {
		return fmt.Errorf("device not found: %s", peerID)
	}
	return a.messaging.SendTextMessage(device, a.discovery.GetDeviceID(), a.deviceName, content)
}

// SendFile 发送文件
func (a *App) SendFile(peerID string, filePath string) error {
	device := a.discovery.GetDevice(peerID)
	if device == nil {
		return fmt.Errorf("device not found: %s", peerID)
	}

	stat, err := os.Stat(filePath)
	if err != nil {
		return fmt.Errorf("file not found: %w", err)
	}

	fileID := filetransfer.GenerateFileID()
	fileName := stat.Name()
	fileSize := stat.Size()

	// 判断文件类型
	fileType := "file"
	ext := filepath.Ext(fileName)
	imageExts := map[string]bool{".jpg": true, ".jpeg": true, ".png": true, ".gif": true, ".bmp": true, ".webp": true}
	if imageExts[ext] {
		fileType = "image"
	}

	// 注册发送任务
	a.filetransfer.RegisterSendTask(fileID, fileName, filePath, fileSize, peerID, device.DeviceName)

	// 发送文件提供消息
	offer := model.FileOffer{
		FileID:   fileID,
		FileName: fileName,
		FileSize: fileSize,
		FileType: fileType,
	}
	if err := a.messaging.SendFileOffer(device, a.discovery.GetDeviceID(), a.deviceName, offer); err != nil {
		return err
	}

	return nil
}

// AcceptFile 接受文件传输
func (a *App) AcceptFile(peerID string, fileID string) error {
	device := a.discovery.GetDevice(peerID)
	if device == nil {
		return fmt.Errorf("device not found: %s", peerID)
	}

	// 发送接受响应
	if err := a.messaging.SendFileResponse(device, a.discovery.GetDeviceID(), a.deviceName, fileID, true); err != nil {
		return err
	}

	// 注册接收任务
	a.filetransfer.RegisterReceiveTask(fileID, "", 0, "", "", peerID, device.DeviceName)

	return nil
}

// RejectFile 拒绝文件传输
func (a *App) RejectFile(peerID string, fileID string) error {
	device := a.discovery.GetDevice(peerID)
	if device == nil {
		return fmt.Errorf("device not found: %s", peerID)
	}
	return a.messaging.SendFileResponse(device, a.discovery.GetDeviceID(), a.deviceName, fileID, false)
}

// GetTransferTasks 获取传输任务列表
func (a *App) GetTransferTasks() []model.FileTransferTask {
	return a.filetransfer.GetTasks()
}

// GetRecvDir 获取文件接收目录
func (a *App) GetRecvDir() string {
	return a.filetransfer.GetRecvDir()
}

// OpenFileInExplorer 在文件管理器中打开文件
func (a *App) OpenFileInExplorer(path string) {
	wailsruntime.BrowserOpenURL(a.ctx, path)
}

// SelectFile 打开文件选择对话框
func (a *App) SelectFile() (string, error) {
	return wailsruntime.OpenFileDialog(a.ctx, wailsruntime.OpenDialogOptions{
		Title: "选择要发送的文件",
	})
}

// ============ 内部消息处理 ============

func (a *App) handleTCPMessage(msg model.TCPMessage, fromIP string) {
	switch msg.Type {
	case model.MsgTypeText:
		// 文本消息已通过事件推送到前端
		log.Printf("[App] Text message from %s: %s", msg.FromName, msg.Payload)

	case model.MsgTypeFileOffer:
		var offer model.FileOffer
		if err := json.Unmarshal([]byte(msg.Payload), &offer); err != nil {
			log.Printf("[App] File offer parse error: %v", err)
			return
		}
		// 注册接收任务并通知前端
		a.filetransfer.RegisterReceiveTask(offer.FileID, offer.FileName, offer.FileSize, offer.FileType, offer.MimeType, msg.From, msg.FromName)
		if a.ctx != nil {
			wailsruntime.EventsEmit(a.ctx, "file:offer", map[string]interface{}{
				"from":     msg.From,
				"fromName": msg.FromName,
				"offer":    offer,
			})
		}

	case model.MsgTypeFileAccept:
		// 对方接受了文件，开始发送
		fileID := msg.Payload
		tasks := a.filetransfer.GetTasks()
		for _, task := range tasks {
			if task.FileID == fileID && task.Direction == model.TransferDirectionSend {
				go func(t model.FileTransferTask) {
					peer := a.discovery.GetDevice(t.PeerID)
					if peer == nil {
						return
					}
					localPath := a.filetransfer.GetSendFilePath(fileID)
					if localPath == "" {
						return
					}
					if err := a.filetransfer.SendFile(peer.IP, fileID, localPath); err != nil {
						log.Printf("[App] File send error: %v", err)
					}
				}(task)
				break
			}
		}

	case model.MsgTypeFileReject:
		log.Printf("[App] File rejected by %s", msg.FromName)
	}
}


