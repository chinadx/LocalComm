package filetransfer

import (
	"LocalComm/backend/model"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/wailsapp/wails/v2/pkg/runtime"
)

type Service struct {
	server    *http.Server
	tasks     map[string]*model.FileTransferTask
	taskMu    sync.RWMutex
	ctx       context.Context
	cancel    context.CancelFunc
	recvDir   string // 接收文件目录
	sendFiles map[string]string // fileID -> local file path (发送中)
	sendMu    sync.RWMutex
}

func NewService(recvDir string) *Service {
	return &Service{
		tasks:     make(map[string]*model.FileTransferTask),
		recvDir:   recvDir,
		sendFiles: make(map[string]string),
	}
}

func (s *Service) Start(ctx context.Context) error {
	s.ctx, s.cancel = context.WithCancel(ctx)

	// 确保接收目录存在
	os.MkdirAll(s.recvDir, 0755)

	mux := http.NewServeMux()
	mux.HandleFunc("/upload/", s.handleUpload)
	mux.HandleFunc("/download/", s.handleDownload)
	mux.HandleFunc("/task/", s.handleTaskQuery)

	s.server = &http.Server{
		Addr:    fmt.Sprintf(":%d", model.HTTPPort),
		Handler: mux,
	}

	ln, err := net.Listen("tcp", s.server.Addr)
	if err != nil {
		return fmt.Errorf("HTTP listen error: %w", err)
	}

	go func() {
		if err := s.server.Serve(ln); err != nil && err != http.ErrServerClosed {
			log.Printf("[FileTransfer] Server error: %v", err)
		}
	}()

	log.Printf("[FileTransfer] HTTP server started on port %d", model.HTTPPort)
	return nil
}

func (s *Service) Stop() {
	if s.cancel != nil {
		s.cancel()
	}
	if s.server != nil {
		s.server.Close()
	}
}

// RegisterSendTask 注册一个发送任务
func (s *Service) RegisterSendTask(fileID, fileName, localPath string, fileSize int64, peerID, peerName string) {
	s.taskMu.Lock()
	task := &model.FileTransferTask{
		FileID:    fileID,
		FileName:  fileName,
		FileSize:  fileSize,
		PeerID:    peerID,
		PeerName:  peerName,
		Direction: model.TransferDirectionSend,
		Status:    model.TransferStatusPending,
		Timestamp: time.Now(),
	}
	s.tasks[fileID] = task
	s.sendFiles[fileID] = localPath
	s.taskMu.Unlock()
}

// RegisterReceiveTask 注册一个接收任务
func (s *Service) RegisterReceiveTask(fileID, fileName string, fileSize int64, fileType, mimeType, peerID, peerName string) {
	s.taskMu.Lock()
	task := &model.FileTransferTask{
		FileID:    fileID,
		FileName:  fileName,
		FileSize:  fileSize,
		FileType:  fileType,
		MimeType:  mimeType,
		PeerID:    peerID,
		PeerName:  peerName,
		Direction: model.TransferDirectionReceive,
		Status:    model.TransferStatusPending,
		Timestamp: time.Now(),
	}
	s.tasks[fileID] = task
	s.taskMu.Unlock()
}

func (s *Service) GetTasks() []model.FileTransferTask {
	s.taskMu.RLock()
	defer s.taskMu.RUnlock()
	result := make([]model.FileTransferTask, 0, len(s.tasks))
	for _, t := range s.tasks {
		result = append(result, *t)
	}
	return result
}

