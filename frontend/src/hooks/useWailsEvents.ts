import { useEffect, useCallback } from 'react';

// Wails 运行时全局类型声明
declare global {
  interface Window {
    go: {
      main: {
        App: {
          GetDeviceInfo(): Promise<{ id: string; name: string }>;
          GetDevices(): Promise<any[]>;
          SendMessage(peerId: string, content: string): Promise<void>;
          SendFile(peerId: string, filePath: string): Promise<void>;
          AcceptFile(peerId: string, fileId: string): Promise<void>;
          RejectFile(peerId: string, fileId: string): Promise<void>;
          GetTransferTasks(): Promise<any[]>;
          GetRecvDir(): Promise<string>;
          SelectFile(): Promise<string>;
          OpenFileInExplorer(path: string): void;
        };
      };
    };
    runtime: {
      EventsOn(eventName: string, callback: (...data: any[]) => void): void;
      EventsOff(eventName: string): void;
    };
  }
}

export function useWailsEvent(eventName: string, callback: (...data: any[]) => void) {
  useEffect(() => {
    if (window.runtime && window.runtime.EventsOn) {
      window.runtime.EventsOn(eventName, callback);
    }
    return () => {
      if (window.runtime && window.runtime.EventsOff) {
        window.runtime.EventsOff(eventName);
      }
    };
  }, [eventName, callback]);
}

export function useWailsAPI() {
  const getDeviceInfo = useCallback(async () => {
    return window.go.main.App.GetDeviceInfo();
  }, []);

  const getDevices = useCallback(async () => {
    return window.go.main.App.GetDevices();
  }, []);

  const sendMessage = useCallback(async (peerId: string, content: string) => {
    return window.go.main.App.SendMessage(peerId, content);
  }, []);

  const sendFile = useCallback(async (peerId: string, filePath: string) => {
    return window.go.main.App.SendFile(peerId, filePath);
  }, []);

  const acceptFile = useCallback(async (peerId: string, fileId: string) => {
    return window.go.main.App.AcceptFile(peerId, fileId);
  }, []);

  const rejectFile = useCallback(async (peerId: string, fileId: string) => {
    return window.go.main.App.RejectFile(peerId, fileId);
  }, []);

  const selectFile = useCallback(async () => {
    return window.go.main.App.SelectFile();
  }, []);

  const openFileInExplorer = useCallback((path: string) => {
    window.go.main.App.OpenFileInExplorer(path);
  }, []);

  return {
    getDeviceInfo,
    getDevices,
    sendMessage,
    sendFile,
    acceptFile,
    rejectFile,
    selectFile,
    openFileInExplorer,
  };
}
