export interface Device {
  id: string;
  deviceName: string;
  ip: string;
  tcpPort: number;
  httpPort: number;
  os: string;
  lastSeen: string;
}

export interface TextMessage {
  id: string;
  from: string;
  fromName: string;
  to: string;
  content: string;
  timestamp: string;
}

export interface TCPMessage {
  type: string;
  from: string;
  fromName: string;
  payload: string;
}

export interface FileOffer {
  fileId: string;
  fileName: string;
  fileSize: number;
  fileType: string;
  mimeType: string;
}

export interface FileTransferTask {
  fileId: string;
  fileName: string;
  fileSize: number;
  transfered: number;
  fileType: string;
  mimeType: string;
  peerId: string;
  peerName: string;
  direction: 'send' | 'receive';
  status: 'pending' | 'transferring' | 'completed' | 'failed' | 'paused';
  timestamp: string;
  localPath?: string;
}

export interface FileProgress {
  fileId: string;
  transfered: number;
  fileSize: number;
  speed: number;
  percent: number;
}

export interface ChatMessage {
  id: string;
  type: 'text' | 'image' | 'file-offer' | 'file-response';
  from: string;
  fromName: string;
  content?: string;
  fileOffer?: FileOffer;
  timestamp: Date;
  isMine: boolean;
}
