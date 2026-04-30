'use client';

import { Canvas } from '@react-three/fiber';
import { OrbitControls, Stage } from '@react-three/drei';
import { Suspense, useState } from 'react';
import { Spin, Alert } from 'antd';

interface Model3DViewerProps {
  url: string;
  format?: 'glb' | 'gltf' | 'obj' | 'fbx';
}

function Model({ url }: { url: string }) {
  // 简化版本，实际需要使用 @react-three/drei 的 useGLTF 加载模型
  return (
    <mesh>
      <boxGeometry args={[2, 2, 2]} />
      <meshStandardMaterial color="hotpink" />
    </mesh>
  );
}

export const Model3DViewer: React.FC<Model3DViewerProps> = ({ url, format }) => {
  const [error, setError] = useState<string | null>(null);

  return (
    <div className="h-96 bg-gray-100 rounded-lg overflow-hidden">
      {error ? (
        <Alert
          message="加载失败"
          description={error}
          type="error"
          className="m-4"
        />
      ) : (
        <Canvas shadows camera={{ position: [4, 4, 4], fov: 50 }}>
          <Suspense fallback={null}>
            <Stage environment="city" intensity={0.6} contactShadow={false}>
              <Model url={url} />
            </Stage>
          </Suspense>
          <OrbitControls makeDefault minPolarAngle={0} maxPolarAngle={Math.PI / 1.9} />
        </Canvas>
      )}
      
      <div className="p-4 bg-white border-t">
        <div className="text-sm text-gray-600">
          <p>模型格式：{format?.toUpperCase() || '未知'}</p>
          <p className="text-gray-400 mt-2">
            提示：拖动旋转，滚动缩放
          </p>
        </div>
      </div>
    </div>
  );
};
