import { Device } from '../types';

interface DeviceListProps {
  devices: Device[];
  selectedDevice: Device | null;
  onSelectDevice: (device: Device) => void;
  myDeviceName: string;
  myDeviceId: string;
}

function DeviceList({ devices, selectedDevice, onSelectDevice, myDeviceName, myDeviceId }: DeviceListProps) {
  const getOSIcon = (os: string) => {
    if (os === 'darwin') return '🍎';
    if (os === 'windows') return '🪟';
    if (os === 'linux') return '🐧';
    return '💻';
  };

  return (
    <div className="w-72 bg-white border-r border-gray-200 flex flex-col">
      {/* 头部 */}
      <div className="p-4 border-b border-gray-200 bg-gradient-to-r from-blue-500 to-blue-600">
        <h1 className="text-white text-lg font-bold">LocalComm</h1>
        <p className="text-blue-100 text-xs mt-1">
          {myDeviceName} ({myDeviceId})
        </p>
      </div>

      {/* 设备列表 */}
      <div className="flex-1 overflow-y-auto">
        {devices.length === 0 ? (
          <div className="p-4 text-center text-gray-400">
            <svg className="w-12 h-12 mx-auto mb-2 text-gray-300" fill="none" stroke="currentColor" viewBox="0 0 24 24">
              <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={1.5} d="M21 21l-6-6m2-5a7 7 0 11-14 0 7 7 0 0114 0z" />
            </svg>
            <p className="text-sm">搜索局域网设备中...</p>
            <p className="text-xs mt-1 text-gray-300">请确保其他设备已打开本软件</p>
          </div>
        ) : (
          <div className="py-2">
            <p className="px-4 py-1 text-xs text-gray-400 font-medium">
              在线设备 ({devices.length})
            </p>
            {devices.map(device => (
              <div
                key={device.id}
                onClick={() => onSelectDevice(device)}
                className={`px-4 py-3 cursor-pointer transition-colors ${
                  selectedDevice?.id === device.id
                    ? 'bg-blue-50 border-r-2 border-blue-500'
                    : 'hover:bg-gray-50'
                }`}
              >
                <div className="flex items-center">
                  <span className="text-xl mr-3">{getOSIcon(device.os)}</span>
                  <div className="flex-1 min-w-0">
                    <p className="text-sm font-medium text-gray-800 truncate">
                      {device.deviceName}
                    </p>
                    <p className="text-xs text-gray-400">
                      {device.ip}
                    </p>
                  </div>
                  <div className="w-2 h-2 bg-green-400 rounded-full"></div>
                </div>
              </div>
            ))}
          </div>
        )}
      </div>

      {/* 底部状态栏 */}
      <div className="p-3 border-t border-gray-200 bg-gray-50">
        <p className="text-xs text-gray-400 text-center">
          局域网自动发现已启用
        </p>
      </div>
    </div>
  );
}

export default DeviceList;
