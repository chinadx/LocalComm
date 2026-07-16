import { useState, useEffect, useCallback } from 'react';
import { Device, ChatMessage, FileTransferTask, FileProgress } from './types';
import { useWailsAPI, useWailsEvent } from './hooks/useWailsEvents';
import DeviceList from './components/DeviceList';
import ChatPanel from './components/ChatPanel';
import FileTransferPanel from './components/FileTransfer';
import './App.css';

function App() {
  const [myDeviceId, setMyDeviceId] = useState('');
  const [myDeviceName, setMyDeviceName] = useState('');
  const [devices, setDevices] = useState<Device[]>([]);
  const [selectedDevice, setSelectedDevice] = useState<Device | null>(null);
  const [messages, setMessages] = useState<Record<string, ChatMessage[]>>({});
  const [transferTasks, setTransferTasks] = useState<FileTransferTask[]>([]);
  const [progressMap, setProgressMap] = useState<Record<string, FileProgress>>({});
  const [showTransferPanel, setShowTransferPanel] = useState(false);

  const api = useWailsAPI();

  // 初始化
  useEffect(() => {
    const init = async () => {
      try {
        const info = await api.getDeviceInfo();
        setMyDeviceId(info.id);
        setMyDeviceName(info.name);
      } catch (e) {
        console.log('Wails runtime not available, using mock data');
        setMyDeviceId('mock-id');
        setMyDeviceName('My Device');
      }
    };
    init();
  }, []);

  // 设备上线事件
  const handleDeviceOnline = useCallback((device: Device) => {
    setDevices(prev => {
      const exists = prev.find(d => d.id === device.id);
      if (exists) {
        return prev.map(d => d.id === device.id ? { ...d, ...device } : d);
      }
      return [...prev, device];
    });
  }, []);

  // 设备离线事件
  const handleDeviceOffline = useCallback((deviceId: string) => {
    setDevices(prev => prev.filter(d => d.id !== deviceId));
  }, []);

  // 收到消息事件
  const handleMessageReceived = useCallback((msg: any) => {
    if (msg.type === 'text_message') {
      const chatMsg: ChatMessage = {
        id: Date.now().toString(),
        type: 'text',
        from: msg.from,
        fromName: msg.fromName,
        content: msg.payload,
        timestamp: new Date(),
        isMine: false,
      };
      setMessages(prev => {
        const peerMsgs = prev[msg.from] || [];
        return { ...prev, [msg.from]: [...peerMsgs, chatMsg] };
      });
    }
  }, []);

  // 文件提供事件
  const handleFileOffer = useCallback((data: any) => {
    const chatMsg: ChatMessage = {
      id: Date.now().toString(),
      type: 'file-offer',
      from: data.from,
      fromName: data.fromName,
      fileOffer: data.offer,
      timestamp: new Date(),
      isMine: false,
    };
    setMessages(prev => {
      const peerMsgs = prev[data.from] || [];
      return { ...prev, [data.from]: [...peerMsgs, chatMsg] };
    });
  }, []);

  // 文件进度事件
  const handleFileProgress = useCallback((progress: FileProgress) => {
    setProgressMap(prev => ({ ...prev, [progress.fileId]: progress }));
    setTransferTasks(prev =>
      prev.map(t =>
        t.fileId === progress.fileId
          ? { ...t, transfered: progress.transfered, status: 'transferring' }
          : t
      )
    );
  }, []);

  // 文件完成事件
  const handleFileComplete = useCallback((task: FileTransferTask) => {
    setTransferTasks(prev =>
      prev.map(t =>
        t.fileId === task.fileId
          ? { ...t, status: 'completed', transfered: task.fileSize, localPath: task.localPath }
          : t
      )
    );
  }, []);

  // 注册 Wails 事件监听
  useWailsEvent('device:online', handleDeviceOnline);
  useWailsEvent('device:offline', handleDeviceOffline);
  useWailsEvent('message:received', handleMessageReceived);
  useWailsEvent('file:offer', handleFileOffer);
  useWailsEvent('file:progress', handleFileProgress);
  useWailsEvent('file:complete', handleFileComplete);

  // 发送文本消息
  const handleSendMessage = async (content: string) => {
    if (!selectedDevice || !content.trim()) return;
    try {
      await api.sendMessage(selectedDevice.id, content);
      const chatMsg: ChatMessage = {
        id: Date.now().toString(),
        type: 'text',
        from: myDeviceId,
        fromName: myDeviceName,
        content,
        timestamp: new Date(),
        isMine: true,
      };
      setMessages(prev => {
        const peerMsgs = prev[selectedDevice.id] || [];
        return { ...prev, [selectedDevice.id]: [...peerMsgs, chatMsg] };
      });
    } catch (e) {
      console.error('Send message error:', e);
    }
  };

  // 发送文件
  const handleSendFile = async () => {
    if (!selectedDevice) return;
    try {
      const filePath = await api.selectFile();
      if (!filePath) return;
      await api.sendFile(selectedDevice.id, filePath);
      setShowTransferPanel(true);
    } catch (e) {
      console.error('Send file error:', e);
    }
  };

  // 接受文件
  const handleAcceptFile = async (peerId: string, fileId: string) => {
    try {
      await api.acceptFile(peerId, fileId);
      setShowTransferPanel(true);
    } catch (e) {
      console.error('Accept file error:', e);
    }
  };

  // 拒绝文件
  const handleRejectFile = async (peerId: string, fileId: string) => {
    try {
      await api.rejectFile(peerId, fileId);
    } catch (e) {
      console.error('Reject file error:', e);
    }
  };

  const currentMessages = selectedDevice ? (messages[selectedDevice.id] || []) : [];

  return (
    <div className="flex h-screen bg-gray-100">
      {/* 左侧设备列表 */}
      <DeviceList
        devices={devices}
        selectedDevice={selectedDevice}
        onSelectDevice={setSelectedDevice}
        myDeviceName={myDeviceName}
        myDeviceId={myDeviceId}
      />

      {/* 右侧主区域 */}
      <div className="flex-1 flex flex-col">
        {selectedDevice ? (
          <ChatPanel
            device={selectedDevice}
            messages={currentMessages}
            onSendMessage={handleSendMessage}
            onSendFile={handleSendFile}
            onAcceptFile={handleAcceptFile}
            onRejectFile={handleRejectFile}
          />
        ) : (
          <div className="flex-1 flex items-center justify-center text-gray-400">
            <div className="text-center">
              <svg className="w-20 h-20 mx-auto mb-4 text-gray-300" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={1.5} d="M8 12h.01M12 12h.01M16 12h.01M21 12c0 4.418-4.03 8-9 8a9.863 9.863 0 01-4.255-.949L3 20l1.395-3.72C3.512 15.042 3 13.574 3 12c0-4.418 4.03-8 9-8s9 3.582 9 8z" />
              </svg>
              <p className="text-lg">选择一个设备开始聊天</p>
              <p className="text-sm mt-2">等待局域网中的设备上线...</p>
            </div>
          </div>
        )}
      </div>

      {/* 文件传输面板 */}
      {showTransferPanel && (
        <FileTransferPanel
          tasks={transferTasks}
          progressMap={progressMap}
          onClose={() => setShowTransferPanel(false)}
        />
      )}

      {/* 传输面板切换按钮 */}
      {transferTasks.length > 0 && !showTransferPanel && (
        <button
          onClick={() => setShowTransferPanel(true)}
          className="fixed bottom-4 right-4 bg-blue-500 text-white w-12 h-12 rounded-full shadow-lg flex items-center justify-center hover:bg-blue-600 transition-colors"
        >
          <svg className="w-6 h-6" fill="none" stroke="currentColor" viewBox="0 0 24 24">
            <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M7 16V4m0 0L3 8m4-4l4 4m6 0v12m0 0l4-4m-4 4l-4-4" />
          </svg>
          <span className="absolute -top-1 -right-1 bg-red-500 text-xs w-5 h-5 rounded-full flex items-center justify-center">
            {transferTasks.filter(t => t.status === 'transferring').length}
          </span>
        </button>
      )}
    </div>
  );
}

export default App;
