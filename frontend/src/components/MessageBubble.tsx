import { useState } from 'react';
import { ChatMessage } from '../types';
import ImagePreview from './ImagePreview';

interface MessageBubbleProps {
  message: ChatMessage;
  onAcceptFile: (peerId: string, fileId: string) => void;
  onRejectFile: (peerId: string, fileId: string) => void;
}

function formatTime(date: Date): string {
  return new Date(date).toLocaleTimeString('zh-CN', { hour: '2-digit', minute: '2-digit' });
}

function formatFileSize(bytes: number): string {
  if (bytes < 1024) return bytes + ' B';
  if (bytes < 1024 * 1024) return (bytes / 1024).toFixed(1) + ' KB';
  if (bytes < 1024 * 1024 * 1024) return (bytes / (1024 * 1024)).toFixed(1) + ' MB';
  return (bytes / (1024 * 1024 * 1024)).toFixed(1) + ' GB';
}

function MessageBubble({ message, onAcceptFile, onRejectFile }: MessageBubbleProps) {
  const [showPreview, setShowPreview] = useState(false);
  const isMine = message.isMine;

  const renderContent = () => {
    switch (message.type) {
      case 'text':
        return (
          <div className={`px-4 py-2.5 rounded-2xl max-w-md ${
            isMine
              ? 'bg-blue-500 text-white rounded-br-md'
              : 'bg-white text-gray-800 rounded-bl-md shadow-sm'
          }`}>
            <p className="text-sm whitespace-pre-wrap break-words">{message.content}</p>
          </div>
        );

      case 'file-offer':
        if (!message.fileOffer) return null;
        const isImage = message.fileOffer.fileType === 'image';
        return (
          <div className={`px-4 py-3 rounded-2xl max-w-sm ${
            isMine ? 'bg-blue-50 rounded-br-md' : 'bg-white rounded-bl-md shadow-sm'
          }`}>
            <div className="flex items-center gap-3">
              <div className={`w-10 h-10 rounded-lg flex items-center justify-center ${
                isImage ? 'bg-purple-100' : 'bg-blue-100'
              }`}>
                {isImage ? (
                  <svg className="w-5 h-5 text-purple-500" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                    <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M4 16l4.586-4.586a2 2 0 012.828 0L16 16m-2-2l1.586-1.586a2 2 0 012.828 0L20 14m-6-6h.01M6 20h12a2 2 0 002-2V6a2 2 0 00-2-2H6a2 2 0 00-2 2v12a2 2 0 002 2z" />
                  </svg>
                ) : (
                  <svg className="w-5 h-5 text-blue-500" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                    <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M7 21h10a2 2 0 002-2V9.414a1 1 0 00-.293-.707l-5.414-5.414A1 1 0 0012.586 3H7a2 2 0 00-2 2v14a2 2 0 002 2z" />
                  </svg>
                )}
              </div>
              <div className="flex-1 min-w-0">
                <p className="text-sm font-medium text-gray-800 truncate">{message.fileOffer.fileName}</p>
                <p className="text-xs text-gray-400">{formatFileSize(message.fileOffer.fileSize)}</p>
              </div>
            </div>
            {!isMine && (
              <div className="flex gap-2 mt-3">
                <button
                  onClick={() => onAcceptFile(message.from, message.fileOffer!.fileId)}
                  className="flex-1 px-3 py-1.5 bg-green-500 text-white text-xs rounded-lg hover:bg-green-600 transition-colors"
                >
                  接受
                </button>
                <button
                  onClick={() => onRejectFile(message.from, message.fileOffer!.fileId)}
                  className="flex-1 px-3 py-1.5 bg-gray-200 text-gray-600 text-xs rounded-lg hover:bg-gray-300 transition-colors"
                >
                  拒绝
                </button>
              </div>
            )}
            {isMine && (
              <p className="text-xs text-gray-400 mt-2">等待对方接受...</p>
            )}
          </div>
        );

      default:
        return null;
    }
  };

  return (
    <div className={`flex ${isMine ? 'justify-end' : 'justify-start'}`}>
      <div className={`flex flex-col ${isMine ? 'items-end' : 'items-start'} max-w-md`}>
        {!isMine && (
          <p className="text-xs text-gray-400 mb-1 px-1">{message.fromName}</p>
        )}
        {renderContent()}
        <p className="text-xs text-gray-400 mt-1 px-1">{formatTime(message.timestamp)}</p>
      </div>

      {/* 图片预览弹窗 */}
      {showPreview && message.type === 'image' && (
        <ImagePreview
          src=""
          alt={message.content || ''}
          onClose={() => setShowPreview(false)}
        />
      )}
    </div>
  );
}

export default MessageBubble;