// handleUpload 处理文件上传（接收文件）
func (s *Service) handleUpload(w http.ResponseWriter, r *http.Request) {
	fileID := strings.TrimPrefix(r.URL.Path, "/upload/")
	if fileID == "" {
		http.Error(w, "missing file ID", http.StatusBadRequest)
		return
	}

	s.taskMu.RLock()
	task, exists := s.tasks[fileID]
	s.taskMu.RUnlock()
	if !exists {
		http.Error(w, "unknown file ID", http.StatusNotFound)
		return
	}

	// 解析 Content-Range 头实现断点续传
	var offset int64
	if contentRange := r.Header.Get("Content-Range"); contentRange != "" {
		// 格式: bytes start-end/total
		parts := strings.Split(contentRange, " ")
		if len(parts) == 2 {
			rangeParts := strings.Split(parts[1], "-")
			if len(rangeParts) >= 1 {
				offset, _ = strconv.ParseInt(rangeParts[0], 10, 64)
			}
		}
	}

	// 临时文件路径
	tmpPath := filepath.Join(s.recvDir, fileID+".tmp")

	// 打开文件（追加或创建）
	flags := os.O_CREATE | os.O_WRONLY
	if offset > 0 {
		flags |= os.O_APPEND
	} else {
		flags |= os.O_TRUNC
	}
	f, err := os.OpenFile(tmpPath, flags, 0644)
	if err != nil {
		http.Error(w, fmt.Sprintf("open file error: %v", err), http.StatusInternalServerError)
		return
	}
	defer f.Close()

	if offset > 0 {
		f.Seek(offset, io.SeekStart)
	}

	// 写入文件
	written, err := io.Copy(f, r.Body)
	if err != nil {
		http.Error(w, fmt.Sprintf("write error: %v", err), http.StatusInternalServerError)
		return
	}

	task.Transfered += written

	// 检查是否传输完成
	if task.Transfered >= task.FileSize {
		// 重命名为最终文件名
		finalPath := filepath.Join(s.recvDir, task.FileName)
		os.Rename(tmpPath, finalPath)
		task.Status = model.TransferStatusCompleted
		task.LocalPath = finalPath
		log.Printf("[FileTransfer] Receive complete: %s -> %s", task.FileName, finalPath)
	} else {
		task.Status = model.TransferStatusTransferring
	}

	s.taskMu.Lock()
	s.tasks[fileID] = task
	s.taskMu.Unlock()

	// 通知前端
	if s.ctx != nil {
		progress := model.FileProgress{
			FileID:     fileID,
			Transfered: task.Transfered,
			FileSize:   task.FileSize,
			Percent:    float64(task.Transfered) / float64(task.FileSize) * 100,
		}
		runtime.EventsEmit(s.ctx, "file:progress", progress)
		if task.Status == model.TransferStatusCompleted {
			runtime.EventsEmit(s.ctx, "file:complete", task)
		}
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}

// handleDownload 处理文件下载（发送文件）
func (s *Service) handleDownload(w http.ResponseWriter, r *http.Request) {
	fileID := strings.TrimPrefix(r.URL.Path, "/download/")
	if fileID == "" {
		http.Error(w, "missing file ID", http.StatusBadRequest)
		return
	}

	s.sendMu.RLock()
	localPath, exists := s.sendFiles[fileID]
	s.sendMu.RUnlock()
	if !exists {
		http.Error(w, "unknown file ID", http.StatusNotFound)
		return
	}

	f, err := os.Open(localPath)
	if err != nil {
		http.Error(w, fmt.Sprintf("open file error: %v", err), http.StatusNotFound)
		return
	}
	defer f.Close()

	stat, err := f.Stat()
	if err != nil {
		http.Error(w, "stat error", http.StatusInternalServerError)
		return
	}

	fileSize := stat.Size()
	var offset int64

	// 解析 Range 头
	if rangeHeader := r.Header.Get("Range"); rangeHeader != "" {
		// 格式: bytes=start-
		rangeHeader = strings.TrimPrefix(rangeHeader, "bytes=")
		parts := strings.Split(rangeHeader, "-")
		if len(parts) >= 1 {
			offset, _ = strconv.ParseInt(parts[0], 10, 64)
		}
		f.Seek(offset, io.SeekStart)
		w.Header().Set("Content-Range", fmt.Sprintf("bytes %d-%d/%d", offset, fileSize-1, fileSize))
		w.WriteHeader(http.StatusPartialContent)
	} else {
		w.Header().Set("Content-Length", strconv.FormatInt(fileSize, 10))
	}

	w.Header().Set("Content-Type", "application/octet-stream")
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%q", filepath.Base(localPath)))

	// 分块传输并报告进度
	buf := make([]byte, model.ChunkSize)
	var totalSent int64 = offset
	startTime := time.Now()

	for {
		n, readErr := f.Read(buf)
		if n > 0 {
			_, writeErr := w.Write(buf[:n])
			if writeErr != nil {
				break
			}
			totalSent += int64(n)

			// 每发送1MB报告一次进度
			if totalSent%(1024*1024) < int64(n) {
				elapsed := time.Since(startTime).Seconds()
				speed := float64(totalSent-offset) / elapsed
				s.updateSendProgress(fileID, totalSent, fileSize, speed)
			}
		}
		if readErr != nil {
			break
		}
	}

	// 最终进度更新
	s.updateSendProgress(fileID, fileSize, fileSize, 0)

	s.taskMu.RLock()
	if task, ok := s.tasks[fileID]; ok {
		task.Status = model.TransferStatusCompleted
		task.Transfered = fileSize
		s.taskMu.Lock()
		s.tasks[fileID] = task
		s.taskMu.Unlock()
		if s.ctx != nil {
			runtime.EventsEmit(s.ctx, "file:complete", task)
		}
	}
	s.taskMu.RUnlock()
}

func (s *Service) updateSendProgress(fileID string, transferred, fileSize int64, speed float64) {
	s.taskMu.RLock()
	task, exists := s.tasks[fileID]
	s.taskMu.RUnlock()
	if !exists {
		return
	}
	task.Transfered = transferred
	task.Status = model.TransferStatusTransferring

	s.taskMu.Lock()
	s.tasks[fileID] = task
	s.taskMu.Unlock()

	if s.ctx != nil {
		progress := model.FileProgress{
			FileID:     fileID,
			Transfered: transferred,
			FileSize:   fileSize,
			Speed:      speed,
			Percent:    float64(transferred) / float64(fileSize) * 100,
		}
		runtime.EventsEmit(s.ctx, "file:progress", progress)
	}
}

// handleTaskQuery 查询传输任务状态
func (s *Service) handleTaskQuery(w http.ResponseWriter, r *http.Request) {
	fileID := strings.TrimPrefix(r.URL.Path, "/task/")
	s.taskMu.RLock()
	task, exists := s.tasks[fileID]
	s.taskMu.RUnlock()
	if !exists {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(task)
}

// SendFile 发送文件到对端
func (s *Service) SendFile(peerIP string, fileID, localPath string) error {
	url := fmt.Sprintf("http://%s:%d/upload/%s", peerIP, model.HTTPPort, fileID)

	f, err := os.Open(localPath)
	if err != nil {
		return fmt.Errorf("open file error: %w", err)
	}
	defer f.Close()

	stat, err := f.Stat()
	if err != nil {
		return fmt.Errorf("stat error: %w", err)
	}

	req, err := http.NewRequest("POST", url, f)
	if err != nil {
		return fmt.Errorf("create request error: %w", err)
	}
	req.Header.Set("Content-Type", "application/octet-stream")
	req.Header.Set("Content-Length", strconv.FormatInt(stat.Size(), 10))

	client := &http.Client{Timeout: 0} // 无超时
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("send error: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("server returned status %d", resp.StatusCode)
	}
	return nil
}

// GenerateFileID 生成唯一的文件传输ID
func GenerateFileID() string {
	return uuid.New().String()[:12]
}

// GetSendFilePath 获取发送文件的本地路径
func (s *Service) GetSendFilePath(fileID string) string {
	s.sendMu.RLock()
	defer s.sendMu.RUnlock()
	return s.sendFiles[fileID]
}

// GetRecvDir 获取接收目录
func (s *Service) GetRecvDir() string {
	return s.recvDir
}
