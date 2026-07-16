import { useState } from 'react';
import { FileTransferTask, FileProgress } from '../types';

interface FileTransferPanelProps {
  tasks: FileTransferTask[];
  progressMap: Record<string, FileProgress>;
  onClose: () => void;
  onPause?: (fileId: string) => void;
  onResume?: (fileId: string) => void;
}

function formatFileSize(bytes: number): string {
  if (bytes < 1024) return bytes + ' B';
  if (bytes < 1024 * 1024) return (bytes / 1024).toFixed(1) + ' KB';
  if (bytes < 1024 * 1024 * 1024) return (bytes / (1024 * 1024)).toFixed(1) + ' MB';
  return (bytes / (1024 * 1024 * 1024)).toFixed(1) + ' GB';
}

function formatSpeed(bytesPerSec: number): string {
  return formatFileSize(bytesPerSec) + '/s';
}

function FileTransferPanel({ tasks, progressMap, onClose, onPause, onResume }: FileTransferPanelProps) {
  const getStatusColor = (status: string) => {
    switch (status) {
      case 'transferring': return 'text-blue-500';
      case 'completed': return 'text-green-500';
      case 'failed': return 'text-red-500';
      case 'paused': return 'text-yellow-500';
      default: return 'text-gray-500';
    }
  };

  const getStatusText = (status: string) => {
    switch (status) {
      case 'pending': return '等待中';
      case 'transferring': return '传输中';
      case 'completed': return '已完成';
      case 'failed': return '失败';
      case 'paused': return '已暂停';
      default: return status;
    }
  };

  return (
    <div className="fixed right-0 top-0 bottom-0 w-80 bg-white border-l border-gray-200 shadow-xl flex flex-col z-50">
      {/* 头部 */}
      <div className="px-4 py-3 border-b border-gray-200 flex items-center justify-between">
        <h3 className="text-sm font-semibold text-gray-800">文件传输</h3>
        <button
          onClick={onClose}
          className="p-1 text-gray-400 hover:text-gray-600 transition-colors"
        >
          <svg className="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
            <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M6 18L18 6M6 6l12 12" />
          </svg>
        </button>
      </div>

      {/* 任务列表 */}
      <div className="flex-1 overflow-y-auto p-4 space-y-3">
        {tasks.length === 0 ? (
          <p className="text-center text-gray-400 text-sm py-8">暂无传输任务</p>
        ) : (
          tasks.map(task => (
            <div key={task.fileId} className="bg-gray-50 rounded-xl p-3">
              <div className="flex items-start gap-2">
                <div className={`w-8 h-8 rounded-lg flex items-center justify-center ${
                  task.fileType === 'image' ? 'bg-purple-100' : 'bg-blue-100'
                }`}>
                  {task.fileType === 'image' ? (
                    <svg className="w-4 h-4 text-purple-500" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                      <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M4 16l4.586-4.586a2 2 0 012.828 0L16 16m-2-2l1.586-1.586a2 2 0 012.828 0L20 14m-6-6h.01M6 20h12a2 2 0 002-2V6a2 2 0 00-2-2H6a2 2 0 00-2 2v12a2 2 0 002 2z" />
                    </svg>
                  ) : (
                    <svg className="w-4 h-4 text-blue-500" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                      <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M7 21h10a2 2 0 002-2V9.414a1 1 0 00-.293-.707l-5.414-5.414A1 1 0 0012.586 3H7a2 2 0 00-2 2v14a2 2 0 002 2z" />
                    </svg>
                  )}
                </div>
                <div className="flex-1 min-w-0">
                  <p className="text-xs font-medium text-gray-800 truncate">{task.fileName}</p>
                  <p className="text-xs text-gray-400">
                    {task.direction === 'send' ? '发送给' : '来自'} {task.peerName}
                  </p>
                </div>
                <span className={`text-xs font-medium ${getStatusColor(task.status)}`}>
                  {getStatusText(task.status)}
                </span>
              </div>

              {/* 进度条 */}
              {task.status === 'transferring' && (
                <div className="mt-2">
                  <div className="w-full bg-gray-200 rounded-full h-1.5">
                    <div
                      className="bg-blue-500 h-1.5 rounded-full transition-all duration-300"
                      style={{ width: `${Math.min((task.transfered / task.fileSize) * 100, 100)}%` }}
                    />
                  </div>
                  <div className="flex justify-between mt-1">
                    <span className="text-xs text-gray-400">
                      {formatFileSize(task.transfered)} / {formatFileSize(task.fileSize)}
                    </span>
                    <span className="text-xs text-gray-400">
                      {progressMap[task.fileId]?.speed ? formatSpeed(progressMap[task.fileId].speed) : ''}
                      {' '}{((task.transfered / task.fileSize) * 100).toFixed(1)}%
                    </span>
                  </div>
                  {/* 暂停/继续按钮 */}
                  <div className="flex justify-end mt-1 gap-2">
                    <button
                      onClick={() => onPause?.(task.fileId)}
                      className="text-xs text-yellow-600 hover:text-yellow-700 flex items-center gap-1"
                      title="暂停"
                    >
                      <svg className="w-3.5 h-3.5" fill="currentColor" viewBox="0 0 24 24">
                        <path d="M6 4h4v16H6V4zm8 0h4v16h-4V4z" />
                      </svg>
                      暂停
                    </button>
                  </div>
                </div>
              )}

              {/* 暂停状态 */}
              {task.status === 'paused' && (
                <div className="mt-2">
                  <div className="w-full bg-gray-200 rounded-full h-1.5">
                    <div
                      className="bg-yellow-400 h-1.5 rounded-full transition-all duration-300"
                      style={{ width: `${(task.transfered / task.fileSize) * 100}%` }}
                    />
                  </div>
                  <div className="flex justify-between mt-1">
                    <span className="text-xs text-yellow-500">已暂停</span>
                    <button
                      onClick={() => onResume?.(task.fileId)}
                      className="text-xs text-green-600 hover:text-green-700 flex items-center gap-1"
                      title="继续"
                    >
                      <svg className="w-3.5 h-3.5" fill="currentColor" viewBox="0 0 24 24">
                        <path d="M8 5v14l11-7z" />
                      </svg>
                      继续
                    </button>
                  </div>
                </div>
              )}

              {task.status === 'completed' && (
                <div className="mt-2">
                  <div className="w-full bg-gray-200 rounded-full h-1.5">
                    <div className="bg-green-500 h-1.5 rounded-full w-full" />
                  </div>
                  <p className="text-xs text-green-500 mt-1">传输完成</p>
                </div>
              )}
            </div>
          ))
        )}
      </div>
    </div>
  );
}

export default FileTransferPanel;
