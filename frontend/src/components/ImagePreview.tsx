interface ImagePreviewProps {
  src: string;
  alt: string;
  onClose: () => void;
}

function ImagePreview({ src, alt, onClose }: ImagePreviewProps) {
  return (
    <div
      className="fixed inset-0 bg-black bg-opacity-75 flex items-center justify-center z-50 cursor-pointer"
      onClick={onClose}
    >
      <div className="relative max-w-4xl max-h-full p-4">
        <button
          onClick={onClose}
          className="absolute -top-2 -right-2 w-8 h-8 bg-white rounded-full flex items-center justify-center shadow-lg hover:bg-gray-100 transition-colors"
        >
          <svg className="w-5 h-5 text-gray-600" fill="none" stroke="currentColor" viewBox="0 0 24 24">
            <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M6 18L18 6M6 6l12 12" />
          </svg>
        </button>
        {src ? (
          <img
            src={src}
            alt={alt}
            className="max-w-full max-h-[80vh] object-contain rounded-lg shadow-2xl"
            onClick={e => e.stopPropagation()}
          />
        ) : (
          <div className="bg-white rounded-lg p-8 text-center">
            <p className="text-gray-500">图片预览</p>
          </div>
        )}
      </div>
    </div>
  );
}

export default ImagePreview;
