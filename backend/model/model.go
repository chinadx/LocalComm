package model

import "time"

// ============ 设备发现 ============

type Device struct {
	ID         string    `json:"id"`
	DeviceName string    `json:"deviceName"`
	IP         string    `json:"ip"`
	TCPPort    int       `json:"tcpPort"`
	HTTPPort   int       `json:"httpPort"`
	OS         string    `json:"os"`
	LastSeen   time.Time `json:"lastSeen"`
}

// UDP 广播消息
type DiscoveryMessage struct {
	Type       string `json:"type"`       // "announce" | "query"
	DeviceName string `json:"deviceName"`
	ID         string `json:"id"`
	IP         string `json:"ip"`
	TCPPort    int    `json:"tcpPort"`
	HTTPPort   int    `json:"httpPort"`
	OS         string `json:"os"`
}

// ============ TCP 消息通信 ============

type TCPMessage struct {
	Type    string `json:"type"`    // "text_message" | "file_offer" | "file_accept" | "file_reject" | "heartbeat"
	From    string `json:"from"`    // 发送者设备ID
	FromName string `json:"fromName"`
	Payload string `json:"payload"` // 文本内容或JSON序列化数据
}

// 文本消息
type TextMessage struct {
	ID        string    `json:"id"`
	From      string    `json:"from"`
	FromName  string    `json:"fromName"`
	To        string    `json:"to"`
	Content   string    `json:"content"`
	Timestamp time.Time `json:"timestamp"`
}

// ============ 文件传输 ============

type FileOffer struct {
	FileID   string `json:"fileId"`
	FileName string `json:"fileName"`
	FileSize int64  `json:"fileSize"`
	FileType string `json:"fileType"` // "image" | "file"
	MimeType string `json:"mimeType"`
}

type FileTransferTask struct {
	FileID     string    `json:"fileId"`
	FileName   string    `json:"fileName"`
	FileSize   int64     `json:"fileSize"`
	Transfered int64     `json:"transfered"`
	FileType   string    `json:"fileType"`
	MimeType   string    `json:"mimeType"`
	PeerID     string    `json:"peerId"`
	PeerName   string    `json:"peerName"`
	Direction  string    `json:"direction"` // "send" | "receive"
	Status     string    `json:"status"`    // "pending" | "transferring" | "completed" | "failed" | "paused"
	Timestamp  time.Time `json:"timestamp"`
	LocalPath  string    `json:"localPath,omitempty"` // 接收文件的本地路径
}

type FileProgress struct {
	FileID     string  `json:"fileId"`
	Transfered int64   `json:"transfered"`
	FileSize   int64   `json:"fileSize"`
	Speed      float64 `json:"speed"` // bytes per second
	Percent    float64 `json:"percent"`
}

// ============ 常量 ============

const (
	UDPPort    = 37777
	TCPPort    = 37778
	HTTPPort   = 37779

	HeartbeatInterval = 3  // seconds
	DeviceTimeout     = 10 // seconds

	MsgTypeText       = "text_message"
	MsgTypeFileOffer  = "file_offer"
	MsgTypeFileAccept = "file_accept"
	MsgTypeFileReject = "file_reject"
	MsgTypeHeartbeat  = "heartbeat"

	TransferDirectionSend    = "send"
	TransferDirectionReceive = "receive"

	TransferStatusPending     = "pending"
	TransferStatusTransferring = "transferring"
	TransferStatusCompleted   = "completed"
	TransferStatusFailed      = "failed"
	TransferStatusPaused      = "paused"

	ChunkSize = 64 * 1024 // 64KB
)
