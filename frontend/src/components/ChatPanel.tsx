import { useState, useRef, useEffect, DragEvent } from 'react';
import { Device, ChatMessage } from '../types';
import MessageBubble from './MessageBubble';

interface ChatPanelProps {
  device: Device;
  messages: ChatMessage[];
  onSendMessage: (content: string) => void;
  onSendFile: () => void;
  onAcceptFile: (peerId: string, fileId: string) => void;
  onRejectFile: (peerId: string, fileId: string) => void;
}

function ChatPanel({ device, messages, onSendMessage, onSendFile, onAcceptFile, onRejectFile }: ChatPanelProps) {
  const [inputText, setInputText] = useState('');
  const [isDragOver, setIsDragOver] = useState(false);
  const messagesEndRef = useRef<HTMLDivElement>(null);

  // 拖拽处理
  const handleDragOver = (e: DragEvent) => {
    e.preventDefault();
    e.stopPropagation();
    setIsDragOver(true);
  };

  const handleDragLeave = (e: DragEvent) => {
    e.preventDefault();
    e.stopPropagation();
    setIsDragOver(false);
  };

  const handleDrop = (e: DragEvent) => {
    e.preventDefault();
    e.stopPropagation();
    setIsDragOver(false);
    // 触发文件发送
    onSendFile();
  };

  useEffect(() => {
    messagesEndRef.current?.scrollIntoView({ behavior: 'smooth' });
  }, [messages]);

  const handleSend = () => {
    if (inputText.trim()) {
      onSendMessage(inputText);
      setInputText('');
    }
  };

  const handleKeyDown = (e: React.KeyboardEvent) => {
    if (e.key === 'Enter' && !e.shiftKey) {
      e.preventDefault();
      handleSend();
    }
  };

  return (
    <div
      className={`flex-1 flex flex-col bg-gray-50 relative ${isDragOver ? 'ring-2 ring-blue-400 ring-inset' : ''}`}
      onDragOver={handleDragOver}
      onDragLeave={handleDragLeave}
      onDrop={handleDrop}
    >
      {/* 拖拽遮罩 */}
      {isDragOver && (
        <div className="absolute inset-0 bg-blue-50 bg-opacity-90 z-10 flex items-center justify-center pointer-events-none">
          <div className="text-center">
            <svg className="w-16 h-16 mx-auto text-blue-400" fill="none" stroke="currentColor" viewBox="0 0 24 24">
              <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={1.5} d="M7 16a4 4 0 01-.88-7.903A5 5 0 1115.9 6L16 6a5 5 0 011 9.9M15 13l-3-3m0 0l-3 3m3-3v12" />
            </svg>
            <p className="text-blue-500 text-lg font-medium mt-2">释放以发送文件</p>
          </div>
        </div>
      )}
      {/* 聊天头部 */}
      <div className="px-6 py-4 bg-white border-b border-gray-200 flex items-center">
        <div className="w-10 h-10 bg-blue-100 rounded-full flex items-center justify-center mr-3">
          <span className="text-lg">
            {device.os === 'darwin' ? '🍎' : device.os === 'windows' ? '🪟' : '💻'}
          </span>
        </div>
        <div>
          <h2 className="text-sm font-semibold text-gray-800">{device.deviceName}</h2>
          <p className="text-xs text-gray-400">{device.ip}</p>
        </div>
        <div className="ml-auto flex items-center gap-2">
          <button
            onClick={onSendFile}
            className="px-3 py-1.5 text-xs bg-blue-50 text-blue-600 rounded-lg hover:bg-blue-100 transition-colors flex items-center gap-1"
          >
            <svg className="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
              <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M15.172 7l-6.586 6.586a2 2 0 102.828 2.828l6.414-6.586a4 4 0 00-5.656-5.656l-6.415 6.585a6 6 0 108.486 8.486L20.5 13" />
            </svg>
            发送文件
          </button>
        </div>
      </div>

      {/* 消息列表 */}
      <div className="flex-1 overflow-y-auto px-6 py-4">
        {messages.length === 0 ? (
          <div className="flex items-center justify-center h-full">
            <p className="text-gray-400 text-sm">开始与 {device.deviceName} 的对话</p>
          </div>
        ) : (
          <div className="space-y-4">
            {messages.map(msg => (
              <MessageBubble
                key={msg.id}
                message={msg}
                onAcceptFile={onAcceptFile}
                onRejectFile={onRejectFile}
              />
            ))}
            <div ref={messagesEndRef} />
          </div>
        )}
      </div>

      {/* 输入区域 */}
      <div className="px-6 py-4 bg-white border-t border-gray-200">
        <div className="flex items-end gap-3">
          <button
            onClick={onSendFile}
            className="p-2 text-gray-400 hover:text-blue-500 transition-colors"
            title="发送文件"
          >
            <svg className="w-6 h-6" fill="none" stroke="currentColor" viewBox="0 0 24 24">
              <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M15.172 7l-6.586 6.586a2 2 0 102.828 2.828l6.414-6.586a4 4 0 00-5.656-5.656l-6.415 6.585a6 6 0 108.486 8.486L20.5 13" />
            </svg>
          </button>
          <div className="flex-1 relative">
            <textarea
              value={inputText}
              onChange={e => setInputText(e.target.value)}
              onKeyDown={handleKeyDown}
              placeholder="输入消息... (Enter 发送, Shift+Enter 换行)"
              className="w-full px-4 py-2.5 bg-gray-100 rounded-xl border-0 focus:outline-none focus:ring-2 focus:ring-blue-500 resize-none text-sm"
              rows={2}
            />
          </div>
          <button
            onClick={handleSend}
            disabled={!inputText.trim()}
            className="px-4 py-2.5 bg-blue-500 text-white rounded-xl hover:bg-blue-600 disabled:bg-gray-300 disabled:cursor-not-allowed transition-colors text-sm font-medium"
          >
            发送
          </button>
        </div>
      </div>
    </div>
  );
}

export default ChatPanel;
