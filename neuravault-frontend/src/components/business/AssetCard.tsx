export const AssetCard: React.FC<{ asset: any }> = ({ asset }) => {
  return (
    <div className="bg-white rounded-lg shadow-md overflow-hidden hover:shadow-xl transition-shadow">
      {/* Thumbnail */}
      <div className="aspect-w-16 aspect-h-9 bg-gray-200">
        {asset.thumbnail_url ? (
          <img
            src={asset.thumbnail_url}
            alt={asset.title}
            className="w-full h-48 object-cover"
          />
        ) : (
          <div className="w-full h-48 flex items-center justify-center text-gray-400">
            暂无预览
          </div>
        )}
      </div>

      {/* Info */}
      <div className="p-4">
        <h3 className="text-lg font-semibold mb-2 truncate">
          {asset.title}
        </h3>
        
        <p className="text-sm text-gray-600 mb-4 line-clamp-2">
          {asset.description}
        </p>

        {/* Tags */}
        <div className="flex flex-wrap gap-2 mb-4">
          {asset.tags?.slice(0, 3).map((tag: string, i: number) => (
            <span
              key={i}
              className="px-2 py-1 bg-blue-100 text-blue-800 text-xs rounded"
            >
              {tag}
            </span>
          ))}
        </div>

        {/* Footer */}
        <div className="flex justify-between items-center">
          <span className="text-lg font-bold text-green-600">
            ¥{asset.price_credits} 积分
          </span>
          <button className="px-4 py-2 bg-blue-600 text-white rounded hover:bg-blue-700 transition-colors">
            下载
          </button>
        </div>
      </div>
    </div>
  );
};
