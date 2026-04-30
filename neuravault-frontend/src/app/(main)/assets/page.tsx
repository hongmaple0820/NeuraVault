export default function AssetPage() {
  return (
    <div className="min-h-screen bg-gray-50">
      {/* Header */}
      <div className="bg-white shadow-sm">
        <div className="max-w-7xl mx-auto px-4 py-4">
          <h1 className="text-2xl font-bold">资源广场</h1>
        </div>
      </div>

      {/* Content */}
      <div className="max-w-7xl mx-auto px-4 py-8">
        <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 xl:grid-cols-4 gap-6">
          {Array.from({ length: 8 }).map((_, i) => (
            <AssetCard
              key={i}
              asset={{
                id: i,
                title: `示例资源 ${i + 1}`,
                description: '这是资源的描述信息',
                price_credits: 50,
                tags: ['tag1', 'tag2', 'tag3'],
              }}
            />
          ))}
        </div>
      </div>
    </div>
  );
}
